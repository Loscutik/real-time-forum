package controllers

import (
	"errors"
	"fmt"
	"net/http"

	"forum/application"
	"forum/controllers/chat"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

// Process the register form
func replyRegister(app *application.Application, w http.ResponseWriter,  currentUserConnection *usersConnection, message wsmodel.Message) error {
	sessionStatus, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, "invalid session status", err)
	}
	if sessionStatus == session.Loggedin {
		return errHelper(app, currentUserConnection.conn, "register is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentUserConnection.conn, message, errmessage)
	}

	user, err := saveUserToDB(app, currentUserConnection.conn, userCredentials, message)
	if err != nil {
		return err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, "session creation failed", err)
	}

	err = sendReply(app, currentUserConnection.conn, message, newSess)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("User '%s'--'%s' signed up and logged in", user.Name, user.Email)

	currentUserConnection.session = newSess
	currentUserConnection.chatClient = chat.NewClient(newSess.User, currentUserConnection.conn, app.Hub)
	return nil
}

func saveUserToDB(app *application.Application, conn *websocket.Conn, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage := fmt.Sprintf("failed to create a user: %v", err)
		return nil, badRequestHelper(app, conn, message, errmessage)
	}

	id, err := app.ForumData.AddUser(user)
	if err != nil {
		switch err {
		case model.ErrUniqueUserName:
			errmessage := fmt.Sprintf("Username '%s' is already taken", user.Name)
			return nil, badRequestHelper(app, conn, message, errmessage)
		case model.ErrUniqueUserEmail:
			errmessage := fmt.Sprintf("Account with email' %s' already exists", user.Email)
			return nil, badRequestHelper(app, conn, message, errmessage)
		default:
			return nil, errHelper(app, conn, fmt.Sprintf("add a new user '%s' to DB failed", userCredentials.Username), err)
		}
	}

	user.ID = id
	app.InfoLog.Printf("add the user '%s' to DB, email: '%s'", user.Name, user.Email)
	return user, nil
}
