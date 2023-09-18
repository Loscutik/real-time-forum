package controllers

import (
	"errors"
	"fmt"
	"net/http"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

// Process the register form
func replyRegister(app *application.Application, w http.ResponseWriter, currConnection *usersConnection, message wsmodel.Message) error {
	sessionStatus, err := currConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currConnection, "invalid session status", err)
	}
	if sessionStatus == session.Loggedin {
		return errHelper(app, currConnection, "register is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return errHelper(app, currConnection, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currConnection, message, errmessage)
	}

	user, err := saveUserToDB(app, currConnection, userCredentials, message)
	if err != nil {
		return err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return errHelper(app, currConnection, "session creation failed", err)
	}

	err = sendReply(app, currConnection, message, newSess)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("User '%s'--'%s' signed up and logged in", user.Name, user.Email)

	currConnection.session = newSess
	currConnection.renewClientForUser(app, newSess)
	
	users := getOnlineUsers(app)
	if err != nil {
		return err
	}
	sendSuccessMessage(app,currConnection, wsmodel.OnlineUsersReply,users)

	return nil
}

func saveUserToDB(app *application.Application, currConnection *usersConnection, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage := fmt.Sprintf("failed to create a user: %v", err)
		return nil, badRequestHelper(app, currConnection, message, errmessage)
	}

	id, err := app.ForumData.AddUser(user)
	if err != nil {
		switch err {
		case model.ErrUniqueUserName:
			errmessage := fmt.Sprintf("Username '%s' is already taken", user.Name)
			return nil, badRequestHelper(app, currConnection, message, errmessage)
		case model.ErrUniqueUserEmail:
			errmessage := fmt.Sprintf("Account with email' %s' already exists", user.Email)
			return nil, badRequestHelper(app, currConnection, message, errmessage)
		default:
			return nil, errHelper(app, currConnection, fmt.Sprintf("add a new user '%s' to DB failed", userCredentials.Username), err)
		}
	}

	user.ID = id
	app.InfoLog.Printf("add the user '%s' to DB, email: '%s'", user.Name, user.Email)
	return user, nil
}
