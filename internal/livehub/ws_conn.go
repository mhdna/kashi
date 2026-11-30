package livehub

import (
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// wsPingInterval/wsPongWait/wsWriteWait implement the standard gorilla
// heartbeat pattern: ping the peer well inside how long we're willing to
// wait for a pong, so a connection that's actually dead (peer crashed, or
// an intermediary silently dropped the TCP connection) is detected and
// closed in seconds rather than only surfacing as an EOF whenever the OS
// or a proxy eventually reaps it. Without this, a push-only, otherwise-idle
// socket can sit "connected" long after the peer is gone.
const (
	wsPingInterval = 30 * time.Second
	wsPongWait     = 60 * time.Second
)

// wsWriteWait bounds every write, pings and messages alike. A peer that has
// stopped reading -- a tab asleep behind Cloudflare, a till whose network
// died -- would otherwise let a write block forever once the TCP buffers
// fill. A var only so tests can shorten it.
var WsWriteWait = 10 * time.Second

// wsConn wraps a gorilla *websocket.Conn with a write mutex.
//
// gorilla/websocket allows one concurrent reader and one concurrent writer,
// but not two concurrent writers -- a second write while another is in
// flight panics with "concurrent write to websocket connection". Both hubs
// fan the same connection out to many goroutines (every handler that calls
// broadcastAll/notify), so every write has to go through this lock. Reads
// stay on the bare Conn in the handler's read loop, which is a separate
// goroutine and allowed to run alongside a write.
type WsConn struct {
	Conn *websocket.Conn
	wmu  sync.Mutex
}

func NewWSConn(conn *websocket.Conn) *WsConn {
	return &WsConn{Conn: conn}
}

// writeJSON sends one message within wsWriteWait. A socket that can't take
// it is closed: a write that timed out leaves it unusable anyway, and
// closing ends the handler's read loop, which takes the peer out of its hub
// so later pushes don't wait on it again.
func (c *WsConn) WriteJSON(v any) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_ = c.Conn.SetWriteDeadline(time.Now().Add(WsWriteWait))
	err := c.Conn.WriteJSON(v)
	if err != nil {
		_ = c.Conn.Close()
	}
	return err
}

func (c *WsConn) Close() error {
	return c.Conn.Close()
}

// writePing sends a control-frame ping, going through the same write mutex
// as writeJSON so it can't race a concurrent WriteJSON/WriteMessage call.
func (c *WsConn) writePing() error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	return c.Conn.WriteControl(websocket.PingMessage, nil, time.Now().Add(WsWriteWait))
}

// startHeartbeat arms the read-deadline/pong-handler pair and starts a
// goroutine writing periodic pings, so a dead peer is detected within
// roughly wsPongWait instead of waiting on the OS/an intermediary to
// eventually notice. Callers must call conn.SetReadDeadline once up front
// (done here) before their read loop starts, and stop the returned
// goroutine by closing done once the read loop exits.
func (c *WsConn) StartHeartbeat(done <-chan struct{}) {
	c.Conn.SetReadDeadline(time.Now().Add(wsPongWait))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(wsPongWait))
		return nil
	})

	go func() {
		ticker := time.NewTicker(wsPingInterval)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if err := c.writePing(); err != nil {
					return
				}
			}
		}
	}()
}

// writeText sends one ready-made text frame within wsWriteWait, closing the
// socket if it can't take it (see writeJSON). The live view relays rrweb
// frames this way without parsing them.
func (c *WsConn) WriteText(data []byte) error {
	c.wmu.Lock()
	defer c.wmu.Unlock()
	_ = c.Conn.SetWriteDeadline(time.Now().Add(WsWriteWait))
	err := c.Conn.WriteMessage(websocket.TextMessage, data)
	if err != nil {
		_ = c.Conn.Close()
	}
	return err
}
