package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// Door camera (Access log page). The Akuvox's MJPEG stream is only reachable
// on the shop's network, so the branch's till relays it (kashi-pos
// door_camera.go): a viewer's GET marks the branch watched and, when no
// fresh frame is coming, asks the tills over their socket to start; the till
// PUTs the newest frame a few times a second and each answer says whether
// anyone still watches. Frames live only in memory, one per branch.

const (
	doorCameraWatch    = 15 * time.Second // a viewer counts as watching this long after its last GET
	doorCameraFresh    = 3 * time.Second  // a frame older than this: ask the tills (again) to send
	doorCameraServe    = 20 * time.Second // frames are served this long: a shop uplink sends ~1 a second, with gaps
	doorCameraAskEvery = 5 * time.Second  // how often the tills are asked to start
	doorCameraMaxFrame = 2 << 20
)

type doorCameraState struct {
	frame        []byte
	frameAt      time.Time
	watchedUntil time.Time
	askedAt      time.Time
	err          string
	errAt        time.Time
}

type doorCameras struct {
	mu       sync.Mutex
	now      func() time.Time
	ask      func(branchID int64) // tells the branch's tills to start
	byBranch map[int64]*doorCameraState
}

func newDoorCameras(ask func(int64)) *doorCameras {
	return &doorCameras{now: time.Now, ask: ask, byBranch: map[int64]*doorCameraState{}}
}

func (d *doorCameras) state(branchID int64) *doorCameraState {
	s := d.byBranch[branchID]
	if s == nil {
		s = &doorCameraState{}
		d.byBranch[branchID] = s
	}
	return s
}

// watch records a viewer and returns the newest frame (nil before the
// first) and the till's last error, if it came after that frame.
func (d *doorCameras) watch(branchID int64) (frame []byte, at time.Time, errText string) {
	d.mu.Lock()
	now := d.now()
	s := d.state(branchID)
	s.watchedUntil = now.Add(doorCameraWatch)
	ask := now.Sub(s.frameAt) > doorCameraFresh && now.Sub(s.askedAt) > doorCameraAskEvery
	if ask {
		s.askedAt = now
	}
	frame, at = s.frame, s.frameAt
	if s.err != "" && !s.errAt.Before(s.frameAt) {
		errText = s.err
	}
	d.mu.Unlock()
	if ask && d.ask != nil {
		d.ask(branchID)
	}
	return frame, at, errText
}

// put stores a frame and answers whether anyone still watches.
func (d *doorCameras) put(branchID int64, frame []byte) bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := d.now()
	s := d.state(branchID)
	keep := now.Before(s.watchedUntil)
	if keep {
		s.frame, s.frameAt = frame, now
	} else {
		s.frame = nil // nobody watches: don't keep a picture of the door around
	}
	return keep
}

func (d *doorCameras) fail(branchID int64, message string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	s := d.state(branchID)
	s.err, s.errAt = cutRunes(message, 300), d.now()
}

type doorCameraRequest struct {
	BranchID int64 `form:"branch_id" binding:"required,min=1"`
}

// getDoorCamera answers the newest frame as a JPEG, or 202 with a status
// while waiting for the till.
func (server *Server) getDoorCamera(ctx *gin.Context) {
	var req doorCameraRequest
	if err := ctx.ShouldBindQuery(&req); err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	frame, at, errText := server.doorCameras.watch(req.BranchID)
	ctx.Header("Cache-Control", "no-store")
	if frame == nil || server.doorCameras.now().Sub(at) > doorCameraServe {
		ctx.JSON(http.StatusAccepted, gin.H{"waiting": true, "error": errText})
		return
	}
	ctx.Header("X-Frame-At", at.UTC().Format(time.RFC3339Nano))
	ctx.Data(http.StatusOK, "image/jpeg", frame)
}

// putBranchDoorCamera takes a frame (image/jpeg) or, as JSON {"error"}, why
// the till can't reach the camera.
func (server *Server) putBranchDoorCamera(ctx *gin.Context) {
	branchID := ctx.MustGet(branchIDKey).(int64)
	data, err := io.ReadAll(io.LimitReader(ctx.Request.Body, doorCameraMaxFrame+1))
	if err != nil {
		server.writeError(ctx, http.StatusBadRequest, err)
		return
	}
	if strings.HasPrefix(ctx.ContentType(), "application/json") {
		var body struct {
			Error string `json:"error"`
		}
		if err := json.Unmarshal(data, &body); err != nil || strings.TrimSpace(body.Error) == "" {
			server.writeError(ctx, http.StatusBadRequest, errors.New("send a JPEG frame or {\"error\"}"))
			return
		}
		server.doorCameras.fail(branchID, body.Error)
		ctx.JSON(http.StatusOK, gin.H{"keep": false})
		return
	}
	if len(data) > doorCameraMaxFrame {
		server.writeError(ctx, http.StatusRequestEntityTooLarge, errors.New("the frame is too large"))
		return
	}
	if len(data) < 4 || data[0] != 0xFF || data[1] != 0xD8 {
		server.writeError(ctx, http.StatusBadRequest, errors.New("the frame must be a JPEG"))
		return
	}
	ctx.JSON(http.StatusOK, gin.H{"keep": server.doorCameras.put(branchID, data)})
}
