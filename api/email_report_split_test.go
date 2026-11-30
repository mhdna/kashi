package api

import (
	"bytes"
	"database/sql"
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

// splitTestResend is a fake Resend that keeps the last email sent.
func splitTestResend(t *testing.T) *resendEmail {
	var sent resendEmail
	resend := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		require.NoError(t, json.Unmarshal(body, &sent))
		w.Write([]byte(`{"id":"email-9"}`))
	}))
	t.Cleanup(resend.Close)
	base := resendAPIBase
	t.Cleanup(func() { resendAPIBase = base })
	resendAPIBase = resend.URL
	return &sent
}

// sendSplitTestReport posts a day report for 2026-10-07 with settings'
// split default and an optional per-send override, and returns what went
// out plus the history row.
func sendSplitTestReport(t *testing.T, settingsSplit bool, override *bool, format string) (*resendEmail, db.CreateEmailReportParams) {
	sent := splitTestResend(t)
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetEmailResendAPIKey(gomock.Any()).Return("re_test", nil)
	store.EXPECT().GetEmailSettings(gomock.Any()).Return(db.GetEmailSettingsRow{
		EmailSenderAddress: "reports@grandbz.com", EmailBusinessName: "Grand Bazaar",
		EmailGroupByRegister: true, EmailSplitByRegister: settingsSplit,
	}, nil)
	store.EXPECT().ListEmailReportInvoices(gomock.Any(), gomock.Any()).Return(emailReportRegisterRows(), nil)
	var logged db.CreateEmailReportParams
	store.EXPECT().CreateEmailReport(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, arg db.CreateEmailReportParams) (db.EmailReport, error) {
			logged = arg
			return db.EmailReport{ID: 1, Status: arg.Status}, nil
		})
	server := newTestServer(t, store)
	req := map[string]any{"scope": "day", "from": "2026-10-07", "recipients": "a@x.com", "format": format}
	if override != nil {
		req["split_by_register"] = *override
	}
	body, _ := json.Marshal(req)
	request := httptest.NewRequest(http.MethodPost, "/email_reports", bytes.NewReader(body))
	addAuthorization(t, request, server.tokenMaker, authorizationTypeBearer, "admin", time.Minute)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	return sent, logged
}

func decodeAttachment(t *testing.T, a resendAttachment) []byte {
	data, err := base64.StdEncoding.DecodeString(a.Content)
	require.NoError(t, err)
	return data
}

// The reported case: an Excel report with Settings' split on goes out as
// one workbook per register, each holding only that register's invoices.
func TestSendEmailReportSplitByRegisterXLSX(t *testing.T) {
	sent, logged := sendSplitTestReport(t, true, nil, "xlsx")

	names := []string{
		"grandbazaar-centro-ct1-2026-10-07.xlsx",
		"grandbazaar-centro-ct2-2026-10-07.xlsx",
		"grandbazaar-hara-hr1-2026-10-07.xlsx",
	}
	require.Len(t, sent.Attachments, 3)
	want := map[string]struct {
		label    string
		invoices []string
		total    string
	}{
		names[0]: {"Centro · CT1 · 2026-10-07", []string{"C1-2", "C1-1"}, "70.00"},
		names[1]: {"Centro · CT2 · 2026-10-07", []string{"C2-1"}, "20.00"},
		names[2]: {"Hara · HR1 · 2026-10-07", []string{"H-1"}, "10.00"},
	}
	for i, a := range sent.Attachments {
		require.Equal(t, names[i], a.Filename)
		f, err := excelize.OpenReader(bytes.NewReader(decodeAttachment(t, a)))
		require.NoError(t, err)
		rows, err := f.GetRows("Invoices")
		require.NoError(t, err)
		w := want[a.Filename]
		require.Equal(t, w.label, rows[1][0])
		// Header on row 5, then straight into invoices: no register section
		// or subtotal in a one-register file.
		var invoices []string
		for _, row := range rows[5 : len(rows)-1] {
			invoices = append(invoices, row[0])
		}
		require.Equal(t, w.invoices, invoices)
		last := rows[len(rows)-1]
		require.Equal(t, "Total · "+invoiceCount(len(w.invoices)), last[0])
		require.Equal(t, w.total, last[3])
		summary, err := f.GetRows("Summary")
		require.NoError(t, err)
		require.Len(t, summary, 6) // title, label, gap, header, one register, total
		f.Close()
	}

	// The history keeps every file, the whole report's count and total.
	require.Equal(t, strings.Join(names, ", "), logged.Filename)
	require.Equal(t, int32(4), logged.InvoiceCount)
	require.Equal(t, int64(10000), logged.TotalCents)
	// The body lists each file with its count and total.
	require.Contains(t, sent.HTML, "one per register")
	require.Contains(t, sent.Text, "grandbazaar-centro-ct1-2026-10-07.xlsx: 2 invoices, 70")
	require.Contains(t, sent.Text, "grandbazaar-hara-hr1-2026-10-07.xlsx: 1 invoices, 10")
}

// CSV splits the same way.
func TestSendEmailReportSplitByRegisterCSV(t *testing.T) {
	sent, _ := sendSplitTestReport(t, true, nil, "csv")
	require.Len(t, sent.Attachments, 3)
	require.Equal(t, "grandbazaar-centro-ct2-2026-10-07.csv", sent.Attachments[1].Filename)
	require.Equal(t, "Invoice No.,Type,Date,Net Amount (USD),Net Amount (LBP)\nC2-1,Sales,07/10/2026,20,1800000\n",
		string(decodeAttachment(t, sent.Attachments[1])))
}

// The send dialog's switch beats Settings' default either way.
func TestSendEmailReportSplitOverride(t *testing.T) {
	off, on := false, true
	sent, logged := sendSplitTestReport(t, true, &off, "xlsx")
	require.Len(t, sent.Attachments, 1)
	require.Equal(t, "grandbazaar-2026-10-07.xlsx", sent.Attachments[0].Filename)
	require.Equal(t, "grandbazaar-2026-10-07.xlsx", logged.Filename)
	require.Contains(t, sent.Text, "Please find the attached sales report (grandbazaar-2026-10-07.xlsx).")

	sent, _ = sendSplitTestReport(t, false, &on, "xlsx")
	require.Len(t, sent.Attachments, 3)

	// Settings off and no override: one file, as before.
	sent, _ = sendSplitTestReport(t, false, nil, "xlsx")
	require.Len(t, sent.Attachments, 1)
}

// The preview tells the dialog every file it will attach.
func TestPreviewEmailReportSplitFilenames(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetEmailSettings(gomock.Any()).Return(db.GetEmailSettingsRow{EmailBusinessName: "Grand Bazaar"}, nil)
	store.EXPECT().ListEmailReportInvoices(gomock.Any(), gomock.Any()).Return(emailReportRegisterRows(), nil)
	server := newTestServer(t, store)
	request := httptest.NewRequest(http.MethodGet, "/email_reports/preview?scope=day&from=2026-10-07&format=xlsx&split_by_register=true", nil)
	addAuthorization(t, request, server.tokenMaker, authorizationTypeBearer, "admin", time.Minute)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	var res struct {
		Filenames []string `json:"filenames"`
	}
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &res))
	require.Equal(t, []string{
		"grandbazaar-centro-ct1-2026-10-07.xlsx",
		"grandbazaar-centro-ct2-2026-10-07.xlsx",
		"grandbazaar-hara-hr1-2026-10-07.xlsx",
	}, res.Filenames)
	// The send dialog's test reads this exact answer.
	var body map[string]any
	require.NoError(t, json.Unmarshal(recorder.Body.Bytes(), &body))
	out, err := json.MarshalIndent(body, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("../ui/src/utils/testdata/email_report_preview_split.json", append(out, '\n'), 0o644))
}

// Edges: one register, no register code, codes that slug alike, a shift,
// a date range.
func TestEmailReportPartsEdges(t *testing.T) {
	base := emailReport{split: true, format: "xlsx", filePrefix: "gb", filePeriod: "2026-10-07", label: "2026-10-07"}

	one := base
	one.rows = emailReportRegisterRows()[2:]
	require.Equal(t, []string{"gb-centro-ct1-2026-10-07.xlsx"}, emailReportFilenames(one))

	noCode := base
	noCode.rows = []emailReportRow{{ID: 1, BranchName: "Centro", GrandTotal: 100}}
	parts := emailReportParts(noCode)
	require.Equal(t, "gb-centro-2026-10-07.xlsx", parts[0].filename)
	require.Equal(t, "Centro · 2026-10-07", parts[0].label)

	alike := base
	alike.rows = []emailReportRow{
		{ID: 1, BranchName: "Centro", RegisterCode: "CT-1"},
		{ID: 2, BranchName: "Centro", RegisterCode: "CT1"},
	}
	require.Equal(t, []string{"gb-centro-ct1-2026-10-07.xlsx", "gb-centro-ct1-2026-10-07-2.xlsx"}, emailReportFilenames(alike))

	shift := base
	shift.filePeriod = "shift-12-2026-10-07"
	shift.rows = emailReportRegisterRows()[2:]
	require.Equal(t, []string{"gb-centro-ct1-shift-12-2026-10-07.xlsx"}, emailReportFilenames(shift))

	// Not split: the whole report as it was.
	whole := base
	whole.split = false
	whole.filename = "gb-2026-10-07.xlsx"
	whole.rows = emailReportRegisterRows()
	require.Equal(t, []string{"gb-2026-10-07.xlsx"}, emailReportFilenames(whole))
}

// A shift report split by register names files after the shift.
func TestBuildEmailReportShiftSplit(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetEmailSettings(gomock.Any()).Return(db.GetEmailSettingsRow{EmailBusinessName: "Grand Bazaar", EmailSplitByRegister: true}, nil)
	store.EXPECT().GetBranchShift(gomock.Any(), int64(12)).Return(db.BranchShift{
		ID: 12, BranchID: 10, OccurredAt: time.Date(2026, 10, 7, 20, 0, 0, 0, time.UTC),
	}, nil)
	store.EXPECT().GetBranch(gomock.Any(), int64(10)).Return(db.Branch{ID: 10, Name: "Centro", Timezone: "Asia/Beirut"}, nil)
	rows := emailReportRegisterRows()[1:3]
	shiftRows := make([]db.ListEmailReportShiftInvoicesRow, len(rows))
	for i, row := range rows {
		shiftRows[i] = db.ListEmailReportShiftInvoicesRow(row)
	}
	store.EXPECT().ListEmailReportShiftInvoices(gomock.Any(), int64(12)).Return(shiftRows, nil)
	server := newTestServer(t, store)
	report, err := server.buildEmailReport(t.Context(), emailReportRequest{Scope: "shift", ShiftID: 12, Format: "csv"})
	require.NoError(t, err)
	require.Equal(t, []string{
		"grandbazaar-centro-ct1-shift-12-2026-10-07.csv",
		"grandbazaar-centro-ct2-shift-12-2026-10-07.csv",
	}, emailReportFilenames(report))
}

// Over hundreds of random reports, the split files hold every invoice
// exactly once, one register each, and their totals add up to the report's
// total; each file's own totals row equals its invoices.
func TestEmailReportSplitRandomized(t *testing.T) {
	rng := rand.New(rand.NewSource(7))
	branches := []string{"Centro", "Hara", "Sour"}
	codes := []string{"CT1", "CT2", "HR1", "S1", ""}
	for iter := 0; iter < 400; iter++ {
		n := 1 + rng.Intn(40)
		rows := make([]emailReportRow, n)
		var total int64
		for i := range rows {
			rows[i] = emailReportRow{
				ID:                int64(i + 1),
				BranchInvoiceCode: fmt.Sprintf("INV-%d", i+1),
				Kind:              []string{"sales", "return"}[rng.Intn(2)],
				GrandTotal:        int64(rng.Intn(200000) - 40000),
				BranchName:        branches[rng.Intn(len(branches))],
				RegisterCode:      codes[rng.Intn(len(codes))],
				LocalAt:           time.Date(2026, 10, 7, rng.Intn(24), rng.Intn(60), 0, 0, time.UTC),
				ExchangeRate:      90000,
			}
			total += rows[i].GrandTotal
		}
		format := "csv"
		if iter%20 == 0 {
			format = "xlsx"
		}
		report := emailReport{
			split: true, format: format, filePrefix: "gb", filePeriod: "2026-10-07", label: "2026-10-07",
			rows: rows, total: total,
			settings: db.GetEmailSettingsRow{EmailBusinessName: "GB", EmailGroupByRegister: rng.Intn(2) == 0, EmailOldestFirst: rng.Intn(2) == 0},
		}
		parts := emailReportParts(report)
		files, err := emailReportFiles(report)
		require.NoError(t, err)
		require.Len(t, files, len(parts))

		seen := map[int64]int{}
		names := map[string]bool{}
		var sum int64
		for p, part := range parts {
			require.False(t, names[part.filename], "duplicate file name %s", part.filename)
			names[part.filename] = true
			var partSum int64
			for _, row := range part.rows {
				seen[row.ID]++
				partSum += row.GrandTotal
				require.Equal(t, part.rows[0].BranchName, row.BranchName)
				require.Equal(t, part.rows[0].RegisterCode, row.RegisterCode)
			}
			require.Equal(t, partSum, part.total)
			sum += part.total

			if format == "csv" {
				records, err := csv.NewReader(bytes.NewReader(files[p].content)).ReadAll()
				require.NoError(t, err)
				require.Len(t, records, len(part.rows)+1)
				var cents int64
				for _, record := range records[1:] {
					usd, err := strconv.ParseFloat(record[3], 64)
					require.NoError(t, err)
					cents += int64(usd*100 + map[bool]float64{true: 0.5, false: -0.5}[usd >= 0])
				}
				require.Equal(t, part.total, cents)
				continue
			}
			f, err := excelize.OpenReader(bytes.NewReader(files[p].content))
			require.NoError(t, err)
			sheet, err := f.GetRows("Invoices")
			require.NoError(t, err)
			last := sheet[len(sheet)-1]
			require.Equal(t, "Total · "+invoiceCount(len(part.rows)), last[0])
			require.Equal(t, emailXLSXMoney(part.total), last[3])
			f.Close()
		}
		require.Equal(t, total, sum)
		require.Len(t, seen, n)
		for id, count := range seen {
			require.Equal(t, 1, count, "invoice %d in %d files", id, count)
		}
	}
}

// emailXLSXMoney is how the workbook shows cents under "#,##0.00".
func emailXLSXMoney(cents int64) string {
	sign := ""
	if cents < 0 {
		sign, cents = "-", -cents
	}
	return fmt.Sprintf("%s%s.%02d", sign, groupThousands(cents/100), cents%100)
}

// A schedule sends with its own split choice, never Settings' default, and
// keeps it through create/update.
func TestEmailScheduleSplitByRegister(t *testing.T) {
	s, err := cleanEmailSchedule(emailScheduleRequestBody{
		Period: "today", Recipients: "a@x.com", Frequency: "daily", Time: "22:00", SplitByRegister: true,
	})
	require.NoError(t, err)
	require.True(t, s.SplitByRegister)

	d := emailScheduleRequest(db.EmailSchedule{ID: 1, Period: "today", Recipients: "a@x.com", SplitByRegister: true}, beirut(2026, 10, 15, 22, 0))
	require.NotNil(t, d.request.SplitByRegister)
	require.True(t, *d.request.SplitByRegister)

	d = emailScheduleRequest(db.EmailSchedule{ID: 1, Period: "today", Recipients: "a@x.com"}, beirut(2026, 10, 15, 22, 0))
	require.NotNil(t, d.request.SplitByRegister)
	require.False(t, *d.request.SplitByRegister)
}

// A scheduled run with split on attaches one file per register even when
// Settings' default is off.
func TestRunEmailScheduleSplit(t *testing.T) {
	sent := splitTestResend(t)
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetEmailResendAPIKey(gomock.Any()).Return("re_test", nil)
	store.EXPECT().GetEmailSettings(gomock.Any()).Return(db.GetEmailSettingsRow{
		EmailSenderAddress: "reports@grandbz.com", EmailBusinessName: "Grand Bazaar",
	}, nil)
	store.EXPECT().ListEmailReportInvoices(gomock.Any(), gomock.Any()).Return(emailReportRegisterRows(), nil)
	store.EXPECT().CreateEmailReport(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, arg db.CreateEmailReportParams) (db.EmailReport, error) {
			require.Equal(t, sql.NullInt64{Int64: 3, Valid: true}, arg.ScheduleID)
			return db.EmailReport{ID: 1, Status: arg.Status}, nil
		})
	store.EXPECT().RecordEmailScheduleRun(gomock.Any(), gomock.Any()).Return(nil)
	server := newTestServer(t, store)
	_, err := server.runEmailSchedule(t.Context(), db.EmailSchedule{
		ID: 3, Period: "yesterday", Recipients: "a@x.com", Format: "xlsx", SplitByRegister: true,
	}, beirut(2026, 10, 15, 8, 0))
	require.NoError(t, err)
	require.Len(t, sent.Attachments, 3)
	require.Equal(t, "grandbazaar-hara-hr1-2026-10-14.xlsx", sent.Attachments[2].Filename)
}

// Settings saves the default.
func TestUpdateEmailSettingsSplitByRegister(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().SetEmailSettings(gomock.Any(), gomock.Any()).
		DoAndReturn(func(_ any, arg db.SetEmailSettingsParams) error {
			require.True(t, arg.EmailSplitByRegister)
			return nil
		})
	store.EXPECT().GetEmailSettings(gomock.Any()).Return(db.GetEmailSettingsRow{EmailSplitByRegister: true}, nil)
	store.EXPECT().GetEmailResendAPIKey(gomock.Any()).Return("", nil)
	server := newTestServer(t, store)
	body, _ := json.Marshal(map[string]any{
		"email_sender_address": "reports@grandbz.com", "email_csv_columns": []string{"invoice_no"},
		"email_split_by_register": true,
	})
	request := httptest.NewRequest(http.MethodPut, "/email_settings", bytes.NewReader(body))
	addAuthorization(t, request, server.tokenMaker, authorizationTypeBearer, "admin", time.Minute)
	recorder := httptest.NewRecorder()
	server.router.ServeHTTP(recorder, request)
	require.Equal(t, http.StatusOK, recorder.Code, recorder.Body.String())
	require.Contains(t, recorder.Body.String(), `"email_split_by_register":true`)
}
