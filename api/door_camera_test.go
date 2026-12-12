package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	db "github.com/mhdna/kashi/db/sqlc"
	"github.com/stretchr/testify/require"
)

var testFrame = []byte{0xFF, 0xD8, 0xFF, 0xE0, 'd', 'o', 'o', 'r', 0xFF, 0xD9}

func TestDoorCamerasWatchAskPutStop(t *testing.T) {
	now := time.Date(2026, 12, 12, 20, 0, 0, 0, time.UTC)
	asked := map[int64]int{}
	d := newDoorCameras(func(id int64) { asked[id]++ })
	d.now = func() time.Time { return now }

	// Nobody watches: a frame is refused and not kept.
	require.False(t, d.put(1, testFrame))
	frame, _, _ := d.watch(1)
	require.Nil(t, frame)
	require.Equal(t, 1, asked[1], "the first viewer asks the till")

	// Asked at most every few seconds while waiting.
	now = now.Add(time.Second)
	d.watch(1)
	require.Equal(t, 1, asked[1])
	now = now.Add(doorCameraAskEvery)
	d.watch(1)
	require.Equal(t, 2, asked[1])

	// Frames flow while watched; a fresh frame means no more asking.
	require.True(t, d.put(1, testFrame))
	frame, at, errText := d.watch(1)
	require.Equal(t, testFrame, frame)
	require.Equal(t, now, at)
	require.Empty(t, errText)
	now = now.Add(doorCameraAskEvery + time.Second)
	require.True(t, d.put(1, testFrame))
	d.watch(1)
	require.Equal(t, 2, asked[1])

	// Another branch is separate.
	require.False(t, d.put(2, testFrame))

	// The viewer leaves: after the watch window the till is told to stop and
	// the picture is dropped.
	now = now.Add(doorCameraWatch + time.Second)
	require.False(t, d.put(1, testFrame))
	d.mu.Lock()
	require.Nil(t, d.byBranch[1].frame)
	d.mu.Unlock()

	// An error from the till shows until a newer frame.
	d.watch(1)
	d.fail(1, "the attendance machine's camera is unreachable")
	_, _, errText = d.watch(1)
	require.Contains(t, errText, "unreachable")
	now = now.Add(time.Second)
	require.True(t, d.put(1, testFrame))
	_, _, errText = d.watch(1)
	require.Empty(t, errText)
}

func (r *accessLogRig) putFrame(branch db.CreateBranchTxResult, contentType string, body []byte) *http.Response {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodPut, "/branch/door_camera", bytes.NewReader(body))
	require.NoError(r.t, err)
	req.Header.Set(branchCodeHeaderKey, branch.Register.Code)
	req.Header.Set(branchKeyHeaderKey, accessLogTestKey)
	req.Header.Set("Content-Type", contentType)
	return r.do(req).Result()
}

func (r *accessLogRig) viewCamera(branchID int64) *http.Response {
	r.t.Helper()
	req, err := http.NewRequest(http.MethodGet, fmt.Sprintf("/door_camera?branch_id=%d", branchID), nil)
	require.NoError(r.t, err)
	addAuthorization(r.t, req, r.server.tokenMaker, authorizationTypeBearer, "operator", time.Minute)
	return r.do(req).Result()
}

// Over HTTP: the viewer waits (202), the till sends frames, the viewer gets
// the JPEG; a frame from another branch's till never shows here.
func TestDoorCameraOverHTTP(t *testing.T) {
	rig := newAccessLogRig(t)
	resp := rig.viewCamera(rig.a.Branch.ID)
	require.Equal(t, http.StatusAccepted, resp.StatusCode)

	resp = rig.putFrame(rig.a, "image/jpeg", testFrame)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var keep struct{ Keep bool }
	require.NoError(t, decodeBody(resp, &keep))
	require.True(t, keep.Keep)

	resp = rig.viewCamera(rig.a.Branch.ID)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "image/jpeg", resp.Header.Get("Content-Type"))
	require.Equal(t, "no-store", resp.Header.Get("Cache-Control"))
	got := new(bytes.Buffer)
	_, _ = got.ReadFrom(resp.Body)
	require.Equal(t, testFrame, got.Bytes())

	// Branch b has no viewer: its frame is refused and a's view is unchanged.
	resp = rig.putFrame(rig.b, "image/jpeg", []byte{0xFF, 0xD8, 'b', 0xFF, 0xD9})
	require.NoError(t, decodeBody(resp, &keep))
	require.False(t, keep.Keep)
	require.Equal(t, http.StatusAccepted, rig.viewCamera(rig.b.Branch.ID).StatusCode)

	// A shop uplink sends about a frame a second with gaps: a frame 10 s old
	// is still shown, one past doorCameraServe is not.
	rig.server.doorCameras.now = func() time.Time { return time.Now().Add(10 * time.Second) }
	require.Equal(t, http.StatusOK, rig.viewCamera(rig.a.Branch.ID).StatusCode)
	rig.server.doorCameras.now = func() time.Time { return time.Now().Add(doorCameraServe + time.Second) }
	require.Equal(t, http.StatusAccepted, rig.viewCamera(rig.a.Branch.ID).StatusCode)
	rig.server.doorCameras.now = time.Now

	// Not a JPEG, and the till's error.
	require.Equal(t, http.StatusBadRequest, rig.putFrame(rig.a, "image/jpeg", []byte("nope")).StatusCode)
	require.Equal(t, http.StatusOK, rig.putFrame(rig.a, "application/json", []byte(`{"error":"camera unreachable"}`)).StatusCode)
	require.Equal(t, http.StatusBadRequest, rig.putFrame(rig.a, "application/json", []byte(`{}`)).StatusCode)
}

func decodeBody(resp *http.Response, v any) error {
	defer resp.Body.Close()
	buf := new(bytes.Buffer)
	_, _ = buf.ReadFrom(resp.Body)
	return jsonUnmarshalStrict(strings.TrimSpace(buf.String()), v)
}

func jsonUnmarshalStrict(s string, v any) error { return json.Unmarshal([]byte(s), v) }
