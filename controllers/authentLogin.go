package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"

	"forum/application"
	"forum/controllers/chat"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"golang.org/x/crypto/bcrypt"
)

// Process the login form

func replyLogin(app *application.Application, w http.ResponseWriter, currentUserConnection *usersConnection, message wsmodel.Message) error {
	sessionStatus, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection, "invalid session status", err)
	}
	if sessionStatus == session.Loggedin {
		return errHelper(app, currentUserConnection, "login is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	err = validateCredentials(app, currentUserConnection, userCredentials, message)
	if err != nil {
		return err
	}

	user, err := getUserFromDB(app, currentUserConnection, userCredentials, message)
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

	app.InfoLog.Printf("User '%v' logged in", userCredentials.Username)

	currentUserConnection.session = newSess
	currentUserConnection.chatClient = chat.NewClient(newSess.User, currentUserConnection.conn, app.Hub)
	return nil
}

func validateCredentials(app *application.Application, currentUserConnection *usersConnection, userCredentials wsmodel.UserCredentials, message wsmodel.Message) error {
	if userCredentials.Username == "" || userCredentials.Username == "undefined" {
		return badRequestHelper(app, currentUserConnection, message, "Username missing")
	}
	if userCredentials.Password == "" || userCredentials.Password == "undefined" {
		return badRequestHelper(app, currentUserConnection, message, "Password missing")
	}
	return nil
}

func getUserFromDB(app *application.Application, currentUserConnection *usersConnection, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
	var user *model.User

	address, err := mail.ParseAddress(userCredentials.Username)
	if err == nil {
		user, err = app.ForumData.GetUserByEmail(address.Address)
	} else { // get the user by the name
		user, err = app.ForumData.GetUserByName(userCredentials.Username)
	}

	// Did the given user exist in DB?
	if err != nil {
		if err == model.ErrNoRecord {
			return nil, badRequestHelper(app, currentUserConnection, message, fmt.Sprintf("User '%s' doesn't exist", userCredentials.Username))
		}
		return nil, errHelper(app, currentUserConnection, fmt.Sprintf("get the user '%s' from DB failed", userCredentials.Username), err)
	}

	// Does the password match?
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userCredentials.Password)); err != nil {
		return nil, badRequestHelper(app, currentUserConnection, message, "Wrong password")
	}

	return user, nil
}

func replyLogout(app *application.Application, w http.ResponseWriter, currentUserConnection *usersConnection, message wsmodel.Message) error {
	sessionStatus, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection, "invalid session status", err)
	}
	if sessionStatus == session.Notloggedin {
		return errHelper(app, currentUserConnection, "logout is forbidden", errors.New("no logged user"))
	}

	err = app.ForumData.DeleteUsersSession(currentUserConnection.session.User.Uuid)
	if err != nil {
		return errHelper(app, currentUserConnection, "session delete failed", err)
	}

	newSess := session.GetNotloggedinSession()

	err = sendReply(app, currentUserConnection, message, newSess)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("User '%s' logged out", currentUserConnection.session.User.Name)

	currentUserConnection.session = newSess
	currentUserConnection.chatClient = nil

	return nil
}
