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

func replyOpenChat(app *application.Application, currentClient *chat.Client, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentClient, message)
	if err != nil {
		return err
	}

	userID, err := parse.PayloadToInt(message.Payload)
	if err != nil || userID <= 0 {
		return errHelper(app, currentClient, fmt.Sprintf("Can't open a chat: invalid userID '%s'", message.Payload), err)
	}

	if _, ok := app.Hub.GetClient(userID); !ok {
		return badRequestHelper(app, currentClient, message, fmt.Sprintf("user with id %d is offline", userID))
	}

	chat, err := getChatHistory(app, currentClient, userID, message)
	if err != nil {
		return err
	}

	err = sendReply(app, currentClient, message, chat)
	if err != nil {
		return err
	}

	currentClient.chatWithUserID = userID

	app.InfoLog.Printf("Chat is open. id: '%d'", chat.ID)
	return nil
}

func getChatHistory(app *application.Application, currentClient *chat.Client, chatWithUserID int, message wsmodel.Message) (*model.Chat, error) {
	chat, err := app.ForumData.GetChatMessagesByUsersIds(currentClient.session.User.ID, chatWithUserID, 0, CHAT_MESSAGES_PORTION)
	if errors.Is(err, model.ErrNoRecord) {
		return createChat(app, currentClient, chatWithUserID)
	}
	if err != nil {
		return nil, errHelper(app, currentClient, "get the chat from DB failed", err)
	}
	if chat == nil {
		return createChat(app, currentClient, chatWithUserID)
	}

	return chat, nil
}

func createChat(app *application.Application, currentClient *chat.Client, chatWithUserID int) (*model.Chat, error) {
	chat, err := app.ForumData.CreatePrivatChat(currentClient.session.User.ID, chatWithUserID)
	if err != nil {
		return nil, errHelper(app, currentClient, "creating a chat failed", err)
	}
	return chat, nil
}

// HandleChatWs handles websocket requests from the peer.
func replySendPrivateMessage(app *application.Application, conn *websocket.Conn, sess *session.Session, currentChat *chat.Client, message wsmodel.Message) error {
	// Allow collection of memory referenced by the caller by doing all work in
	// new goroutines.
	return nil
}
