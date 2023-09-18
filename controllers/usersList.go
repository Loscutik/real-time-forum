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

	return sendOnlineUsers(app, currConnection)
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

func sendOnlineUsers(app *application.Application, currConnection *usersConnection) error {
	users := getOnlineUsers(app)
	return sendSuccessMessage(app, currConnection, wsmodel.OnlineUsersReply, users)
}
