package controllers

import (
	"forum/application"
	"forum/model"
	"forum/wsmodel"
)

func replyOnlineUsers(app *application.Application, currentUserConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentUserConnection, message)
	if err != nil {
		return err
	}

	users, err := getUsers(app, currentUserConnection)
	if err != nil {
		return err
	}

	err = sendReply(app, currentUserConnection, message, users)
	if err != nil {
		return err
	}

	return nil
}

func getUsers(app *application.Application, currentUserConnection *usersConnection) ([]*model.User, error) {
	users, err := app.ForumData.GetOnlineUsers(app.Hub)
	if err != nil {
		return nil, errHelper(app, currentUserConnection, "getting users from DB failed", err)
	}

	return users, nil
}
