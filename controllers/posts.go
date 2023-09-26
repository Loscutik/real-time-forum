package controllers

import (
	"fmt"

	"forum/application"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

func replyPosts(app *application.Application, currConnection *usersConnection, message wsmodel.WSMessage) error {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return err
	}

	beforeID, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return errHelper(app, currConnection, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	posts, err := getPosts(app, currConnection, beforeID, POSTS_ON_POSTSVIEW)
	if err != nil {
		return err
	}

	return sendReply(app, currConnection, message, posts)
}
