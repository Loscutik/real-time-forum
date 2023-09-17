package controllers

import (
	"errors"
	"fmt"
	"net/http"

	"forum/application"
	chat "forum/controllers/chat"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

// Process the register form
func replyRegister(app *application.Application, w http.ResponseWriter, currentClient *chat.Client, message wsmodel.Message) error {
	sessionStatus, err := currentClient.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentClient, "invalid session status", err)
	}
	if sessionStatus == session.Loggedin {
		return errHelper(app, currentClient, "register is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return errHelper(app, currentClient, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentClient, message, errmessage)
	}

	user, err := saveUserToDB(app, currentClient, userCredentials, message)
	if err != nil {
		return err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return errHelper(app, currentClient, "session creation failed", err)
	}

	err = sendReply(app, currentClient, message, newSess)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("User '%s'--'%s' signed up and logged in", user.Name, user.Email)

	currentClient.session = newSess
	currentClient.chatClient = chat.NewClient(newSess.User, currentClient.conn, app.Hub)
	return nil
}

func saveUserToDB(app *application.Application, currentClient *chat.Client, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage := fmt.Sprintf("failed to create a user: %v", err)
		return nil, badRequestHelper(app, currentClient, message, errmessage)
	}

	id, err := app.ForumData.AddUser(user)
	if err != nil {
		switch err {
		case model.ErrUniqueUserName:
			errmessage := fmt.Sprintf("Username '%s' is already taken", user.Name)
			return nil, badRequestHelper(app, currentClient, message, errmessage)
		case model.ErrUniqueUserEmail:
			errmessage := fmt.Sprintf("Account with email' %s' already exists", user.Email)
			return nil, badRequestHelper(app, currentClient, message, errmessage)
		default:
			return nil, errHelper(app, currentClient, fmt.Sprintf("add a new user '%s' to DB failed", userCredentials.Username), err)
		}
	}

	user.ID = id
	app.InfoLog.Printf("add the user '%s' to DB, email: '%s'", user.Name, user.Email)
	return user, nil
}
