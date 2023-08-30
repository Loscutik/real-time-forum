package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"forum/application"
	"forum/controllers/chat"
	"forum/errorhandle"
	"forum/logger"
)

/* URL /chat/#### */
func OpenChat(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chatID string
		var hub *chat.Hub
		// var err error
		var ok bool

		if chatID, ok = strings.CutPrefix(r.URL.Path, "/chat/"); !ok {
			errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("wrong chat URL: %s", r.URL.Path))
			return
		}

		if hub, ok = app.Chats[chatID]; !ok {
			hub = chat.NewHub()
			app.Chats[chatID] = hub
		}
		go hub.Run()

		app.InfoLog.Printf("The chat '#%s' is open", chatID)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}

// HandleChatWs handles websocket requests from the peer.
func HandleChatWs(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var chatID string
		var hub *chat.Hub
		// var err error
		var ok bool

		if chatID, ok = strings.CutPrefix(r.URL.Path, "/chatws/"); !ok {
			errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("wrong chatws URL: %s", r.URL.Path))
			return
		}

		if hub, ok = app.Chats[chatID]; !ok {
			errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("wrong chatID %s", chatID))
			return
		}

		conn, err := app.Upgrader.Upgrade(w, r, nil)
		if err != nil {
			errorhandle.ServerError(app, w, r, "Upgrade failed in "+logger.GetCurrentFuncName(), err)
			return
		}

		app.InfoLog.Printf("connection to '%s' is upgraded to the WebSocket protocol", r.URL.Path)

		client := &chat.ChatClient{Hub: hub, Conn: conn, HubToClient: make(chan []byte, 256)}
		client.RegisterToHub()

		// Allow collection of memory referenced by the caller by doing all work in
		// new goroutines.
		go client.WritePump(app.ErrLog, app.InfoLog)
		go client.ReadPump(app.ErrLog)
	}
}
