package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// On Account report: every till sale in a period with a part still owed
// "On Account", tagged with its client, so the page can group them by
// person, leave people in or out, and total what each one owes.

type onAccountReportResponse struct {
	Sales []db.OnAccountReportRow `json:"sales"`
	Total int64                   `json:"total"`
}

func (server *Server) getOnAccountReport(ctx *gin.Context) {
	var req salespersonPerformanceRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	fromAt, toAt, err := req.bounds()
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	rows, err := server.store.OnAccountReport(ctx, db.OnAccountReportParams{
		FromAt: fromAt, ToAt: toAt, BranchID: req.BranchID,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if rows == nil {
		rows = []db.OnAccountReportRow{}
	}
	var total int64
	for _, r := range rows {
		total += r.OnAccount
	}
	ctx.JSON(http.StatusOK, onAccountReportResponse{Sales: rows, Total: total})
}
