package controllers

import (
	"forum/application"
	"forum/model"
	"forum/wsmodel"
)

func replyOnlineUsers(app *application.Application, currConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return err
	}

	users := getOnlineUsers(app)
	if err != nil {
		return err
	}

	err = sendReply(app, currConnection, message, users)
	if err != nil {
		return err
	}

	return nil
}

func getOnlineUsers(app *application.Application) []*model.User {
	users := make([]*model.User, 0, len(app.Hub.Clients))
	for client := range app.Hub.Clients {
		if client.User != nil {
			users = append(users, client.User)
		}
	}

	return users
}
