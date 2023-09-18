package controllers

import (
	"bytes"
	"time"

	"forum/application"
	"forum/controllers/chat"

	"github.com/gorilla/websocket"
)

const (
	// Time allowed to write a message to the peer.
	writeWait = 10 * time.Second

	// Time allowed to read the next pong message from the peer.
	pongWait = 60 * time.Second

	// Send pings to peer with this period. Must be less than pongWait.
	pingPeriod = (pongWait * 9) / 10

	// Maximum message size allowed from peer.
	maxMessageSize = 512
)

var (
	newline = []byte{'\n'}
	space   = []byte{' '}
)

// readPump pumps messages from the websocket connection to the hub.
//
// The application runs readPump in a per-connection goroutine. The application
// ensures that there is at most one reader on a connection by executing all
// reads from this goroutine.
func ReadPump(app *application.Application, c *chat.Client) {
	defer func() {
		c.UnRegisterFromHub(app.Hub)
		c.Conn.Close()
	}()
	c.Conn.SetReadLimit(maxMessageSize)
	c.Conn.SetReadDeadline(time.Now().Add(pongWait))
	// c.conn.SetPongHandler(func(string) error { c.conn.SetReadDeadline(time.Now().Add(pongWait)); return nil })
	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				app.ErrLog.Printf("websocket to %s was unexpected closed: %v", c.Conn.LocalAddr(), err)
			}
			break
		}
		message = bytes.TrimSpace(bytes.Replace(message, newline, space, -1))
		//	c.SendMessageToHub(message)
	}
}

// writePump pumps messages from the hub to the websocket connection.
//
// A goroutine running writePump is started for each connection. The
// application ensures that there is at most one writer to a connection by
// executing all writes from this goroutine.
func WritePump(app *application.Application, c *chat.Client) {
	ticker := time.NewTicker(pingPeriod)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()
	for {
		select {
		case message, ok := <-c.ReceivedMessages:
			if !ok {
				// The hub closed the channel.
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				app.InfoLog.Printf("websocket '%s' is closed", c.Conn.LocalAddr())
				return
			}

			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				app.ErrLog.Printf("cannot create the NextWriter on the connenction %s : %v", c.Conn.LocalAddr(), err)
				return
			}
			//		fmt.Printf("writing message: '%s'\n\n", message)
			w.Write(message)
			app.InfoLog.Printf("Websocket: send message: %s", message)

			// Add queued chat messages to the current websocket message.
			n := len(c.ReceivedMessages)
			for i := 0; i < n; i++ {
				m := <-c.ReceivedMessages
				w.Write(m)
				app.InfoLog.Printf("Websocket: send message: %s", m)
			}

			if err := w.Close(); err != nil {
				app.ErrLog.Printf("cannot close the writer on the connenction %s : %v", c.Conn.LocalAddr(), err)
				return
			}
		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(writeWait))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				app.ErrLog.Printf("ping the connenction %s failed: %v", c.Conn.LocalAddr(), err)
				return
			}
		}
	}
}
