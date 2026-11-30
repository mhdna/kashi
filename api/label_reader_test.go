package api

import (
	"context"
	"database/sql"
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/anthropics/anthropic-sdk-go/v2/option"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/internal/labelreader"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

// The label from the user's photo: "cup set 6pcs basic-Glasses", CS3850-,
// 12.00, barcode 8000000092403.
const exampleLabelBarcode = "8000000092403"

func floatPtr(f float64) *float64 { return &f }

// withCheckDigit appends the GS1 check digit to 7, 11, 12 or 13 digits.
func withCheckDigit(body string) string {
	for d := 0; d <= 9; d++ {
		if candidate := body + strconv.Itoa(d); labelreader.ValidGTIN(candidate) {
			return candidate
		}
	}
	panic("no check digit for " + body)
}

func TestValidGTIN(t *testing.T) {
	for _, ok := range []string{exampleLabelBarcode, "96385074", "036000291452", "4006381333931", "10614141000415"} {
		require.True(t, labelreader.ValidGTIN(ok), ok)
	}
	for _, bad := range []string{"", "123", "8000000092404", "800000009240", "80000000924031", "abcdefghijklm"} {
		require.False(t, labelreader.ValidGTIN(bad), bad)
	}
	// Any one digit misread, anywhere, is caught: that's what lets a
	// reading's barcode be trusted.
	for i := range exampleLabelBarcode {
		for d := byte('0'); d <= '9'; d++ {
			if exampleLabelBarcode[i] == d {
				continue
			}
			misread := exampleLabelBarcode[:i] + string(d) + exampleLabelBarcode[i+1:]
			require.False(t, labelreader.ValidGTIN(misread), misread)
		}
	}
	// Random bodies of every length get exactly one check digit that fits.
	rng := rand.New(rand.NewSource(1))
	for n := 0; n < 500; n++ {
		length := []int{7, 11, 12, 13}[rng.Intn(4)]
		var b strings.Builder
		for i := 0; i < length; i++ {
			b.WriteByte(byte('0' + rng.Intn(10)))
		}
		fits := 0
		for d := 0; d <= 9; d++ {
			if labelreader.ValidGTIN(b.String() + strconv.Itoa(d)) {
				fits++
			}
		}
		require.Equal(t, 1, fits, b.String())
	}
}

func TestCleanLabelReading(t *testing.T) {
	f := labelreader.CleanLabelReading(labelreader.LabelReading{
		Name: "  cup set 6pcs   basic-Glasses ", Code: " CS3850- ", Price: floatPtr(12.00), Barcode: "8 000000 092403",
	})
	require.Equal(t, "cup set 6pcs basic-Glasses", f.Name)
	require.Equal(t, "CS3850-", f.Code)
	require.Equal(t, exampleLabelBarcode, f.Barcode)
	require.NotNil(t, f.PriceCents)
	require.Equal(t, int64(1200), *f.PriceCents)

	// A barcode whose check digit fails is dropped, not stored half right.
	require.Empty(t, labelreader.CleanLabelReading(labelreader.LabelReading{Barcode: "8000000092404"}).Barcode)
	// Prices: missing, zero, negative and absurd are no price; cents round.
	for _, p := range []*float64{nil, floatPtr(0), floatPtr(-3), floatPtr(1e9)} {
		require.Nil(t, labelreader.CleanLabelReading(labelreader.LabelReading{Price: p}).PriceCents)
	}
	require.Equal(t, int64(1999), *labelreader.CleanLabelReading(labelreader.LabelReading{Price: floatPtr(19.99)}).PriceCents)
	require.Equal(t, int64(670), *labelreader.CleanLabelReading(labelreader.LabelReading{Price: floatPtr(6.7)}).PriceCents)
	// Names are capped at 80 letters, Arabic included.
	long := strings.Repeat("كأس ", 40)
	require.LessOrEqual(t, len([]rune(labelreader.CleanLabelReading(labelreader.LabelReading{Name: long}).Name)), labelreader.MaxLabelNameLen)
}

func TestParseLabelJSON(t *testing.T) {
	want := labelreader.LabelReading{Name: "cup set", Code: "CS3850-", Price: floatPtr(12), Barcode: exampleLabelBarcode}
	for _, answer := range []string{
		`{"name":"cup set","code":"CS3850-","price":12,"barcode":"8000000092403"}`,
		"```json\n{\"name\":\"cup set\",\"code\":\"CS3850-\",\"price\":12,\"barcode\":\"8000000092403\"}\n```",
		`Here it is: {"name":"cup set","code":"CS3850-","price":12,"barcode":"8000000092403"} done.`,
	} {
		got, err := labelreader.ParseLabelJSON(answer)
		require.NoError(t, err, answer)
		require.Equal(t, want, got)
	}
	got, err := labelreader.ParseLabelJSON(`{"name":"x","code":"","price":null,"barcode":""}`)
	require.NoError(t, err)
	require.Nil(t, got.Price)
	for _, bad := range []string{"", "no label here", `{"name": `} {
		_, err := labelreader.ParseLabelJSON(bad)
		require.Error(t, err, bad)
	}
}

func TestPlanLabelProduct(t *testing.T) {
	label := labelreader.LabelFields{Name: "cup set 6pcs basic-Glasses", Code: "CS3850-", Barcode: exampleLabelBarcode, PriceCents: ptrInt64(1200)}

	// The user's case: the cashier charged $12, as the label says.
	plan := labelreader.PlanLabelProduct(label, "", 1200)
	require.Equal(t, labelreader.LabelPlan{Barcode: exampleLabelBarcode, Code: "CS3850-", Name: "cup set 6pcs basic-Glasses"}, plan)

	// Charged $10: still made, at $10, but flagged; one cent off is caught.
	require.True(t, labelreader.PlanLabelProduct(label, "", 1000).PriceMismatch)
	require.True(t, labelreader.PlanLabelProduct(label, "", 1199).PriceMismatch)
	require.True(t, labelreader.PlanLabelProduct(label, "", 1201).PriceMismatch)
	// No price on the label: nothing to compare, no warning.
	noPrice := label
	noPrice.PriceCents = nil
	require.False(t, labelreader.PlanLabelProduct(noPrice, "", 999).PriceMismatch)

	// The till's scan wins over what was read.
	require.Equal(t, "5901234123457", labelreader.PlanLabelProduct(label, " 5901234123457 ", 1200).Barcode)

	// No barcode anywhere: left for a person.
	noBarcode := label
	noBarcode.Barcode = ""
	require.NotEmpty(t, labelreader.PlanLabelProduct(noBarcode, "", 1200).Skip)
	require.Empty(t, labelreader.PlanLabelProduct(noBarcode, "123456", 1200).Skip, "a scanned barcode is enough")

	// No name: the code stands in; neither: left for a person.
	noName := label
	noName.Name = ""
	require.Equal(t, "CS3850-", labelreader.PlanLabelProduct(noName, "", 1200).Name)
	noName.Code = ""
	require.NotEmpty(t, labelreader.PlanLabelProduct(noName, "", 1200).Skip)
}

func ptrInt64(v int64) *int64 { return &v }

func TestNewLabelReader(t *testing.T) {
	require.Nil(t, labelreader.NewLabelReader(util.Config{}))
	require.Nil(t, labelreader.NewLabelReader(util.Config{LabelReaderProvider: "groq"}), "no key: off")
	require.Nil(t, labelreader.NewLabelReader(util.Config{LabelReaderProvider: "anthropic"}), "no key: off")
	require.Nil(t, labelreader.NewLabelReader(util.Config{LabelReaderProvider: "other", GroqAPIKey: "k"}))

	groq, ok := labelreader.NewLabelReader(util.Config{LabelReaderProvider: " Groq ", GroqAPIKey: "k"}).(*labelreader.GroqLabelReader)
	require.True(t, ok)
	require.Equal(t, labelreader.DefaultGroqLabelModel, groq.Model)
	groq, _ = labelreader.NewLabelReader(util.Config{LabelReaderProvider: "groq", GroqAPIKey: "k", LabelReaderModel: "m"}).(*labelreader.GroqLabelReader)
	require.Equal(t, "m", groq.Model)

	claude, ok := labelreader.NewLabelReader(util.Config{LabelReaderProvider: "anthropic", AnthropicAPIKey: "k"}).(*labelreader.AnthropicLabelReader)
	require.True(t, ok)
	require.Equal(t, labelreader.DefaultAnthropicLabelModel, claude.Model)
}

func TestGroqLabelReader(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		require.Equal(t, "Bearer groq-key", r.Header.Get("Authorization"))
		body, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(body, &got))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"name\":\"cup set 6pcs basic-Glasses\",\"code\":\"CS3850-\",\"price\":12.00,\"barcode\":\"8000000092403\"}"}}]}`))
	}))
	defer srv.Close()

	reader := &labelreader.GroqLabelReader{ApiKey: "groq-key", Model: labelreader.DefaultGroqLabelModel, Url: srv.URL, Http: srv.Client()}
	reading, err := reader.Read(context.Background(), []byte("jpeg-bytes"), "image/jpeg")
	require.NoError(t, err)
	require.Equal(t, "cup set 6pcs basic-Glasses", reading.Name)
	require.Equal(t, exampleLabelBarcode, reading.Barcode)
	require.Equal(t, 12.0, *reading.Price)

	require.Equal(t, labelreader.DefaultGroqLabelModel, got["model"])
	require.Equal(t, map[string]any{"type": "json_object"}, got["response_format"])
	raw, _ := json.Marshal(got["messages"])
	require.Contains(t, string(raw), "data:image/jpeg;base64,anBlZy1ieXRlcw==")

	// An error from Groq is an error here, with its text.
	failing := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"invalid api key"}`, http.StatusUnauthorized)
	}))
	defer failing.Close()
	reader.Url = failing.URL
	_, err = reader.Read(context.Background(), []byte("x"), "image/jpeg")
	require.ErrorContains(t, err, "invalid api key")
}

func TestAnthropicLabelReader(t *testing.T) {
	var got map[string]any
	reply := func(stop, text string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "Bearer claude-key", r.Header.Get("Authorization"))
			body, _ := io.ReadAll(r.Body)
			require.NoError(t, json.Unmarshal(body, &got))
			w.Header().Set("Content-Type", "application/json")
			out, _ := json.Marshal(map[string]any{
				"id": "msg_1", "type": "message", "role": "assistant", "model": labelreader.DefaultAnthropicLabelModel,
				"stop_reason": stop, "content": []any{map[string]any{"type": "text", "text": text}},
				"usage": map[string]any{"input_tokens": 1, "output_tokens": 1},
			})
			_, _ = w.Write(out)
		}
	}
	srv := httptest.NewServer(reply("end_turn", `{"name":"cup set 6pcs basic-Glasses","code":"CS3850-","price":12,"barcode":"8000000092403"}`))
	defer srv.Close()

	reader := labelreader.NewAnthropicLabelReader(labelreader.DefaultAnthropicLabelModel,
		option.WithAPIKey("claude-key"), option.WithBaseURL(srv.URL), option.WithMaxRetries(0))
	reading, err := reader.Read(context.Background(), []byte("jpeg-bytes"), "image/jpeg")
	require.NoError(t, err)
	require.Equal(t, "CS3850-", reading.Code)
	require.Equal(t, exampleLabelBarcode, reading.Barcode)

	require.Equal(t, labelreader.DefaultAnthropicLabelModel, got["model"])
	outputConfig := got["output_config"].(map[string]any)
	require.Equal(t, "low", outputConfig["effort"])
	require.Equal(t, "json_schema", outputConfig["format"].(map[string]any)["type"])
	raw, _ := json.Marshal(got["messages"])
	require.Contains(t, string(raw), `"media_type":"image/jpeg"`)
	require.Contains(t, string(raw), "anBlZy1ieXRlcw==")

	refusing := httptest.NewServer(reply("refusal", ""))
	defer refusing.Close()
	reader = labelreader.NewAnthropicLabelReader(labelreader.DefaultAnthropicLabelModel,
		option.WithAPIKey("claude-key"), option.WithBaseURL(refusing.URL), option.WithMaxRetries(0))
	_, err = reader.Read(context.Background(), []byte("x"), "image/jpeg")
	require.ErrorContains(t, err, "declined")
}

// TestUnknownItemViewsGolden writes the Unknown items rows the page gets for
// the label reader's cases to ui/src/utils/testdata, where unknownItems.test.js
// checks what the page shows from them: a change to the JSON on either side
// fails a test.
func TestUnknownItemViewsGolden(t *testing.T) {
	row := func(id int64, status string, price sql.NullInt64, unit int64, source string) db.ListUnknownItemsRow {
		return db.ListUnknownItemsRow{
			ID: id, Label: "Unknown item", UnitPrice: unit, BranchName: "Centro", BranchInvoiceCode: "SA/1",
			LabelStatus: status, LabelName: "cup set 6pcs basic-Glasses", LabelCode: "CS3850-",
			LabelBarcode: exampleLabelBarcode, LabelPrice: price, ResolvedSource: source,
			ResolvedName: "cup set 6pcs basic-Glasses", ResolvedBarcode: exampleLabelBarcode, AutoResolved: source != "",
		}
	}
	views := unknownItemViews([]db.ListUnknownItemsRow{
		row(1, "read", sql.NullInt64{Int64: 1200, Valid: true}, 1200, db.ProductSourceLabelPhoto), // the user's label, sold at $12
		row(2, "read", sql.NullInt64{Int64: 1200, Valid: true}, 1000, db.ProductSourceLabelPhoto), // sold at $10
		row(3, "read", sql.NullInt64{}, 1000, ""),                                                 // no price on the label
		row(4, "failed", sql.NullInt64{}, 1000, ""),
		row(5, "", sql.NullInt64{}, 1000, ""), // reader off
	})
	require.False(t, views[0].LabelPriceMismatch)
	require.True(t, views[1].LabelPriceMismatch)
	require.False(t, views[2].LabelPriceMismatch)

	out, err := json.MarshalIndent(views, "", "  ")
	require.NoError(t, err)
	path := filepath.Join("..", "ui", "src", "utils", "testdata", "unknown_item_views.json")
	require.NoError(t, os.MkdirAll(filepath.Dir(path), 0o755))
	require.NoError(t, os.WriteFile(path, append(out, '\n'), 0o644))
}
