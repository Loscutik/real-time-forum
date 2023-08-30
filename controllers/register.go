package controllers

import (
	"encoding/json"
	"errors"
	"fmt"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

func sendRegisterReply(app *application.Application, conn *websocket.Conn, userCredentials wsmodel.UserCredentials, sess *session.Session) error {
	if sess.IsLoggedin() {
		return fmt.Errorf("a user has already logged in")
	}

	var err error

	errmessage := userCredentials.Validate()
	if errmessage != "" {
		errorhandle.WebSocketBadRequest(app, conn, RegisterReply, errmessage)
		return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New(errmessage))
	}

	user, err := userCredentials.CreateUser()
	if err != nil {
		errmessage = fmt.Sprintf("failed to create user: %v", err)
		errorhandle.WebSocketBadRequest(app, conn, RegisterReply, errmessage)
		return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New(errmessage))
	}

	id, err := app.ForumData.AddUser(user)
	if err == nil { // the user is added - redirect to success page
		user.ID = id

		app.InfoLog.Printf("Registered new user: '%v'", user.Name)
		// Create message
		payload, err := json.Marshal(wsmodel.Payload{Result: "success"}) // TODO ? should add user data?
		if err != nil {
			return fmt.Errorf("marshaling new session failed: %v", err)
		}

		message := wsmodel.Message{
			Type:    RegisterReply,
			Payload: payload,
		}
		if err = conn.WriteJSON(message); err != nil {
			return fmt.Errorf("WriteJSON failed: %v", err)
		}

		return nil

	} else { // adding the user is failed
		switch err {
		case model.ErrUniqueUserName:
			errmessage = fmt.Sprintf("Username \"%s\" is already taken", user.Name)
			errorhandle.WebSocketBadRequest(app, conn, RegisterReply, errmessage)
			return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New(errmessage))
			
		case model.ErrUniqueUserEmail:
			errmessage = fmt.Sprintf("Account with %s already exists", user.Email)
			errorhandle.WebSocketBadRequest(app, conn, RegisterReply, errmessage)
			return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New(errmessage))
		default:
			return fmt.Errorf("failed to add a new user to DB: %v", err)
		}
	}
}

// Process the register form
func replyRegister(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	userCredentials, err := parse.PayloadToUserCredential(payload)
	if err != nil {
		errorhandle.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for user credential %s", payload), err)
		return errors.New("invalid payload for user credential")
	}

	err = sendRegisterReply(app, conn, userCredentials, sess)
	if errors.Is(err, wsmodel.ErrWarningAndKeepConnection) {
		app.InfoLog.Printf("incorrect register data: %v", err)
		return errors.Join(errors.New("incorrect register data"), err)
	}
	if err != nil {
		errorhandle.WebSocketError(app, conn, "register attempt failed", err)
		return err
	}

	return nil
}
