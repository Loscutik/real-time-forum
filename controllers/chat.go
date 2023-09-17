package controllers

import (
	"errors"
	"fmt"

	"forum/application"
	chat "forum/controllers/chat"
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

func replyOpenChat(app *application.Application, currConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return err
	}

	userID, err := parse.PayloadToInt(message.Payload)
	if err != nil || userID <= 0 {
		return errHelper(app, currConnection, fmt.Sprintf("Can't open a chat: invalid userID '%s'", message.Payload), err)
	}

	OpenedChatWith, ok := app.Hub.GetUsersClient(userID)
	if !ok {
		return badRequestHelper(app, currConnection, message, fmt.Sprintf("user with id %d is offline", userID))
	}

	chat, err := getChatHistory(app, currConnection, OpenedChatWith, message)
	if err != nil {
		return err
	}

	err = sendReply(app, currConnection, message, chat)
	if err != nil {
		return err
	}

	currConnection.Client.OpenedChatWith = OpenedChatWith

	app.InfoLog.Printf("Chat is open. id: '%d'", chat.ID)
	return nil
}

func getChatHistory(app *application.Application, currConnection *usersConnection, OpenedChatWith *chat.Client, message wsmodel.Message) (*model.Chat, error) {
	chat, err := app.ForumData.GetChatMessagesByUsersIds(currConnection.Client.User.ID, OpenedChatWith.User.ID, 0, CHAT_MESSAGES_PORTION)
	if errors.Is(err, model.ErrNoRecord) {
		return createChat(app, currConnection, OpenedChatWith)
	}
	if err != nil {
		return nil, errHelper(app, currConnection, "get the chat from DB failed", err)
	}
	if chat == nil {
		return createChat(app, currConnection, OpenedChatWith)
	}

	return chat, nil
}

func createChat(app *application.Application, currConnection *usersConnection, OpenedChatWith *chat.Client) (*model.Chat, error) {
	chat, err := app.ForumData.CreatePrivatChat(currConnection.session.User.ID, OpenedChatWith.User.ID)
	if err != nil {
		return nil, errHelper(app, currConnection, "creating a chat failed", err)
	}
	return chat, nil
}

// HandleChatWs handles websocket requests from the peer.
func replySendPrivateMessage(app *application.Application, conn *websocket.Conn, sess *session.Session, currentChat *chat.Client, message wsmodel.Message) error {
	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	return nil
}
