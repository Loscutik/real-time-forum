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
)

// Process the register form
func replyRegister(app *application.Application, w http.ResponseWriter, currentUserConnection *usersConnection, message wsmodel.Message) error {
	sessionStatus, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection, "invalid session status", err)
	}
	if sessionStatus == session.Loggedin {
		return errHelper(app, currentUserConnection, "register is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentUserConnection, message, errmessage)
	}

	user, err := saveUserToDB(app, currentUserConnection, userCredentials, message)
	if err != nil {
		return err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return errHelper(app, currentUserConnection, "session creation failed", err)
	}

	err = sendReply(app, currentUserConnection, message, newSess)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("User '%s'--'%s' signed up and logged in", user.Name, user.Email)

	currentUserConnection.session = newSess
	currentUserConnection.chatClient = chat.NewClient(newSess.User, currentUserConnection.conn, app.Hub)
	return nil
}

func saveUserToDB(app *application.Application, currentUserConnection *usersConnection, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage := fmt.Sprintf("failed to create a user: %v", err)
		return nil, badRequestHelper(app, currentUserConnection, message, errmessage)
	}

	id, err := app.ForumData.AddUser(user)
	if err != nil {
		switch err {
		case model.ErrUniqueUserName:
			errmessage := fmt.Sprintf("Username '%s' is already taken", user.Name)
			return nil, badRequestHelper(app, currentUserConnection, message, errmessage)
		case model.ErrUniqueUserEmail:
			errmessage := fmt.Sprintf("Account with email' %s' already exists", user.Email)
			return nil, badRequestHelper(app, currentUserConnection, message, errmessage)
		default:
			return nil, errHelper(app, currentUserConnection, fmt.Sprintf("add a new user '%s' to DB failed", userCredentials.Username), err)
		}
	}

	user.ID = id
	app.InfoLog.Printf("add the user '%s' to DB, email: '%s'", user.Name, user.Email)
	return user, nil
}
