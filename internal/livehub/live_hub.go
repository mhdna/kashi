package livehub

import (
	"bytes"
	"errors"
	"sort"
	"sync"
	"sync/atomic"
	"time"
)

// liveHub is the in-memory relay behind the live view of a till: one session
// per watched register, holding the till's stream socket and the admin tabs
// watching it. Nothing is stored, and a till only gets a session while at
// least one admin watches it (live_view.go), so with the feature off or
// nobody watching the hub is an empty map.
//
// Till frames are forwarded as bytes and never parsed. The only thing looked
// at is whether a frame starts with fullFramePrefix, which marks a batch that
// holds a full snapshot: a watcher that missed frames (it just joined, or its
// queue overflowed) ignores everything until the next one.
type LiveHub struct {
	mu          sync.Mutex
	Sessions    map[LiveKey]*liveSession
	MaxSessions int
	// grace is how long watchers wait for a till stream that dropped.
	Grace time.Duration
	// snapshotEvery spaces out snapshot requests to a till.
	SnapshotEvery time.Duration
	now           func() time.Time
}

const (
	LiveMaxSessions   = 3
	LiveWatcherQueue  = 256
	liveTillGrace     = 30 * time.Second
	liveSnapshotEvery = 2 * time.Second
	// liveMaxControl bounds one control message from a watcher.
	LiveMaxControl = 4 << 10
	// liveMaxFrame is a till frame: a full snapshot can be a few hundred KB.
	LiveMaxFrame = 8 << 20
)

// fullFramePrefix is how the till starts a batch holding a full snapshot.
var fullFramePrefix = []byte(`{"full":true`)

var (
	ErrLiveFull = errors.New("too many tills are being watched, close another live view first")
)

// liveKey names one session: a register's mirror (what the cashier sees) or
// its separate screen (a hidden copy only one admin drives). They are two
// sessions with two till streams, so frames never cross.
type LiveKey struct {
	ID      int64
	Virtual bool
}

// errLiveBusy is a separate screen another admin already uses.
type errLiveBusy struct{ name string }

func (e errLiveBusy) Error() string { return e.name + " is using this till's separate screen" }

type liveSession struct {
	registerID, branchID int64
	virtual              bool
	till                 *WsConn
	Watchers             map[*LiveWatcher]struct{}
	graceTimer           *time.Timer
	lastSnapshot         time.Time
}

// liveWatcher is one admin tab watching a till.
type LiveWatcher struct {
	userID int64
	name   string
	conn   *WsConn
	Send   chan []byte
	quit   chan struct{}
	once   sync.Once
	// needSnap: skip frames until a full snapshot arrives. Guarded by
	// liveHub.mu.
	NeedSnap bool
	// control: may click and type on the till right now. Cleared the moment
	// the setting or the right goes away.
	Control atomic.Bool
}

func NewLiveWatcher(userID int64, name string, conn *WsConn) *LiveWatcher {
	return &LiveWatcher{
		userID: userID, name: name, conn: conn,
		Send: make(chan []byte, LiveWatcherQueue), quit: make(chan struct{}),
		NeedSnap: true,
	}
}

func (w *LiveWatcher) stop() { w.once.Do(func() { close(w.quit) }) }

// pump writes queued frames to the tab until the watcher is stopped. One
// goroutine per watcher, so a slow tab only delays itself.
func (w *LiveWatcher) Pump() {
	for {
		select {
		case <-w.quit:
			return
		case data := <-w.Send:
			if err := w.conn.WriteText(data); err != nil {
				w.stop()
				return
			}
		}
	}
}

// offer queues a frame without ever blocking; false means the queue is full.
func (w *LiveWatcher) Offer(data []byte) bool {
	select {
	case w.Send <- data:
		return true
	default:
		return false
	}
}

func (w *LiveWatcher) drain() {
	for {
		select {
		case <-w.Send:
		default:
			return
		}
	}
}

func NewLiveHub() *LiveHub {
	return &LiveHub{
		Sessions: map[LiveKey]*liveSession{}, MaxSessions: LiveMaxSessions,
		Grace: liveTillGrace, SnapshotEvery: liveSnapshotEvery, now: time.Now,
	}
}

// join adds a watcher, opening the register's session if it has none. first
// is true when the session is new (the till must be told to start). A fourth
// watched register is refused; more watchers on one already watched are not.
func (h *LiveHub) Join(key LiveKey, branchID int64, w *LiveWatcher) (first bool, err error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.Sessions[key]
	if s == nil {
		if len(h.Sessions) >= h.MaxSessions {
			return false, ErrLiveFull
		}
		s = &liveSession{registerID: key.ID, branchID: branchID, virtual: key.Virtual, Watchers: map[*LiveWatcher]struct{}{}}
		h.Sessions[key] = s
		first = true
	}
	if key.Virtual && len(s.Watchers) > 0 {
		for other := range s.Watchers {
			return false, errLiveBusy{name: other.name}
		}
	}
	s.Watchers[w] = struct{}{}
	return first, nil
}

// leave removes a watcher. last is true when it was the session's last, in
// which case the session is gone and till is its stream socket, still to be
// closed by the caller (nil if it never connected).
func (h *LiveHub) Leave(key LiveKey, w *LiveWatcher) (last bool, till *WsConn) {
	w.stop()
	h.mu.Lock()
	defer h.mu.Unlock()
	s := h.Sessions[key]
	if s == nil {
		return false, nil
	}
	if _, ok := s.Watchers[w]; !ok {
		return false, nil
	}
	delete(s.Watchers, w)
	if len(s.Watchers) > 0 {
		return false, nil
	}
	if s.graceTimer != nil {
		s.graceTimer.Stop()
	}
	delete(h.Sessions, key)
	return true, s.till
}

// wanted reports whether a till stream for this register is expected now.
func (h *LiveHub) Wanted(key LiveKey) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.Sessions[key] != nil
}

// attachTill records the till's stream socket, replacing (and closing) an
// older one, and tells waiting watchers nothing: the till's first frame does.
// False when nobody watches the register.
func (h *LiveHub) AttachTill(key LiveKey, conn *WsConn) bool {
	h.mu.Lock()
	s := h.Sessions[key]
	if s == nil {
		h.mu.Unlock()
		return false
	}
	old := s.till
	s.till = conn
	if s.graceTimer != nil {
		s.graceTimer.Stop()
		s.graceTimer = nil
	}
	h.mu.Unlock()
	if old != nil && old != conn {
		old.Close()
	}
	return true
}

// detachTill handles a till stream that ended. Watchers are told to wait and
// get grace to see it come back before the session is closed on them.
func (h *LiveHub) DetachTill(key LiveKey, conn *WsConn) {
	h.mu.Lock()
	s := h.Sessions[key]
	if s == nil || s.till != conn {
		h.mu.Unlock()
		return
	}
	s.till = nil
	for w := range s.Watchers {
		w.NeedSnap = true
		w.Offer(LiveWaitingMsg)
	}
	if s.graceTimer != nil {
		s.graceTimer.Stop()
	}
	s.graceTimer = time.AfterFunc(h.Grace, func() { h.endSession(key, s, LiveEndedMsg) })
	h.mu.Unlock()
}

// endSession closes a session and its watchers with a last message. It
// ignores a session that was already replaced.
func (h *LiveHub) endSession(key LiveKey, s *liveSession, last []byte) {
	h.mu.Lock()
	if h.Sessions[key] != s {
		h.mu.Unlock()
		return
	}
	delete(h.Sessions, key)
	if s.graceTimer != nil {
		s.graceTimer.Stop()
	}
	watchers := make([]*LiveWatcher, 0, len(s.Watchers))
	for w := range s.Watchers {
		watchers = append(watchers, w)
	}
	till := s.till
	h.mu.Unlock()
	for _, w := range watchers {
		_ = w.conn.WriteText(last)
		w.stop()
		w.conn.Close()
	}
	if till != nil {
		till.Close()
	}
}

// relay forwards one frame from the till to every watcher, never blocking.
// A watcher whose queue is full loses its queue and waits for a snapshot,
// which is then requested from the till. conn must be the session's current
// till socket.
func (h *LiveHub) Relay(key LiveKey, conn *WsConn, data []byte) {
	full := bytes.HasPrefix(data, fullFramePrefix)
	h.mu.Lock()
	s := h.Sessions[key]
	if s == nil || s.till != conn {
		h.mu.Unlock()
		return
	}
	overflow := false
	for w := range s.Watchers {
		if w.NeedSnap {
			if !full {
				continue
			}
			w.NeedSnap = false
			w.drain()
		}
		if !w.Offer(data) {
			w.drain()
			w.NeedSnap = true
			overflow = true
		}
	}
	h.mu.Unlock()
	if overflow {
		h.RequestSnapshot(key)
	}
}

// requestSnapshot asks the till for a full snapshot, at most once per
// snapshotEvery.
func (h *LiveHub) RequestSnapshot(key LiveKey) {
	h.mu.Lock()
	s := h.Sessions[key]
	if s == nil || s.till == nil || h.now().Sub(s.lastSnapshot) < h.SnapshotEvery {
		h.mu.Unlock()
		return
	}
	s.lastSnapshot = h.now()
	till := s.till
	h.mu.Unlock()
	_ = till.WriteText(liveSnapshotMsg)
}

// forward sends a watcher's control message to the till. Dropped unless the
// watcher may control right now.
func (h *LiveHub) Forward(key LiveKey, w *LiveWatcher, data []byte) bool {
	if !w.Control.Load() || len(data) > LiveMaxControl {
		return false
	}
	h.mu.Lock()
	s := h.Sessions[key]
	var till *WsConn
	if s != nil {
		if _, ok := s.Watchers[w]; ok {
			till = s.till
		}
	}
	h.mu.Unlock()
	if till == nil {
		return false
	}
	return till.WriteText(data) == nil
}

// revokeControl takes control away from every watcher and returns the
// registers it affected, so their tills can be told.
func (h *LiveHub) RevokeControl() []int64 {
	h.mu.Lock()
	var affected []int64
	var told []*LiveWatcher
	for id, s := range h.Sessions {
		if id.Virtual {
			continue // its session ends instead (endVirtual)
		}
		for w := range s.Watchers {
			if w.Control.Swap(false) {
				told = append(told, w)
				affected = append(affected, id.ID)
			}
		}
	}
	h.mu.Unlock()
	for _, w := range told {
		w.Offer(LiveControlOffMsg)
	}
	return distinctIDs(affected)
}

// closeAll ends every session, closing watchers with last. It returns the
// registers whose tills must be told to stop.
func (h *LiveHub) CloseAll(last []byte) []LiveKey {
	return h.closeWhere(last, func(LiveKey) bool { return true })
}

// endVirtual ends every separate screen (the control switch went off: it is
// read and write, so it cannot continue read-only).
func (h *LiveHub) EndVirtual(last []byte) []LiveKey {
	return h.closeWhere(last, func(k LiveKey) bool { return k.Virtual })
}

func (h *LiveHub) closeWhere(last []byte, match func(LiveKey) bool) []LiveKey {
	h.mu.Lock()
	sessions := make(map[LiveKey]*liveSession, len(h.Sessions))
	for id, s := range h.Sessions {
		if match(id) {
			sessions[id] = s
		}
	}
	h.mu.Unlock()
	keys := make([]LiveKey, 0, len(sessions))
	for id, s := range sessions {
		keys = append(keys, id)
		h.endSession(id, s, last)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].ID != keys[j].ID {
			return keys[i].ID < keys[j].ID
		}
		return !keys[i].Virtual
	})
	return keys
}

// liveSessionInfo is one watched till as admin tabs see it.
type LiveSessionInfo struct {
	RegisterID int64    `json:"register_id"`
	BranchID   int64    `json:"branch_id"`
	Watchers   []string `json:"watchers"`
	// Virtual marks a separate screen, not the cashier's mirror.
	Virtual bool `json:"virtual,omitempty"`
}

func (h *LiveHub) Info() []LiveSessionInfo {
	h.mu.Lock()
	defer h.mu.Unlock()
	out := make([]LiveSessionInfo, 0, len(h.Sessions))
	for _, s := range h.Sessions {
		names := make([]string, 0, len(s.Watchers))
		for w := range s.Watchers {
			names = append(names, w.name)
		}
		sort.Strings(names)
		out = append(out, LiveSessionInfo{RegisterID: s.registerID, BranchID: s.branchID, Watchers: names, Virtual: s.virtual})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].RegisterID != out[j].RegisterID {
			return out[i].RegisterID < out[j].RegisterID
		}
		return !out[i].Virtual
	})
	return out
}

func distinctIDs(ids []int64) []int64 {
	seen := map[int64]bool{}
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// Frames kashi itself sends over the live sockets.
var (
	LiveWaitingMsg      = []byte(`{"t":"waiting"}`)
	LiveEndedMsg        = []byte(`{"t":"ended"}`)
	liveSnapshotMsg     = []byte(`{"t":"snapshot"}`)
	LiveControlOffMsg   = []byte(`{"t":"control","on":false}`)
	LiveControlEndedMsg = []byte(`{"t":"error","msg":"Remote control was turned off"}`)
	LiveOffMsg          = []byte(`{"t":"error","msg":"Live view was turned off"}`)
)
