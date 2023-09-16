package controllers

import (
	"fmt"
	"net/http"
	"strings"

	"forum/application"
	"forum/controllers/chat"
	"forum/errorhandle"
	"forum/logger"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

/* URL /chat/#### */
// func OpenChat(app *application.Application) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
//

// 		if hub, ok = app.Hub[chatID]; !ok {
// 			hub = chat.NewHub()
// 			app.Hub[chatID] = hub
// 		}

// 		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
// 	}
// }

func replyOpenChat(app *application.Application, conn *websocket.Conn, sess *session.Session, message wsmodel.Message) ( error) {
return nil
}
func getRecepientChatClient(app *application.Application, conn *websocket.Conn, sess *session.Session, message wsmodel.Message) (*chat.Client, error) {
	err := checkLoggedStatus(app, conn, message, sess)
	if err != nil {
		return nil, err
	}

	userID, err := parse.PayloadToInt(message.Payload)
	if err != nil || userID <= 0 {
		return nil, errHelper(app, conn, fmt.Sprintf("Invalid payload for openChat(shoud be userID): %s", message.Payload), err)
	}

	var chatClient *chat.Client
	var ok bool
	if chatClient, ok = app.Hub.GetClient(userID); !ok {
		return nil, badRequestHelper(app, conn, message, fmt.Sprintf("user with id %d is offline", userID))
	}

	return chatClient, nil
}

// HandleChatWs handles websocket requests from the peer.
func replySendPrivateMessage(app *application.Application, conn *websocket.Conn, sess *session.Session, currentChat *chat.Client, message wsmodel.Message) error {
	
	if hub, ok = app.Hub[chatID]; !ok {
		errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("wrong chatID %s", chatID))
		return
	}

	conn, err := app.Upgrader.Upgrade(w, r, nil)
	if err != nil {
		errorhandle.ServerError(app, w, r, "Upgrade failed in "+logger.GetCurrentFuncName(), err)
		return
	}

	app.InfoLog.Printf("connection to '%s' is upgraded to the WebSocket protocol", r.URL.Path)

	client := &chat.Client{Hub: hub, Conn: conn, HubToClient: make(chan []byte, 256)}
	client.RegisterToHub()

	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	go WritePump(app, client)
	go ReadPump(app, client)
}


