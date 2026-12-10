package api

import (
	"bytes"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	db "github.com/mhdna/kashi/db/sqlc"
)

// Staff face photos. kashi keeps one per salesperson; the branch's till
// pulls it (photo_sha says when it changed) and hands it to the attendance
// machine, so a new employee can punch by face without anyone opening the
// machine's own admin panel. The browser resizes the picture before upload.

const (
	photoSourceUpload = "upload"
	photoSourcePunch  = "punch"
	// A photo taken from punches is refreshed at most this often.
	punchPhotoRefresh = 7 * 24 * time.Hour

	maxSalespersonPhotoBytes = 4 << 20
	// The attendance machine needs to find a face in it; anything smaller
	// than this is a thumbnail, not a usable photo.
	minSalespersonPhotoSide = 120
)

var (
	errSalespersonPhotoMissing  = errors.New("choose a photo to upload")
	errSalespersonPhotoTooLarge = fmt.Errorf("the photo is too large (over %d MB)", maxSalespersonPhotoBytes>>20)
	errSalespersonPhotoFormat   = errors.New("the photo must be a JPEG or PNG image")
	errSalespersonPhotoTooSmall = fmt.Errorf("the photo is too small (under %d pixels on a side)", minSalespersonPhotoSide)
)

type salespersonPhotoURI struct {
	ID int64 `uri:"id" binding:"required,min=1"`
}

// photoSha names a photo's content: the till compares it to what it last
// sent to the machine.
func photoSha(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:8])
}

// checkSalespersonPhoto returns the photo's content type, or why it can't be
// used.
func checkSalespersonPhoto(data []byte) (string, error) {
	if len(data) == 0 {
		return "", errSalespersonPhotoMissing
	}
	if len(data) > maxSalespersonPhotoBytes {
		return "", errSalespersonPhotoTooLarge
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" {
		return "", errSalespersonPhotoFormat
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return "", errSalespersonPhotoFormat
	}
	if cfg.Width < minSalespersonPhotoSide || cfg.Height < minSalespersonPhotoSide {
		return "", errSalespersonPhotoTooSmall
	}
	return contentType, nil
}

// setSalespersonPhoto stores (or replaces) a salesperson's face photo, sent
// as the multipart field "photo".
func (server *Server) setSalespersonPhoto(ctx *gin.Context) {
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
	if err := server.store.UpsertSalespersonPhoto(ctx, db.UpsertSalespersonPhotoParams{
		SalespersonID: uri.ID, ContentType: contentType, Data: data,
	}); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.finishSalespersonPhoto(ctx, uri.ID, photoSha(data), photoSourceUpload)
}

// deleteSalespersonPhoto removes the photo. The till leaves the face already
// on the machine alone: it only ever sends photos, never wipes them.
func (server *Server) deleteSalespersonPhoto(ctx *gin.Context) {
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if _, err := server.store.GetSalesperson(ctx, uri.ID); err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	if err := server.store.DeleteSalespersonPhoto(ctx, uri.ID); err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	server.finishSalespersonPhoto(ctx, uri.ID, "", "")
}

func (server *Server) finishSalespersonPhoto(ctx *gin.Context, id int64, sha, source string) {
	salesperson, err := server.store.SetSalespersonPhotoSha(ctx, db.SetSalespersonPhotoShaParams{ID: id, PhotoSha: sha, PhotoSource: source})
	if err != nil {
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if salesperson.BranchID.Valid {
		server.branchHub.notify(salesperson.BranchID.Int64, branchWSMessage{Type: "salesperson_updated"})
	}
	ctx.JSON(http.StatusOK, salesperson)
}

// getSalespersonPhoto serves the photo to the admin UI (fetched as a blob,
// like the other admin images).
func (server *Server) getSalespersonPhoto(ctx *gin.Context) {
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	photo, err := server.store.GetSalespersonPhoto(ctx, uri.ID)
	if err != nil {
		server.writeError(ctx, statusForLookup(err), err)
		return
	}
	serveSalespersonPhoto(ctx, photo)
}

// branchSalespersonPhoto serves a photo to the till, only for its own
// branch's staff. The ETag is photo_sha, so an unchanged photo is a 304.
// A photo taken from a punch is not served: the machine already knows that
// face, and its own low-quality snapshot could make recognition worse.
func (server *Server) branchSalespersonPhoto(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	var uri salespersonPhotoURI
	if err := ctx.ShouldBindUri(&uri); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	notFound := errors.New("no such photo for this branch")
	salesperson, err := server.store.GetSalesperson(ctx, uri.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, notFound)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	if !salesperson.BranchID.Valid || salesperson.BranchID.Int64 != branchID || salesperson.PhotoSha == "" || salesperson.PhotoSource == photoSourcePunch {
		server.writeError(ctx, http.StatusNotFound, notFound)
		return
	}
	etag := `"` + salesperson.PhotoSha + `"`
	if ctx.GetHeader("If-None-Match") == etag {
		ctx.Status(http.StatusNotModified)
		return
	}
	photo, err := server.store.GetSalespersonPhoto(ctx, uri.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			server.writeError(ctx, http.StatusNotFound, notFound)
			return
		}
		server.writeError(ctx, http.StatusInternalServerError, err)
		return
	}
	ctx.Header("ETag", `"`+photoSha(photo.Data)+`"`)
	serveSalespersonPhoto(ctx, photo)
}

func serveSalespersonPhoto(ctx *gin.Context, photo db.SalespersonPhoto) {
	ctx.Header("Cache-Control", "private, no-cache")
	ctx.Data(http.StatusOK, photo.ContentType, photo.Data)
}
