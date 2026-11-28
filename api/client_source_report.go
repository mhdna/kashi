package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

type clientSourceReportRequest struct {
	From      string  `form:"from"` // YYYY-MM-DD, the business day, inclusive
	To        string  `form:"to"`
	BranchIDs []int64 `form:"branch_ids"`
}

// getClientSourceReport is the "How They Found Us" page: the options, and the
// customers added in the period counted per answer and branch. source_id 0 is
// "didn't answer", branch_id 0 "no branch".
func (server *Server) getClientSourceReport(ctx *gin.Context) {
	var req clientSourceReportRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	fromAt, toAt, err := salespersonPerformanceRequest{From: req.From, To: req.To}.bounds()
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	sources, err := server.store.ListClientSources(ctx)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	rows, err := server.store.ClientSourceReport(ctx, db.ClientSourceReportParams{
		FromAt: fromAt, ToAt: toAt, BranchIds: req.BranchIDs,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"sources": sources, "rows": rows})
}
