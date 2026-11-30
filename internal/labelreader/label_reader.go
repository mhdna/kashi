package labelreader

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"
	"github.com/mhdna/kashi/util"
)

// The label reader: when a phone sends the picture of an unknown item, a
// vision model reads its price label (name, code, price, barcode), and once
// the sale lands the unit becomes a real product on its own -- tagged
// "From photo" (products.source) and priced at what the cashier charged.
// See autoResolveLabels in unknown_items_label.go for what happens with a
// reading, and LABEL_READER_* in util/config.go to turn it on.

const (
	labelProviderGroq      = "groq"
	labelProviderAnthropic = "anthropic"

	DefaultGroqLabelModel      = "qwen/qwen3.8-27b"
	DefaultAnthropicLabelModel = "claude-opus-5-5"

	groqChatURL      = "https://api.groq.com/openai/v1/chat/completions"
	LabelReadTimeout = 90 * time.Second
	MaxLabelNameLen  = 80
	maxLabelCodeLen  = 40
)

const labelReaderPrompt = `This is a photo of a product in a shop, usually with a printed price label.
Read the label and answer with one JSON object and nothing else:
{"name": "...", "code": "...", "price": 0.00, "barcode": "..."}
- name: the product name as printed on the label.
- code: the item or reference code printed on the label (letters and digits, e.g. CS3850-), not the barcode number.
- price: the price printed on the label as a number, without currency.
- barcode: the digits printed under the barcode lines, digits only.
Use "" (or null for price) for anything that isn't on the label or that you can't read for sure. Never guess.`

// labelReading is what a model read off one label, as it said it.
type LabelReading struct {
	Name    string   `json:"name"`
	Code    string   `json:"code"`
	Price   *float64 `json:"price"`
	Barcode string   `json:"barcode"`
}

type LabelReader interface {
	Read(ctx context.Context, image []byte, contentType string) (LabelReading, error)
}

// newLabelReader returns the reader the config asks for, or nil when the
// label reader is off (no provider, or no key for it).
func NewLabelReader(config util.Config) LabelReader {
	httpClient := &http.Client{Timeout: LabelReadTimeout}
	switch strings.ToLower(strings.TrimSpace(config.LabelReaderProvider)) {
	case labelProviderGroq:
		if config.GroqAPIKey == "" {
			return nil
		}
		model := config.LabelReaderModel
		if model == "" {
			model = DefaultGroqLabelModel
		}
		return &GroqLabelReader{ApiKey: config.GroqAPIKey, Model: model, Url: groqChatURL, Http: httpClient}
	case labelProviderAnthropic:
		if config.AnthropicAPIKey == "" {
			return nil
		}
		model := config.LabelReaderModel
		if model == "" {
			model = DefaultAnthropicLabelModel
		}
		return NewAnthropicLabelReader(model, option.WithAPIKey(config.AnthropicAPIKey), option.WithHTTPClient(httpClient))
	}
	return nil
}

// --- Groq: an OpenAI-style chat completion with the picture inline ---

type GroqLabelReader struct {
	ApiKey string
	Model  string
	Url    string
	Http   *http.Client
}

func (r *GroqLabelReader) Read(ctx context.Context, image []byte, contentType string) (LabelReading, error) {
	body, err := json.Marshal(map[string]any{
		"model": r.Model,
		"messages": []any{map[string]any{
			"role": "user",
			"content": []any{
				map[string]any{"type": "text", "text": labelReaderPrompt},
				map[string]any{"type": "image_url", "image_url": map[string]any{
					"url": "data:" + contentType + ";base64," + base64.StdEncoding.EncodeToString(image),
				}},
			},
		}},
		"response_format": map[string]any{"type": "json_object"},
		"max_tokens":      512,
	})
	if err != nil {
		return LabelReading{}, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.Url, bytes.NewReader(body))
	if err != nil {
		return LabelReading{}, err
	}
	req.Header.Set("Authorization", "Bearer "+r.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := r.Http.Do(req)
	if err != nil {
		return LabelReading{}, fmt.Errorf("groq: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return LabelReading{}, fmt.Errorf("groq: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return LabelReading{}, fmt.Errorf("groq: %s: %s", resp.Status, strings.TrimSpace(string(raw)))
	}
	var out struct {
		Choices []struct {
			Message struct {
				Content string `json:"content"`
			} `json:"message"`
		} `json:"choices"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		return LabelReading{}, fmt.Errorf("groq: %w", err)
	}
	if len(out.Choices) == 0 {
		return LabelReading{}, errors.New("groq: no answer")
	}
	return ParseLabelJSON(out.Choices[0].Message.Content)
}

// --- Anthropic: Claude with structured output ---

type AnthropicLabelReader struct {
	client anthropic.Client
	Model  string
}

func NewAnthropicLabelReader(model string, opts ...option.RequestOption) *AnthropicLabelReader {
	return &AnthropicLabelReader{client: anthropic.NewClient(opts...), Model: model}
}

var labelReadingSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"name":    map[string]any{"type": "string"},
		"code":    map[string]any{"type": "string"},
		"price":   map[string]any{"type": []string{"number", "null"}},
		"barcode": map[string]any{"type": "string"},
	},
	"required":             []string{"name", "code", "price", "barcode"},
	"additionalProperties": false,
}

func (r *AnthropicLabelReader) Read(ctx context.Context, image []byte, contentType string) (LabelReading, error) {
	msg, err := r.client.Messages.New(ctx, anthropic.MessageNewParams{
		Model:     r.Model,
		MaxTokens: 4096,
		// Reading one label is simple: low effort keeps it quick and cheap.
		OutputConfig: anthropic.OutputConfigParam{
			Effort: anthropic.OutputConfigEffortLow,
			Format: anthropic.JSONOutputFormatParam{Schema: labelReadingSchema},
		},
		Messages: []anthropic.MessageParam{anthropic.NewUserMessage(
			anthropic.NewImageBlockBase64(contentType, base64.StdEncoding.EncodeToString(image)),
			anthropic.NewTextBlock(labelReaderPrompt),
		)},
	})
	if err != nil {
		return LabelReading{}, fmt.Errorf("anthropic: %w", err)
	}
	if msg.StopReason == anthropic.StopReasonRefusal {
		return LabelReading{}, errors.New("anthropic: the model declined to read this picture")
	}
	var text strings.Builder
	for _, block := range msg.Content {
		if t, ok := block.AsAny().(anthropic.TextBlock); ok {
			text.WriteString(t.Text)
		}
	}
	return ParseLabelJSON(text.String())
}

// parseLabelJSON takes the model's answer: the JSON object, even when it
// came wrapped in a code fence or a sentence.
func ParseLabelJSON(text string) (LabelReading, error) {
	start := strings.Index(text, "{")
	end := strings.LastIndex(text, "}")
	if start < 0 || end < start {
		return LabelReading{}, fmt.Errorf("no JSON in the answer: %q", Clip(text, 200))
	}
	var reading LabelReading
	if err := json.Unmarshal([]byte(text[start:end+1]), &reading); err != nil {
		return LabelReading{}, fmt.Errorf("bad JSON in the answer: %w", err)
	}
	return reading, nil
}

// labelFields is a reading cleaned up for storing: trimmed, the price in
// cents, the barcode digits only and kept only when its check digit holds.
type LabelFields struct {
	Name       string
	Code       string
	Barcode    string
	PriceCents *int64
}

func CleanLabelReading(r LabelReading) LabelFields {
	f := LabelFields{
		Name: Clip(strings.Join(strings.Fields(r.Name), " "), MaxLabelNameLen),
		Code: Clip(strings.Join(strings.Fields(r.Code), ""), maxLabelCodeLen),
	}
	if digits := digitsOnly(r.Barcode); ValidGTIN(digits) {
		f.Barcode = digits
	}
	if r.Price != nil && *r.Price > 0 && *r.Price < 1e7 {
		cents := int64(math.Round(*r.Price * 100))
		f.PriceCents = &cents
	}
	return f
}

func Clip(s string, n int) string {
	runes := []rune(s)
	if len(runes) > n {
		return strings.TrimSpace(string(runes[:n]))
	}
	return s
}

func digitsOnly(s string) string {
	var b strings.Builder
	for _, r := range s {
		if unicode.IsDigit(r) && r < 128 {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// validGTIN checks an EAN-8, UPC-A, EAN-13 or GTIN-14 by its check digit:
// a misread digit almost never still adds up, so a reading that passes is
// the printed barcode.
func ValidGTIN(digits string) bool {
	switch len(digits) {
	case 8, 12, 13, 14:
	default:
		return false
	}
	sum := 0
	// Weights alternate 3, 1 from the digit left of the check digit.
	for i := len(digits) - 2; i >= 0; i-- {
		d := int(digits[i] - '0')
		if (len(digits)-2-i)%2 == 0 {
			d *= 3
		}
		sum += d
	}
	return (10-sum%10)%10 == int(digits[len(digits)-1]-'0')
}

// labelPlan is what to do with one pictured line once its sale has landed.
type LabelPlan struct {
	Barcode string
	Code    string
	Name    string
	// PriceMismatch: the label's price isn't what the cashier charged. The
	// product still takes the cashier's price; Kashi Cloud warns.
	PriceMismatch bool
	// Skip says why the line is left for a person to name, or "".
	Skip string
}

// planLabelProduct decides the product for a pictured line. The barcode the
// till scanned wins (a scanner doesn't misread); else the label's, which
// cleanLabelReading only kept when its check digit holds. With no barcode
// the line is left for a person: a product without one couldn't be found
// again at the next sale.
func PlanLabelProduct(f LabelFields, scannedBarcode string, unitPrice int64) LabelPlan {
	plan := LabelPlan{Code: f.Code, Name: f.Name}
	plan.Barcode = strings.TrimSpace(scannedBarcode)
	if plan.Barcode == "" {
		plan.Barcode = f.Barcode
	}
	if f.PriceCents != nil && *f.PriceCents != unitPrice {
		plan.PriceMismatch = true
	}
	if plan.Name == "" {
		plan.Name = plan.Code
	}
	switch {
	case plan.Barcode == "":
		plan.Skip = "no barcode on the label or from the till"
	case plan.Name == "":
		plan.Skip = "no name or code on the label"
	}
	return plan
}
