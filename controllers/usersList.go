package controllers

import (
	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"

	"github.com/gorilla/websocket"
)

func replyOnlineUsers(app *application.Application, currentUserConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentUserConnection, message)
	if err != nil {
		return err
	}

	users, err := getUsers(app, conn, sess)
	if err != nil {
		return err
	}

	err = sendReply(app, currentUserConnection.conn, message, users)
	if err != nil {
		return err
	}

	return nil
}

func getUsers(app *application.Application, conn *websocket.Conn, sess *session.Session) ([]*model.User, error) {
	users, err := app.ForumData.GetOnlineUsers()
	if err != nil {
		return nil, errHelper(app, conn, "getting users from DB failed", err)
	}

	return users, nil
}
