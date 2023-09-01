package controllers

import (
	"errors"
	"fmt"

	"forum/application"
	"forum/errorhandle"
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
