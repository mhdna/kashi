package api

import (
	"bytes"
	"database/sql"
	"encoding/json"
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

func viewPhotoUpload(t *testing.T, server *Server, id string, field string, data []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	if data != nil {
		fw, err := mw.CreateFormFile(field, "avatar.jpg")
		require.NoError(t, err)
		_, err = fw.Write(data)
		require.NoError(t, err)
	}
	require.NoError(t, mw.Close())
	req, err := http.NewRequest(http.MethodPut, "/salespersons/"+id+"/view_photo", &body)
	require.NoError(t, err)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	addAuthorization(t, req, server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	rec := httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	return rec
}

// The case the feature exists for: the picture is stored as sent and
// view_photo_sha becomes its hash, while the machine's face photo (photo_sha,
// salesperson_photos) is never touched.
func TestSetSalespersonViewPhoto_StoresAndLeavesFacePhotoAlone(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 400, 400)
	sha := photoSha(data)
	gomock.InOrder(
		store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5, BranchID: photoBranch, PhotoSha: "face"}, nil),
		store.EXPECT().UpsertSalespersonViewPhoto(gomock.Any(), db.UpsertSalespersonViewPhotoParams{SalespersonID: 5, ContentType: "image/jpeg", Data: data}).Return(nil),
		store.EXPECT().SetSalespersonViewPhotoSha(gomock.Any(), db.SetSalespersonViewPhotoShaParams{ID: 5, ViewPhotoSha: sha}).
			Return(db.Salesperson{ID: 5, BranchID: photoBranch, PhotoSha: "face", ViewPhotoSha: sha}, nil),
	)
	store.EXPECT().UpsertSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
	store.EXPECT().SetSalespersonPhotoSha(gomock.Any(), gomock.Any()).Times(0)

	rec := viewPhotoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var got db.Salesperson
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &got))
	require.Equal(t, sha, got.ViewPhotoSha)
	require.Equal(t, "face", got.PhotoSha)
}

func TestSetSalespersonViewPhoto_AcceptsPNG(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testPNG(t, 300, 300)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5}, nil)
	store.EXPECT().UpsertSalespersonViewPhoto(gomock.Any(), db.UpsertSalespersonViewPhotoParams{SalespersonID: 5, ContentType: "image/png", Data: data}).Return(nil)
	store.EXPECT().SetSalespersonViewPhotoSha(gomock.Any(), gomock.Any()).Return(db.Salesperson{ID: 5}, nil)
	rec := viewPhotoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestSetSalespersonViewPhoto_RejectsBadUploads(t *testing.T) {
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
		"text":          {"photo", []byte("not a picture"), errSalespersonPhotoFormat},
		"too small":     {"photo", testJPEG(t, minSalespersonPhotoSide-1, 400), errSalespersonPhotoTooSmall},
		"over the size": {"photo", big, errSalespersonPhotoTooLarge},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			store.EXPECT().UpsertSalespersonViewPhoto(gomock.Any(), gomock.Any()).Times(0)
			store.EXPECT().SetSalespersonViewPhotoSha(gomock.Any(), gomock.Any()).Times(0)
			rec := viewPhotoUpload(t, newTestServer(t, store), "5", tc.field, tc.data)
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.Contains(t, rec.Body.String(), tc.want.Error())
		})
	}
}

func TestSetSalespersonViewPhoto_UnknownSalespersonAndLogin(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(9)).Return(db.Salesperson{}, sql.ErrNoRows)
	store.EXPECT().UpsertSalespersonViewPhoto(gomock.Any(), gomock.Any()).Times(0)
	server := newTestServer(t, store)
	rec := viewPhotoUpload(t, server, "9", "photo", testJPEG(t, 200, 200))
	require.Equal(t, http.StatusNotFound, rec.Code)

	req, err := http.NewRequest(http.MethodPut, "/salespersons/5/view_photo", bytes.NewReader(nil))
	require.NoError(t, err)
	rec = httptest.NewRecorder()
	server.router.ServeHTTP(rec, req)
	require.Equal(t, http.StatusUnauthorized, rec.Code)
}

func TestDeleteSalespersonViewPhoto_ClearsOnlyViewSha(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	gomock.InOrder(
		store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5, ViewPhotoSha: "abc", PhotoSha: "face"}, nil),
		store.EXPECT().DeleteSalespersonViewPhoto(gomock.Any(), int64(5)).Return(nil),
		store.EXPECT().SetSalespersonViewPhotoSha(gomock.Any(), db.SetSalespersonViewPhotoShaParams{ID: 5, ViewPhotoSha: ""}).Return(db.Salesperson{ID: 5, PhotoSha: "face"}, nil),
	)
	store.EXPECT().DeleteSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
	rec := adminRequest(t, newTestServer(t, store), http.MethodDelete, "/salespersons/5/view_photo", nil)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
}

func TestGetSalespersonViewPhoto_AdminGetsBytes(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 200, 200)
	store.EXPECT().GetSalespersonViewPhoto(gomock.Any(), int64(5)).Return(db.SalespersonViewPhoto{SalespersonID: 5, ContentType: "image/jpeg", Data: data}, nil)
	rec := adminRequest(t, newTestServer(t, store), http.MethodGet, "/salespersons/5/view_photo", nil)
	require.Equal(t, http.StatusOK, rec.Code)
	require.Equal(t, data, rec.Body.Bytes())

	store.EXPECT().GetSalespersonViewPhoto(gomock.Any(), int64(6)).Return(db.SalespersonViewPhoto{}, sql.ErrNoRows)
	rec = adminRequest(t, newTestServer(t, store), http.MethodGet, "/salespersons/6/view_photo", nil)
	require.Equal(t, http.StatusNotFound, rec.Code)
}

// The till gets its own branch's picture with the sha as ETag, and a 304
// when it already has it. A punch face photo doesn't matter here: unlike the
// machine photo, the viewing picture is always served.
func TestBranchSalespersonViewPhoto_OwnBranch(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	stubBranchAuth(store)
	data := testJPEG(t, 300, 300)
	sha := photoSha(data)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).
		Return(db.Salesperson{ID: 5, BranchID: photoBranch, ViewPhotoSha: sha, PhotoSha: "x", PhotoSource: photoSourcePunch}, nil).Times(2)
	store.EXPECT().GetSalespersonViewPhoto(gomock.Any(), int64(5)).Return(db.SalespersonViewPhoto{SalespersonID: 5, ContentType: "image/jpeg", Data: data}, nil).Times(1)
	store.EXPECT().GetSalespersonPhoto(gomock.Any(), gomock.Any()).Times(0)
	server := newTestServer(t, store)

	rec := branchGet(t, server, "/branch/salesperson_view_photos/5", "")
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	require.Equal(t, data, rec.Body.Bytes())
	require.Equal(t, `"`+sha+`"`, rec.Header().Get("ETag"))

	rec = branchGet(t, server, "/branch/salesperson_view_photos/5", `"`+sha+`"`)
	require.Equal(t, http.StatusNotModified, rec.Code)
	require.Empty(t, rec.Body.Bytes())
}

func TestBranchSalespersonViewPhoto_NotFoundCases(t *testing.T) {
	cases := map[string]struct {
		sp  db.Salesperson
		err error
	}{
		"other branch": {db.Salesperson{ID: 5, BranchID: sql.NullInt64{Int64: testBranchID + 1, Valid: true}, ViewPhotoSha: "abc"}, nil},
		"no branch":    {db.Salesperson{ID: 5, ViewPhotoSha: "abc"}, nil},
		"only a face":  {db.Salesperson{ID: 5, BranchID: photoBranch, PhotoSha: "abc", PhotoSource: photoSourceUpload}, nil},
		"no person":    {db.Salesperson{}, sql.ErrNoRows},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			ctrl := gomock.NewController(t)
			store := mockdb.NewMockStore(ctrl)
			stubBranchAuth(store)
			store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(tc.sp, tc.err)
			store.EXPECT().GetSalespersonViewPhoto(gomock.Any(), gomock.Any()).Times(0)
			rec := branchGet(t, newTestServer(t, store), "/branch/salesperson_view_photos/5", "")
			require.Equal(t, http.StatusNotFound, rec.Code)
		})
	}
}

// The till's sync feed carries view_photo_sha, which is how it learns to
// fetch a new picture.
func TestSalespersonJSON_CarriesViewPhotoSha(t *testing.T) {
	raw, err := json.Marshal(db.Salesperson{ID: 5, ViewPhotoSha: "8899aabbccddeeff"})
	require.NoError(t, err)
	require.Contains(t, string(raw), `"view_photo_sha":"8899aabbccddeeff"`)
}

// Writes the real upload answer to a fixture the UI's StaffViewPhotoCell
// test reads.
func TestSalespersonViewPhoto_WritesUIFixture(t *testing.T) {
	ctrl := gomock.NewController(t)
	store := mockdb.NewMockStore(ctrl)
	data := testJPEG(t, 300, 300)
	sha := photoSha(data)
	store.EXPECT().GetSalesperson(gomock.Any(), int64(5)).Return(db.Salesperson{ID: 5}, nil)
	store.EXPECT().UpsertSalespersonViewPhoto(gomock.Any(), gomock.Any()).Return(nil)
	store.EXPECT().SetSalespersonViewPhotoSha(gomock.Any(), gomock.Any()).
		Return(db.Salesperson{ID: 5, Name: "Rama", Color: "#1E88E5", AttendanceUserID: "210", AttendanceUserIDSet: true, IsActive: true, IsSalesperson: true, BranchID: photoBranch, ViewPhotoSha: sha}, nil)
	rec := viewPhotoUpload(t, newTestServer(t, store), "5", "photo", data)
	require.Equal(t, http.StatusOK, rec.Code, rec.Body.String())
	var out bytes.Buffer
	require.NoError(t, json.Indent(&out, rec.Body.Bytes(), "", "  "))
	path := filepath.Join("..", "ui", "src", "test", "fixtures", "salesperson_with_view_photo.json")
	require.NoError(t, os.WriteFile(path, append(out.Bytes(), '\n'), 0o644))
}
