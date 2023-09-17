package controllers

import (
	"forum/application"
	"forum/controllers/chat"
	"forum/model"
	"forum/wsmodel"
)

func replyOnlineUsers(app *application.Application, currentClient *chat.Client, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentClient, message)
	if err != nil {
		return err
	}

	users := getOnlineUsers(app)
	if err != nil {
		return err
	}

	err = sendReply(app, currentClient, message, users)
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
