package api

import (
	"database/sql"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// Staff viewing pictures: the avatar the till's Attendance page shows in
// place of initials, picked for looks. Separate from the face photo in
// salesperson_photo.go, which the till hands to the attendance machine: a
// viewing picture never goes to the machine. Same checks as the face photo
// (JPEG or PNG, not a thumbnail); the browser crops and shrinks it first.

// setSalespersonViewPhoto stores (or replaces) the viewing picture, sent as
// the multipart field "photo".
func (server *Server) setSalespersonViewPhoto(ctx *gin.Context) {
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	file, _, err := ctx.Request.FormFile("photo")
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, errSalespersonPhotoMissing)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxSalespersonPhotoBytes+1))
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	contentType, err := checkSalespersonPhoto(data)
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if _, err := server.store.GetSalesperson(ctx, uri.ID); err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	if err := server.store.UpsertSalespersonViewPhoto(ctx, db.UpsertSalespersonViewPhotoParams{
		SalespersonID: uri.ID, ContentType: contentType, Data: data,
	}); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.finishSalespersonViewPhoto(ctx, uri.ID, photoSha(data))
}

// deleteSalespersonViewPhoto removes the viewing picture; the till goes back
// to initials.
func (server *Server) deleteSalespersonViewPhoto(ctx *gin.Context) {
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if _, err := server.store.GetSalesperson(ctx, uri.ID); err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	if err := server.store.DeleteSalespersonViewPhoto(ctx, uri.ID); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.finishSalespersonViewPhoto(ctx, uri.ID, "")
}

func (server *Server) finishSalespersonViewPhoto(ctx *gin.Context, id int64, sha string) {
	salesperson, err := server.store.SetSalespersonViewPhotoSha(ctx, db.SetSalespersonViewPhotoShaParams{ID: id, ViewPhotoSha: sha})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if salesperson.BranchID.Valid {
		server.branchHub.notify(salesperson.BranchID.Int64, branchWSMessage{Type: "salesperson_updated"})
	}
	ctx.JSON(http.StatusOK, salesperson)
}

// getSalespersonViewPhoto serves the viewing picture to the admin UI.
func (server *Server) getSalespersonViewPhoto(ctx *gin.Context) {
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	photo, err := server.store.GetSalespersonViewPhoto(ctx, uri.ID)
	if err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	ctx.Header("Cache-Control", "private, no-cache")
	ctx.Data(http.StatusOK, photo.ContentType, photo.Data)
}

// branchSalespersonViewPhoto serves a viewing picture to the till, only for
// its own branch's staff. The ETag is view_photo_sha, so an unchanged
// picture is a 304.
func (server *Server) branchSalespersonViewPhoto(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	notFound := errors.New("no such picture for this branch")
	salesperson, err := server.store.GetSalesperson(ctx, uri.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, notFound)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if !salesperson.BranchID.Valid || salesperson.BranchID.Int64 != branchID || salesperson.ViewPhotoSha == "" {
		server.writeError(ctx, http.StatusNotFound, notFound)
		return
	}
	etag := `"` + salesperson.ViewPhotoSha + `"`
	if ctx.GetHeader("If-None-Match") == etag {
		ctx.Status(http.StatusNotModified)
		return
	}
	photo, err := server.store.GetSalespersonViewPhoto(ctx, uri.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, notFound)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.Header("ETag", `"`+photoSha(photo.Data)+`"`)
	ctx.Header("Cache-Control", "private, no-cache")
	ctx.Data(http.StatusOK, photo.ContentType, photo.Data)
}
