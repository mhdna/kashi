package api

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/internal/businesstime"
	"github.com/mhdna/kashi/util"
	"github.com/stretchr/testify/require"
)

type sourceReportBody struct {
	Sources []listedSourceRow          `json:"sources"`
	Rows    []db.ClientSourceReportRow `json:"rows"`
}

func getSourceReport(t *testing.T, server *Server, query string) sourceReportBody {
	t.Helper()
	rec := adminRequest(t, server, http.MethodGet, "/client_source_report?"+query, nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body sourceReportBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	return body
}

// Hundreds of customers over random days, branches and answers: every count
// the report gives equals the customers inserted, for any period and any
// branch pick, and hidden branches stay out.
func TestClientSourceReport(t *testing.T) {
	conn, store := referralDB(t)
	server := newTestServer(t, store)
	hash, err := util.HashPassword("report-key")
	require.NoError(t, err)
	var branches []int64
	for i := 0; i < 3; i++ {
		b, err := store.CreateBranchTx(t.Context(), db.CreateBranchTxParams{
			Name: util.RandomString(10), Code: util.RandomString(6), RegisterAPIKeyHash: hash,
		})
		require.NoError(t, err)
		branches = append(branches, b.Branch.ID)
	}
	_, err = conn.Exec(`UPDATE branches SET hidden_from_reports = true WHERE id = $1`, branches[2])
	require.NoError(t, err)
	var sourceIDs []int64
	for _, uid := range []string{sourceSocialUID, sourceFriendUID, sourceWalkingUID} {
		var id int64
		require.NoError(t, conn.QueryRow(`SELECT id FROM client_sources WHERE uid = $1`, uid).Scan(&id))
		sourceIDs = append(sourceIDs, id)
	}
	sourceIDs = append(sourceIDs, 0)

	type made struct {
		day            int
		branch, source int64
	}
	var all []made
	rng := rand.New(rand.NewSource(11))
	start := time.Date(2026, 3, 1, 0, 0, 0, 0, businesstime.Zone)
	for i := 0; i < 400; i++ {
		m := made{day: rng.Intn(20), branch: branches[rng.Intn(3)], source: sourceIDs[rng.Intn(4)]}
		// The first and last minute of a day belong to that day.
		minute := []int{0, 24*60 - 1, rng.Intn(24 * 60)}[rng.Intn(3)]
		at := start.AddDate(0, 0, m.day).Add(time.Duration(minute) * time.Minute)
		_, err := conn.Exec(`INSERT INTO clients (name, phone, created_at, branch_id, source_id)
			VALUES ('Report', $1, $2, $3, NULLIF($4::bigint, 0))`, "report-"+uuid.NewString(), at, m.branch, m.source)
		require.NoError(t, err)
		all = append(all, m)
	}
	day := func(d int) string { return start.AddDate(0, 0, d).Format(time.DateOnly) }

	for run := 0; run < 100; run++ {
		from, to := rng.Intn(20), rng.Intn(20)
		if from > to {
			from, to = to, from
		}
		picked := [][]int64{{branches[0]}, {branches[1]}, {branches[0], branches[1]}, branches}[rng.Intn(4)]
		query := fmt.Sprintf("from=%s&to=%s", day(from), day(to))
		for _, id := range picked {
			query += fmt.Sprintf("&branch_ids=%d", id)
		}
		want := map[[2]int64]int64{}
		for _, m := range all {
			for _, id := range picked {
				if m.branch == id && id != branches[2] && m.day >= from && m.day <= to {
					want[[2]int64{m.source, m.branch}]++
				}
			}
		}
		got := map[[2]int64]int64{}
		for _, r := range getSourceReport(t, server, query).Rows {
			got[[2]int64{r.SourceID, r.BranchID}] += r.ClientCount
		}
		require.Equal(t, want, got, query)
	}

	t.Run("no branch picked leaves hidden branches out", func(t *testing.T) {
		for _, r := range getSourceReport(t, server, "").Rows {
			require.NotEqual(t, branches[2], r.BranchID)
		}
	})

	t.Run("a customer with no home branch takes the till that knows them", func(t *testing.T) {
		b, err := store.CreateBranchTx(t.Context(), db.CreateBranchTxParams{
			Name: util.RandomString(10), Code: util.RandomString(6), RegisterAPIKeyHash: hash,
		})
		require.NoError(t, err)
		var id int64
		require.NoError(t, conn.QueryRow(`INSERT INTO clients (name, phone) VALUES ('Linked', $1) RETURNING id`, "report-"+uuid.NewString()).Scan(&id))
		_, err = conn.Exec(`INSERT INTO client_links (branch_id, register_id, branch_client_id, client_id) VALUES ($1, $2, 1, $3)`, b.Branch.ID, b.Register.ID, id)
		require.NoError(t, err)
		rows := getSourceReport(t, server, fmt.Sprintf("branch_ids=%d", b.Branch.ID)).Rows
		require.Equal(t, []db.ClientSourceReportRow{{SourceID: 0, BranchID: b.Branch.ID, ClientCount: 1}}, rows)
	})

	t.Run("bad dates are refused", func(t *testing.T) {
		for _, q := range []string{"from=yesterday", "to=2026-13-01", "from=2026-03-05&to=2026-03-01"} {
			rec := adminRequest(t, server, http.MethodGet, "/client_source_report?"+q, nil)
			require.Equal(t, http.StatusBadRequest, rec.Code, q)
		}
	})
}

// The page's UI test reads what the route really answers.
func TestClientSourceReportFixtureForUI(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	at := time.Date(2026, 11, 27, 10, 0, 0, 0, time.UTC)
	source := func(id int64, uid, name string, active bool) db.ListClientSourcesRow {
		return db.ListClientSourcesRow{ID: id, Uid: uuid.MustParse(uid), Name: name, SortOrder: int32(id),
			IsActive: active, CreatedAt: at, UpdatedAt: at}
	}
	store.EXPECT().ListClientSources(gomock.Any()).Return([]db.ListClientSourcesRow{
		source(1, sourceSocialUID, "Social media", true),
		source(3, sourceFriendUID, "A friend or family", true),
		source(4, sourceWalkingUID, "Walking by", true),
		source(6, "0b7e1f7c-3a2d-4f55-9d0c-6a1f2b3c4d5e", "Radio", false),
	}, nil)
	store.EXPECT().ClientSourceReport(gomock.Any(), gomock.Any()).Return([]db.ClientSourceReportRow{
		{SourceID: 0, BranchID: 3, ClientCount: 20},
		{SourceID: 1, BranchID: 3, ClientCount: 5},
		{SourceID: 1, BranchID: 7, ClientCount: 2},
		{SourceID: 3, BranchID: 7, ClientCount: 9},
		{SourceID: 4, BranchID: 0, ClientCount: 1},
		{SourceID: 4, BranchID: 3, ClientCount: 12},
	}, nil)
	server := newTestServer(t, store)

	rec := adminRequest(t, server, http.MethodGet, "/client_source_report", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var body map[string]any
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	out, err := json.MarshalIndent(body, "", "  ")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile("../ui/src/utils/testdata/client_source_report.json", append(out, '\n'), 0o644))
}
