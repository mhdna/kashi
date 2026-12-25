package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/mhdna/kashi/token"
	"github.com/sqlc-dev/pqtype"
)

var (
	errUnknownCommandType      = errors.New("unknown or unsupported command type")
	errCommandRegisterMismatch = errors.New("command does not belong to this register")
	errRegisterBranchMismatch  = errors.New("register does not belong to this branch")
)

// allowedBranchCommandTypes gates what an admin can enqueue -- adding a new
// remote capability means adding it here AND teaching kashi-pos's command
// executor (see commands.go there) how to run it via a real local function,
// never adding a type that has no corresponding, validated execution path.
var allowedBranchCommandTypes = map[string]bool{
	"update_settings":       true,
	"remote_return_invoice": true,
	// Approve or reject an attendance change request a till filed; only the
	// till that filed it can apply it (see resolveCommandTarget).
	"review_attendance_request": true,
	"set_branch_user_pin":       true,
	"print_shift_report":        true,
	"reprint_invoice":           true,
	// Edit a return or exchange's refund (kashi-pos return_edit.go).
	"edit_return_invoice": true,
	// Re-split a sale between payment methods (kashi-pos remote_payments.go).
	"change_invoice_settlement": true,
	// Let a sale be exchanged past the exchange window (kashi-pos
	// exchange_opening.go).
	"open_invoice_exchange": true,
	"sync_now":            true,
	// Fold a till's own staff record into a kashi salesperson (kashi-pos
	// salesperson_merge_command.go). Needs register_id: record ids are per till.
	"merge_salesperson": true,
	// Swap or transfer a balance in a till's open shift. allow_negative
	// (taking the source below zero) needs shift_negative_balance.
	"replace_shift_balance": true,
	// transfer_decision is never enqueued through createBranchCommand (the
	// admin-typed endpoint below) -- only by notifyBranchTransferDecision
	// in api/transfer.go, straight from an approve/cancel. Listed here
	// anyway so this map stays the single place documenting every command
	// type kashi-pos's executor needs to know.
	"transfer_decision": true,
	// cancel_record is likewise only enqueued by cancelBranchExpense /
	// cancelBranchLoan, never typed in by an admin.
	"cancel_record": true,
	// set_expense_from_central: only enqueued by
	// adminSetBranchExpenseFromCentral.
	"set_expense_from_central": true,
	// cart_override: only enqueued by setLiveCartOverride (live_cart.go),
	// which checks the sale is the one on screen.
	"cart_override": true,
}

type createBranchCommandRequest struct {
	Type    string          `json:"type" binding:"required"`
	Payload json.RawMessage `json:"payload" binding:"required"`
	// RegisterID addresses one register of the branch. 0 lets kashi pick:
	// a remote return goes to the register that made the sale, anything
	// else to every active register.
	RegisterID int64 `json:"register_id"`
}

// createBranchCommand is how a human admin asks a branch to do something --
// the enqueue side of the remote command channel. It never talks to
// kashi-pos directly: it writes pending rows (the audit trail) and nudges
// connected registers over the WebSocket to fetch them immediately. A
// disconnected or slow-to-notice till still picks its command up on its
// next sync tick (see branchPendingCommands).
//
// A branch-wide update_settings is also applied to branch_settings here:
// kashi is the authority for branch-wide settings, and every register
// receives the same change.
func (server *Server) createBranchCommand(ctx *gin.Context) {
	var idReq branchIDRequest
	if err := ctx.ShouldBindUri(&idReq); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	var req createBranchCommandRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if !allowedBranchCommandTypes[req.Type] {
		server.writeError(ctx, http.StatusBadRequest, errUnknownCommandType)
		return
	}

	if _, err := server.store.GetBranch(ctx, idReq.ID); err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, err)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	registerID, payload, status, err := server.resolveCommandTarget(ctx, idReq.ID, req)
	if err != nil {
		server.writeError(ctx, status, err)
		return
	}

	if req.Type == "update_settings" && registerID == 0 {
		payload, err = server.applyBranchSettingsPatch(ctx, idReq.ID, req.Payload)
		if err != nil {
			if errors.Is(err, errNoBranchSettings) {
				server.writeError(ctx, http.StatusConflict, err)
				return
			}
			server.writeError(ctx, http.StatusBadRequest, err)
			return
		}
	}

	// The PASETO payload only carries the operator's username (see
	// token.Payload) -- resolve it to a real user id so the audit trail
	// (branch_commands.issued_by) is a durable FK, not a name that could
	// later be renamed or reused.
	tokenPayload := ctx.MustGet(authoizationPayloadKey).(*token.Payload)
	userID, err := server.callerID(ctx, tokenPayload)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	commands, err := server.enqueueBranchCommand(ctx, idReq.ID, registerID, req.Type, payload, userID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	var first any
	if len(commands) > 0 {
		first = publicCommand(commands[0])
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"command": first, "commands": publicCommands(commands)})
}

// resolveCommandTarget picks the register a command goes to and the payload
// it carries. An explicit RegisterID must belong to the branch. Otherwise
// commands about one sale or shift go to the till that has it (only that
// till's database knows it), and anything else to every active register.
func (server *Server) resolveCommandTarget(ctx *gin.Context, branchID int64, req createBranchCommandRequest) (int64, json.RawMessage, int, error) {
	payload := req.Payload
	switch req.Type {
	case "review_attendance_request":
		// The admin names kashi's own branch_attendance_changes row: request
		// ids are per till, so only the row knows which register filed it and
		// under which ref. The till gets that ref plus who decided.
		var target struct {
			ChangeID int64 `json:"change_id"`
			Approved bool  `json:"approved"`
		}
		if err := json.Unmarshal(req.Payload, &target); err != nil || target.ChangeID <= 0 {
			return 0, nil, http.StatusBadRequest, errors.New("review_attendance_request needs change_id")
		}
		change, err := server.store.GetBranchAttendanceChange(ctx, target.ChangeID)
		if err != nil {
			return 0, nil, statusForLookup(err), err
		}
		if change.BranchID != branchID || change.Kind != "complaint" {
			return 0, nil, http.StatusBadRequest, errors.New("that isn't an attendance request of this branch")
		}
		actor := "kashi"
		if p, ok := ctx.Get(authoizationPayloadKey); ok {
			if tokenPayload, ok := p.(*token.Payload); ok && tokenPayload.Username != "" {
				actor = "kashi: " + tokenPayload.Username
			}
		}
		forwarded, err := json.Marshal(map[string]any{
			"client_ref": change.ClientRef,
			"approved":   target.Approved,
			"actor":      actor,
		})
		if err != nil {
			return 0, nil, http.StatusInternalServerError, err
		}
		return change.RegisterID, forwarded, 0, nil

	case "remote_return_invoice", "reprint_invoice":
		var target struct {
			ClientRef    string                   `json:"client_ref"`
			Cancel       bool                     `json:"cancel"`
			Replacements []remoteReplacementInput `json:"replacements"`
		}
		if err := json.Unmarshal(req.Payload, &target); err != nil || target.ClientRef == "" {
			return 0, nil, http.StatusBadRequest, fmt.Errorf("%s needs the sale's client_ref", req.Type)
		}
		invoice, err := server.store.GetBranchInvoiceByClientRef(ctx, db.GetBranchInvoiceByClientRefParams{
			BranchID:  branchID,
			ClientRef: target.ClientRef,
		})
		if err != nil {
			return 0, nil, statusForLookup(err), err
		}
		// An invoice imported from the old POS (historical) lives on no till:
		// its register never pairs, so the command would wait forever.
		if invoice.Historical {
			return 0, nil, http.StatusBadRequest, errors.New("this invoice was imported from the old POS; no till has it")
		}
		// A cancel is a full return of a sale (see kashi-pos's CancelInvoice);
		// the till re-checks all of this, refusing here just answers the admin
		// at once instead of through a failed command later.
		if req.Type == "remote_return_invoice" && target.Cancel {
			if invoice.Kind != "sales" {
				return 0, nil, http.StatusBadRequest, errors.New("only a sale can be cancelled")
			}
			if invoice.CancelledAt.Valid {
				return 0, nil, http.StatusBadRequest, errors.New("this sale is already cancelled")
			}
		}
		if req.Type == "remote_return_invoice" {
			if err := remoteReturnPayments(req.Payload, target.Cancel); err != nil {
				return 0, nil, http.StatusBadRequest, err
			}
		}
		if req.Type == "remote_return_invoice" && len(target.Replacements) > 0 {
			if target.Cancel {
				return 0, nil, http.StatusBadRequest, errors.New("a cancel can't take replacement items")
			}
			payload, err = server.withTillReplacements(ctx, req.Payload, target.Replacements)
			if err != nil {
				return 0, nil, http.StatusBadRequest, err
			}
		}
		return invoice.RegisterID, payload, 0, nil

	case "edit_return_invoice":
		var target struct {
			ClientRef string `json:"client_ref"`
		}
		if err := json.Unmarshal(req.Payload, &target); err != nil || target.ClientRef == "" {
			return 0, nil, http.StatusBadRequest, errors.New("edit_return_invoice needs the return's client_ref")
		}
		invoice, err := server.store.GetBranchInvoiceByClientRef(ctx, db.GetBranchInvoiceByClientRefParams{BranchID: branchID, ClientRef: target.ClientRef})
		if err != nil {
			return 0, nil, statusForLookup(err), err
		}
		if invoice.Historical {
			return 0, nil, http.StatusBadRequest, errors.New("this invoice was imported from the old POS; no till has it")
		}
		if invoice.Kind != "return" && invoice.Kind != "exchange" {
			return 0, nil, http.StatusBadRequest, errors.New("only a return or an exchange can have its refund edited")
		}
		return invoice.RegisterID, payload, 0, nil

	case "print_shift_report":
		// The admin names kashi's branch_shifts row; the till needs its own
		// shift id, which that row recorded when the shift was reported.
		var target struct {
			ShiftID int64 `json:"shift_id"`
		}
		if err := json.Unmarshal(req.Payload, &target); err != nil || target.ShiftID <= 0 {
			return 0, nil, http.StatusBadRequest, errors.New("print_shift_report needs shift_id")
		}
		shift, err := server.store.GetBranchShift(ctx, target.ShiftID)
		if err != nil {
			return 0, nil, statusForLookup(err), err
		}
		if shift.BranchID != branchID {
			return 0, nil, http.StatusBadRequest, errors.New("shift does not belong to this branch")
		}
		payload, err = json.Marshal(map[string]any{"shift_id": shift.ID, "branch_shift_id": shift.BranchShiftID})
		if err != nil {
			return 0, nil, http.StatusInternalServerError, err
		}
		return shift.RegisterID, payload, 0, nil

	case "replace_shift_balance":
		return server.resolveReplaceShiftBalanceTarget(ctx, branchID, req)

	case "change_invoice_settlement":
		return server.resolveChangeSettlementTarget(ctx, branchID, req.Payload)

	case "open_invoice_exchange":
		return server.resolveOpenExchangeTarget(ctx, branchID, req.Payload)

	case "merge_salesperson":
		return server.resolveMergeSalespersonTarget(ctx, branchID, req)
	}

	if req.RegisterID != 0 {
		register, err := server.store.GetBranchRegister(ctx, req.RegisterID)
		if err != nil || register.BranchID != branchID {
			return 0, nil, http.StatusBadRequest, errRegisterBranchMismatch
		}
	}
	return req.RegisterID, payload, 0, nil
}

// remoteReplacementInput is one product the admin picked to give the
// customer in exchange, as kashi knows it.
type remoteReplacementInput struct {
	VariantID int64 `json:"variant_id"`
	Quantity  int64 `json:"quantity"`
}

// remoteReplacementPayload is the same line as the till knows it: kashi's
// variant ids mean nothing there, so it gets the variant's uid (what the
// product sync stamps on its local product) and barcode as a fallback for
// a product that hasn't synced its uid yet. See commands.go in kashi-pos.
type remoteReplacementPayload struct {
	ProductUID string `json:"product_uid"`
	Barcode    string `json:"barcode"`
	Quantity   int64  `json:"quantity"`
}

// withTillReplacements turns an exchange's replacement lines into the till's
// identifiers and puts them back in the payload, leaving every other field
// as the admin sent it. The till still prices them from its own lists.
func (server *Server) withTillReplacements(ctx *gin.Context, raw json.RawMessage, inputs []remoteReplacementInput) (json.RawMessage, error) {
	lines := make([]remoteReplacementPayload, 0, len(inputs))
	for _, in := range inputs {
		if in.VariantID <= 0 || in.Quantity <= 0 {
			return nil, errors.New("each replacement needs a product and a positive quantity")
		}
		variant, err := server.store.GetProductVariant(ctx, in.VariantID)
		if err != nil {
			return nil, fmt.Errorf("replacement product %d not found", in.VariantID)
		}
		if !variant.IsActive {
			return nil, fmt.Errorf("replacement %s is inactive", variant.Barcode)
		}
		lines = append(lines, remoteReplacementPayload{
			ProductUID: variant.Uid.String(),
			Barcode:    variant.Barcode,
			Quantity:   in.Quantity,
		})
	}
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		return nil, err
	}
	encoded, err := json.Marshal(lines)
	if err != nil {
		return nil, err
	}
	fields["replacements"] = encoded
	return json.Marshal(fields)
}

var errNegativeBalanceNotAllowed = errors.New("taking a balance below zero needs the Negative Balance Transfers permission")

// replaceShiftBalancePayload is what the till's replace_shift_balance
// executor reads (commands.go in kashi-pos). Payment methods go by name:
// that's how the till matches the cashbox accounts kashi syncs to it.
type replaceShiftBalancePayload struct {
	FromAccount   string `json:"from_account"`
	ToAccount     string `json:"to_account"`
	AmountCents   int64  `json:"amount_cents"`
	AllowNegative bool   `json:"allow_negative"`
}

// resolveReplaceShiftBalanceTarget validates a balance swap and picks the
// one register whose open shift it changes: unlike sync_now, fanning it out
// would apply the same swap once per till.
func (server *Server) resolveReplaceShiftBalanceTarget(ctx *gin.Context, branchID int64, req createBranchCommandRequest) (int64, json.RawMessage, int, error) {
	var p replaceShiftBalancePayload
	if err := json.Unmarshal(req.Payload, &p); err != nil {
		return 0, nil, http.StatusBadRequest, errors.New("replace_shift_balance needs from_account, to_account and amount_cents")
	}
	p.FromAccount = strings.TrimSpace(p.FromAccount)
	p.ToAccount = strings.TrimSpace(p.ToAccount)
	if p.FromAccount == "" || p.ToAccount == "" || strings.EqualFold(p.FromAccount, p.ToAccount) {
		return 0, nil, http.StatusBadRequest, errors.New("choose two different payment methods")
	}
	if p.AmountCents <= 0 {
		return 0, nil, http.StatusBadRequest, errors.New("enter a positive amount")
	}
	if p.AllowNegative {
		access, ok := currentAccess(ctx)
		if !ok || !access.canEdit("shift_negative_balance") {
			return 0, nil, http.StatusForbidden, errNegativeBalanceNotAllowed
		}
	}

	registerID := req.RegisterID
	if registerID != 0 {
		register, err := server.store.GetBranchRegister(ctx, registerID)
		if err != nil || register.BranchID != branchID {
			return 0, nil, http.StatusBadRequest, errRegisterBranchMismatch
		}
	} else {
		ids, err := server.store.ListActiveBranchRegisterIDs(ctx, branchID)
		if err != nil {
			return 0, nil, http.StatusInternalServerError, err
		}
		if len(ids) != 1 {
			return 0, nil, http.StatusBadRequest, errors.New("choose the register whose shift to change")
		}
		registerID = ids[0]
	}

	payload, err := json.Marshal(p)
	if err != nil {
		return 0, nil, http.StatusInternalServerError, err
	}
	return registerID, payload, 0, nil
}

func statusForLookup(err error) int {
	if errors.Is(err, sql.ErrNoRows) {
		return http.StatusNotFound
	}
	return http.StatusInternalServerError
}

// enqueueBranchCommand is the shared write side of the remote command
// channel: it writes one pending row per target register (the audit trail)
// and nudges each over the WebSocket if it's connected. registerID 0 fans
// the command out to every active register of the branch, so each till
// acks its own copy. A disconnected or slow-to-notice till still picks its
// command up on its next sync tick (see branchPendingCommands).
func (server *Server) enqueueBranchCommand(ctx *gin.Context, branchID, registerID int64, cmdType string, payload json.RawMessage, issuedBy int64) ([]db.BranchCommand, error) {
	registerIDs := []int64{registerID}
	if registerID == 0 {
		var err error
		registerIDs, err = server.store.ListActiveBranchRegisterIDs(ctx, branchID)
		if err != nil {
			return nil, err
		}
	}

	commands := make([]db.BranchCommand, 0, len(registerIDs))
	for _, id := range registerIDs {
		command, err := server.store.CreateBranchCommand(ctx, db.CreateBranchCommandParams{
			BranchID:   branchID,
			RegisterID: id,
			Type:       cmdType,
			Payload:    payload,
			IssuedBy:   issuedBy,
		})
		if err != nil {
			return commands, err
		}
		commands = append(commands, command)
		server.branchHub.notifyRegister(id, branchWSMessage{Type: "command", CommandID: command.ID})
	}
	return commands, nil
}

// listBranchCommands is the admin-facing audit trail for one branch --
// every command ever issued to any of its registers, its payload, and its
// final result (or that it's still pending).
func (server *Server) listBranchCommands(ctx *gin.Context) {
	var idReq branchIDRequest
	if err := ctx.ShouldBindUri(&idReq); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	var req struct {
		PageSize int32 `form:"page_size,default=10" binding:"min=5,max=100"`
		PageID   int32 `form:"page_id,default=0" binding:"min=0"`
	}
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}

	commands, err := server.store.ListBranchCommands(ctx, db.ListBranchCommandsParams{
		BranchID: idReq.ID,
		Limit:    req.PageSize,
		Offset:   req.PageID,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	for i := range commands {
		commands[i].Payload = withoutCommandSecrets(commands[i].Payload)
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"branch_commands": commands})
}

// branchPendingCommands is the branch-facing poll side -- called every
// sync tick regardless of whether a WebSocket push was received, the same
// dual-path guarantee every other pushed entity gets (see
// branch_catchup.go). A branch that was offline when a command was issued
// simply finds it here the next time it's back.
func (server *Server) branchPendingCommands(ctx *gin.Context) {
	registerID := ctx.MustGet(registerIDKey).(int64)

	commands, err := server.store.ListPendingBranchCommands(ctx, registerID)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	server.writeJSON(ctx, http.StatusOK, envelope{"commands": commands})
}

type ackBranchCommandRequest struct {
	Status string          `json:"status" binding:"required,oneof=success failed"`
	Result json.RawMessage `json:"result"`
	Error  string          `json:"error"`
}

// ackBranchCommand is how a branch reports what happened after it executed
// a command -- kashi never re-derives or double-checks the outcome, it
// records exactly what kashi-pos's real service function returned, the
// same "branch is decisive" principle already applied to invoices.
func (server *Server) ackBranchCommand(ctx *gin.Context) {
	var req branchInvoiceIDRequest // {id} — reused, same uri shape
	if err := ctx.ShouldBindUri(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	var body ackBranchCommandRequest
	if err := ctx.ShouldBindJSON(&body); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}

	registerID := ctx.MustGet(registerIDKey).(int64)
	command, err := server.store.GetBranchCommand(ctx, req.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, err)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if command.RegisterID != registerID {
		server.writeError(ctx, http.StatusForbidden, errCommandRegisterMismatch)
		return
	}

	var errText sql.NullString
	if body.Error != "" {
		errText = sql.NullString{String: body.Error, Valid: true}
	}
	var result pqtype.NullRawMessage
	if len(body.Result) > 0 {
		result = pqtype.NullRawMessage{RawMessage: body.Result, Valid: true}
	}

	updated, err := server.store.CompleteBranchCommand(ctx, db.CompleteBranchCommandParams{
		ID:     req.ID,
		Status: body.Status,
		Result: result,
		Error:  errText,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}

	server.writeJSON(ctx, http.StatusOK, envelope{"command": updated})
}

type listAllBranchCommandsRequest struct {
	BranchID   int64  `form:"branch_id"`
	RegisterID int64  `form:"register_id"`
	Status     string `form:"status" binding:"omitempty,oneof=pending success failed cancelled"`
	Type       string `form:"type"`
	PageSize   int32  `form:"page_size,default=14" binding:"min=5,max=100"`
	PageID     int32  `form:"page_id,default=0" binding:"min=0"`
}

// listAllBranchCommands backs the Commands page: every command across
// branches (or one), filterable, with the total for paging.
func (server *Server) listAllBranchCommands(ctx *gin.Context) {
	var req listAllBranchCommandsRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	rows, err := server.store.ListBranchCommandsPage(ctx, db.ListBranchCommandsPageParams{
		BranchID:   req.BranchID,
		RegisterID: req.RegisterID,
		Status:     req.Status,
		Type:       req.Type,
		PageSize:   req.PageSize,
		PageOffset: req.PageID,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	total, err := server.store.CountBranchCommands(ctx, db.CountBranchCommandsParams{
		BranchID:   req.BranchID,
		RegisterID: req.RegisterID,
		Status:     req.Status,
		Type:       req.Type,
	})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	for i := range rows {
		rows[i].Payload = withoutCommandSecrets(rows[i].Payload)
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"commands": rows, "total": total})
}

// branchCommandSummary is one row per branch (queued, failed in the last
// day) for the Commands page sidebar and the nav dot.
func (server *Server) branchCommandSummary(ctx *gin.Context) {
	rows, err := server.store.BranchCommandSummary(ctx)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"branches": rows})
}

// cancelBranchCommand withdraws a command no till has acked yet. A till
// that already fetched it may still run it; its ack then overwrites the
// cancel, so the row shows what really happened.
func (server *Server) cancelBranchCommand(ctx *gin.Context) {
	var req branchInvoiceIDRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	command, err := server.store.CancelBranchCommand(ctx, req.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			server.writeError(ctx, http.StatusConflict, errors.New("only a pending command can be cancelled"))
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"command": publicCommand(command)})
}

// retryBranchCommand queues a fresh copy of a failed or cancelled command
// for the same register. The original row stays as it was, for the record.
func (server *Server) retryBranchCommand(ctx *gin.Context) {
	var req branchInvoiceIDRequest
	if err := ctx.ShouldBindUri(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	original, err := server.store.GetBranchCommand(ctx, req.ID)
	if err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	if original.Status != "failed" && original.Status != "cancelled" {
		server.writeError(ctx, http.StatusConflict, errors.New("only a failed or cancelled command can be retried"))
		return
	}
	if commandSecretsCleared(original.Payload) {
		server.writeError(ctx, http.StatusConflict, errCommandSecretGone)
		return
	}
	issuedBy := server.currentUserID(ctx)
	if !issuedBy.Valid {
		server.writeError(ctx, http.StatusInternalServerError, errors.New("cannot resolve the current user"))
		return
	}
	commands, err := server.enqueueBranchCommand(ctx, original.BranchID, original.RegisterID, original.Type, original.Payload, issuedBy.Int64)
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.writeJSON(ctx, http.StatusOK, envelope{"command": publicCommand(commands[0])})
}

// resolveMergeSalespersonTarget checks a merge_salesperson before it is
// queued: it names one register of the branch (the till-only record's id
// means something only there) and a salesperson of this branch.
func (server *Server) resolveMergeSalespersonTarget(ctx *gin.Context, branchID int64, req createBranchCommandRequest) (int64, json.RawMessage, int, error) {
	var target struct {
		LocalID       int64 `json:"local_id"`
		SalespersonID int64 `json:"salesperson_id"`
	}
	if err := json.Unmarshal(req.Payload, &target); err != nil || target.LocalID <= 0 || target.SalespersonID <= 0 {
		return 0, nil, http.StatusBadRequest, errors.New("merge_salesperson needs local_id and salesperson_id")
	}
	if req.RegisterID == 0 {
		return 0, nil, http.StatusBadRequest, errors.New("merge_salesperson needs the till's register_id")
	}
	register, err := server.store.GetBranchRegister(ctx, req.RegisterID)
	if err != nil || register.BranchID != branchID {
		return 0, nil, http.StatusBadRequest, errRegisterBranchMismatch
	}
	person, err := server.store.GetSalesperson(ctx, target.SalespersonID)
	if err != nil {
		return 0, nil, statusForLookup(err), err
	}
	if !person.BranchID.Valid || person.BranchID.Int64 != branchID {
		return 0, nil, http.StatusBadRequest, errors.New("that salesperson isn't on this branch")
	}
	return req.RegisterID, req.Payload, 0, nil
}
