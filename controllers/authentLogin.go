package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"net/mail"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

// Process the login form

func replyLogin(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, sess *session.Session, message wsmodel.Message) (*session.Session, error) {
	_, err := sess.Tidy(app)
	if err != nil {
		return sess, errHelper(app, conn, "invalid session status", err)
	}
	if sess.IsLoggedin() {
		return sess, errHelper(app, conn, "login is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(message.Payload)
	if err != nil {
		return sess, errHelper(app, conn, fmt.Sprintf("Invalid payload for user credential '%s'", message.Payload), err)
	}

	err = validateCredentials(app, conn, userCredentials, message)
	if err != nil {
		return sess, err
	}

	user, err := getUserFromDB(app, conn, userCredentials, message)
	if err != nil {
		return sess, err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return sess, errHelper(app, conn, "session creation failed", err)
	}

	err = sendReply(app, conn, message, newSess)
	if err != nil {
		return sess, err
	}

	app.InfoLog.Printf("User '%v' logged in", userCredentials.Username)
	return newSess, nil
}

func validateCredentials(app *application.Application, conn *websocket.Conn, userCredentials wsmodel.UserCredentials, message wsmodel.Message) error {
	if userCredentials.Username == "" || userCredentials.Username == "undefined" {
		return badRequestHelper(app, conn,message, "Username missing")
	}
	if userCredentials.Password == "" || userCredentials.Password == "undefined" {
		return badRequestHelper(app, conn,message, "Password missing")
	}
	return nil
}

func getUserFromDB(app *application.Application, conn *websocket.Conn, userCredentials wsmodel.UserCredentials, message wsmodel.Message) (*model.User, error) {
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
			return nil, badRequestHelper(app, conn,message, fmt.Sprintf("User '%s' doesn't exist", userCredentials.Username))
		}
		return nil, errHelper(app, conn, fmt.Sprintf("get the user '%s' from DB failed", userCredentials.Username), err)
	}

	// Does the password match?
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userCredentials.Password)); err != nil {
		return nil, badRequestHelper(app, conn,message, "Wrong password")
	}

	return user, nil
}

func replyLogout(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, sess *session.Session, message wsmodel.Message) (*session.Session, error) {
	status, err := sess.Tidy(app)
	if err != nil {
		return sess, errHelper(app, conn, "invalid session status", err)
	}
	if status == session.Notloggedin {
		return sess, errHelper(app, conn, "logout is forbidden", errors.New("no logged user"))
	}

	err = app.ForumData.DeleteUsersSession(sess.User.Uuid)
	if err != nil {
		return sess, errHelper(app, conn, "the session delete failed", err)
	}

	newSess := session.GetNotloggedinSession()

	err = sendReply(app, conn, message, newSess)
	if err != nil {
		return sess, err
	}

	app.InfoLog.Printf("User '%s' logged out", sess.User.Name)
	return newSess, nil
}
