package controllers

import (
	"forum/application"
	"forum/model"
	"forum/wsmodel"
)

func sendOnlineUsers(app *application.Application, currConnection *usersConnection) error {
	users, err := getOnlineUsersForCurrentUser(app, currConnection)
	if err != nil {
		return err
	}

	return sendSuccessMessage(app, currConnection, wsmodel.OnlineUsers, users)
}

func getOnlineUsersForCurrentUser(app *application.Application, currConnection *usersConnection) ([]*model.User, error) {
	onlineUsers := app.Hub.GetOnlineUsers()
	users, err := app.ForumData.GetFilteredUsersOrderedByMessagesToGivenUser(onlineUsers, currConnection.session.User.ID)
	if err != nil {
		return nil, errHelper(app, currConnection, "get the users from DB failed", err)
	}

	return users, nil
}
