package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	mockdb "github.com/mhdna/kashi/db/mock"
	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

func testJPEG(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for x := 0; x < w; x++ {
		img.Set(x, h/2, color.RGBA{200, 100, 50, 255})
	}
	var buf bytes.Buffer
	require.NoError(t, jpeg.Encode(&buf, img, nil))
	return buf.Bytes()
}

func testPNG(t *testing.T, w, h int) []byte {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, w, h))))
	return buf.Bytes()
}

func photoUpload(t *testing.T, server *Server, id string, field string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if data != nil {
		fw, err := mw.CreateFormFile(field, "face.jpg")
		require.NoError(t, err)
		_, err = fw.Write(data)
		require.NoError(t, err)
	}
	require.NoError(t, mw.Close())
	req, err := http.NewRequest(http.MethodPut, "/salespersons/"+id+"/photo", &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	addAuthorization(t, req, server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	return rec
}

func branchGet(t *testing.T, server *Server, path, ifNoneMatch string) *httptest.ResponseRecorder {
	t.Helper()
	req := newBranchRequest(t, http.MethodGet, path, nil)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	return rec
}

var photoBranch = sql.NullInt64{Int64: testBranchID, Valid: true}

// The case the feature exists for: a JPEG is stored as sent, and photo_sha
// (what the till syncs) becomes its content hash.
func TestSetSalespersonPhoto_StoresJPEGAndSha(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 400, 500)
	sha := photoSha(data)

	gomock.InOrder(
		store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5, BranchID: photoBranch}, nil),
		store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), db.UpsertSalespersonPhotoParams{SalespersonID: 5, ContentType: "image/jpeg", Data: data}).Return(nil),
		store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), db.SetSalespersonPhotoShaParams{ID: 5, PhotoSha: sha, PhotoSource: "upload"}).
			Return(db.Salesperson{ID: 5, BranchID: photoBranch, PhotoSha: sha}, nil),
	)

	rec := photoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got db.Salesperson
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, sha, got.PhotoSha)
	require.Len(t, sha, 16)
}

func TestSetSalespersonPhoto_AcceptsPNG(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testPNG(t, 300, 300)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5}, nil)
	store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), db.UpsertSalespersonPhotoParams{SalespersonID: 5, ContentType: "image/png", Data: data}).Return(nil)
	store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), gomock.Any()).Return(db.Salesperson{ID: 5}, nil)

	rec := photoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

// Nothing is stored when the upload can't be a usable face photo.
func TestSetSalespersonPhoto_RejectsBadUploads(t *testing.T) {
	big := make([]byte, maxSalespersonPhotoBytes+10)
	copy(big, testJPEG(t, 200, 200))
	cases := map[string]struct {
		field string
		data  []byte
		want  error
	}{
		"no file":       {"photo", nil, errSalespersonPhotoMissing},
		"wrong field":   {"file", testJPEG(t, 200, 200), errSalespersonPhotoMissing},
		"empty":         {"photo", []byte{}, errSalespersonPhotoMissing},
		"text":          {"photo", []byte("hello, not a picture at all"), errSalespersonPhotoFormat},
		"gif":           {"photo", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), errSalespersonPhotoFormat},
		"broken jpeg":   {"photo", []byte("\xff\xd8\xff\xe0 not really"), errSalespersonPhotoFormat},
		"too narrow":    {"photo", testJPEG(t, minSalespersonPhotoSide-1, 400), errSalespersonPhotoTooSmall},
		"too short":     {"photo", testPNG(t, 400, minSalespersonPhotoSide-1), errSalespersonPhotoTooSmall},
		"over the size": {"photo", big, errSalespersonPhotoTooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
			store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), gomock.Any()).Times(0)
			rec := photoUpload(t, newTestServer(t, store), "5", tc.field, tc.data)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Contains(t, rec.Body.String(), tc.want.Error())
		})
	}
}

func TestSetSalespersonPhoto_UnknownSalesperson(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(9)).Return(db.Salesperson{}, sql.ErrNoRows)
	store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
	rec := photoUpload(t, newTestServer(t, store), "9", "photo", testJPEG(t, 200, 200))
	require.Equal(t, http.StatusNotFound, rec.Code)
}

func TestSetSalespersonPhoto_NeedsLogin(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	server := newTestServer(t, store)
	req, err := http.NewRequest(http.MethodPut, "/salespersons/5/photo", bytes.NewReader(nil))
	require.NoError(t, err)
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

// Replacing with the same picture keeps the same sha (the till then has
// nothing to resend); a different picture changes it.
func TestPhotoSha_FollowsContent(t *testing.T) {
	a, b := testJPEG(t, 200, 200), testJPEG(t, 201, 200)
	require.Equal(t, photoSha(a), photoSha(append([]byte(nil), a...)))
	require.NotEqual(t, photoSha(a), photoSha(b))
}

func TestDeleteSalespersonPhoto_ClearsSha(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	gomock.InOrder(
		store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5, PhotoSha: "abc"}, nil),
		store.EXPECT().DeleteSalespersonPhoto(gomock.Any(), int64(5)).Return(nil),
		store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), db.SetSalespersonPhotoShaParams{ID: 5, PhotoSha: "", PhotoSource: ""}).Return(db.Salesperson{ID: 5}, nil),
	)
	rec := adminRequest(t, newTestServer(t, store), http.MethodDelete, "/salespersons/5/photo", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestGetSalespersonPhoto_AdminGetsBytes(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 200, 200)
	store.EXPECT().GetSalespersonPhoto(gomock.Any(), int64(5)).Return(db.SalespersonPhoto{SalespersonID: 5, ContentType: "image/jpeg", Data: data}, nil)
	rec := adminRequest(t, newTestServer(t, store), http.MethodGet, "/salespersons/5/photo", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, "image/jpeg", rec.Header().Get("Content-Type"))
	require.Equal(t, data, rec.Body.Bytes())

	store.EXPECT().GetSalespersonPhoto(gomock.Any(), int64(6)).Return(db.SalespersonPhoto{}, sql.ErrNoRows)
	rec = adminRequest(t, newTestServer(t, store), http.MethodGet, "/salespersons/6/photo", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

// The till gets its own branch's photo, with the sha as ETag, and a 304 when
// it already has that one.
func TestBranchSalespersonPhoto_OwnBranch(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	stubBranchAuth(store)
	data := testJPEG(t, 300, 300)
	sha := photoSha(data)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5, BranchID: photoBranch, PhotoSha: sha}, nil).Times(2)
	store.EXPECT().GetSalespersonPhoto(gomock.Any(), int64(5)).Return(db.SalespersonPhoto{SalespersonID: 5, ContentType: "image/jpeg", Data: data}, nil).Times(1)
	server := newTestServer(t, store)

	rec := branchGet(t, server, "/branch/salesperson_photos/5", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, data, rec.Body.Bytes())
	require.Equal(t, `"`+sha+`"`, rec.Header().Get("ETag"))

	rec = branchGet(t, server, "/branch/salesperson_photos/5", `"`+sha+`"`)
	require.Equal(t, http.StatusNotModified, rec.Code)
	require.Empty(t, rec.Body.Bytes())
}

// Another branch's staff, staff with no branch, no photo, or no such
// person: all a plain 404, and the photo bytes are never read.
func TestBranchSalespersonPhoto_NotFoundCases(t *testing.T) {
	cases := map[string]struct {
		sp  db.Salesperson
		err error
	}{
		"other branch": {db.Salesperson{ID: 5, BranchID: sql.NullInt64{Int64: testBranchID + 1, Valid: true}, PhotoSha: "abc"}, nil},
		"no branch":    {db.Salesperson{ID: 5, PhotoSha: "abc"}, nil},
		"no photo":     {db.Salesperson{ID: 5, BranchID: photoBranch}, nil},
		"no person":    {db.Salesperson{}, sql.ErrNoRows},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			stubBranchAuth(store)
			store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(tc.sp, tc.err)
			store.EXPECT().GetSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
			rec := branchGet(t, newTestServer(t, store), "/branch/salesperson_photos/5", "")
			require.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}

// A till's sync feed carries photo_sha, which is how it learns to resend.
func TestSalespersonJSON_CarriesPhotoSha(t *testing.T) {
	raw, err := json.Marshal(db.Salesperson{ID: 5, PhotoSha: "0011223344556677"})
	require.NoError(t, err)
	require.Contains(t, string(raw), `"photo_sha":"0011223344556677"`)
}

// Writes the real upload answer to a fixture the UI's StaffPhotoCell test
// reads, so a renamed field on either side fails a test.
func TestSalespersonPhoto_WritesUIFixture(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 300, 300)
	sha := photoSha(data)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5}, nil)
	store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), gomock.Any()).Return(nil)
	store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), gomock.Any()).
		Return(db.Salesperson{ID: 5, Name: "Rama", Color: "#1E88E5", AttendanceUserID: "15", AttendanceUserIDSet: true, IsActive: true, IsSalesperson: true, BranchID: photoBranch, PhotoSha: sha, PhotoSource: "upload"}, nil)

	rec := photoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out bytes.Buffer
	require.NoError(t, json.Indent(&out, rec.Body.Bytes(), "", "  "))
	path := filepath.Join("..", "ui", "src", "test", "fixtures", "salesperson_with_photo.json")
	require.NoError(t, os.WriteFile(path, append(out.Bytes(), '\n'), 0o644))
}
