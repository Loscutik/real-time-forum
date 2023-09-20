package controllers

import (
	"fmt"

	"forum/application"
	"forum/model"
	"forum/wsmodel"
)

func replyOnlineUsers(app *application.Application, currConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return err
	}

	users, err := getOnlineUsers(app,currConnection)
	if err != nil {
		return err
	}


	return sendReply(app, currConnection, message, users)
}

func getOnlineUsers(app *application.Application, currConnection *usersConnection) ([]*model.User, error) {
	userIDs := make(mapID, len(app.Hub.Clients))
	for client := range app.Hub.Clients {
		if client.User != nil {
			userIDs[client.User.ID] = true
		}
	}
	users, err := app.ForumData.GetFilteredUsersOrderedByMessageDate(&userIDs)
	if err != nil {
		return nil, errHelper(app, currConnection, "get the users from DB failed", err)
	}

	return users, nil
}

type mapID map[int]bool

func (m *mapID) CheckID(userID int) bool {
	_, ok := (*m)[userID]
	return ok
}
