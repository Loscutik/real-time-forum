package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

// Process the register form
func replyRegister(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) (*session.Session, error) {
	_, err := sess.Tidy(app)
	if err != nil {
		return sess,errHelper(app, conn, "invalid session status", err)
	}
	if sess.IsLoggedin() {
		return sess, errHelper(app, conn, "register is forbidden", errors.New("a user has already logged in"))
	}

	userCredentials, err := parse.PayloadToUserCredential(payload)
	if err != nil {
		return sess, errHelper(app, conn, fmt.Sprintf("Invalid payload for user credential '%s'", payload), err)
	}

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		return sess, badRequestHelper(app, conn, RegisterReply, errmessage)
	}

	user, err := saveUserToDB(app, conn, userCredentials)
	if err != nil {
		return sess, err
	}

	newSess, err := session.New(app, w, user)
	if err != nil {
		return sess, errHelper(app, conn, "session creation failed", err)
	}

	err = sendReply(app, conn, RegisterReply, newSess)
	if err != nil {
		return sess, err
	}

	app.InfoLog.Printf("User '%s'--'%s' signed up and logged in", user.Name, user.Email)
	return newSess, nil
}

func saveUserToDB(app *application.Application, conn *websocket.Conn, userCredentials wsmodel.UserCredentials) (*model.User, error) {
	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage := fmt.Sprintf("failed to create a user: %v", err)
		return nil, badRequestHelper(app, conn, RegisterReply, errmessage)
	}

	id, err := app.ForumData.AddUser(user)
	if err != nil {
		switch err {
		case model.ErrUniqueUserName:
			errmessage := fmt.Sprintf("Username '%s' is already taken", user.Name)
			return nil, badRequestHelper(app, conn, RegisterReply, errmessage)
		case model.ErrUniqueUserEmail:
			errmessage := fmt.Sprintf("Account with email' %s' already exists", user.Email)
			return nil, badRequestHelper(app, conn, RegisterReply, errmessage)
		default:
			return nil, errHelper(app, conn, fmt.Sprintf("add a new user '%s' to DB failed", userCredentials.Username), err)
		}
	}

	user.ID = id
	app.InfoLog.Printf("add the user '%s' to DB, email: '%s'", user.Name, user.Email)
	return user, nil
}


