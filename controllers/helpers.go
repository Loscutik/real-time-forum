package controllers

import (
	"errors"
	"fmt"

	"forum/application"
	"forum/errorhandle"
	"forum/session"
	"forum/wsmodel"

	"github.com/gorilla/websocket"
)

func errHelper(app *application.Application, conn *websocket.Conn, errMessage string, err error) error {
	errorhandle.WebSocketError(app, conn, errMessage, err)
	return fmt.Errorf("%s: %v", errMessage, err)
}

func errCreateMessage(app *application.Application, conn *websocket.Conn, err error) error {
	return errHelper(app, conn, "creating message to websocket failed", err)
}

func errWriteJSON(app *application.Application, conn *websocket.Conn, err error) error {
	return errHelper(app, conn, "WriteJSON to websocket failed", err)
}

func badRequestHelper(app *application.Application, conn *websocket.Conn, messageType string, errMessage string) error {
	errorhandle.WebSocketBadRequest(app, conn, messageType, errMessage)
	return errors.Join(wsmodel.ErrWarning, errors.New(errMessage))
}

/*
checks the session status, changes it if necessary. Returns nil only if the session has Loggedin status,
otherwise sends an error message to the websocket connection ('conn') and returns an error
*/
func checkLoggedStatus(app *application.Application, conn *websocket.Conn, sess *session.Session) error {
	_, err := sess.Tidy(app)
	if err != nil {
		return errHelper(app, conn, "invalid session status", err)
	}
	if !sess.IsLoggedin() {
		return errHelper(app, conn, "access  is forbidden", errors.New("user has not logged in"))
	}
	return nil
}

func sendReply(app *application.Application, conn *websocket.Conn, messageType string, data any) error {
	message, err := wsmodel.CreateMessage(messageType, "success", data)
	if err != nil {
		return errCreateMessage(app, conn, err)
	}

	if err = conn.WriteJSON(message); err != nil {
		return errWriteJSON(app, conn, err)
	}

	return nil
}
