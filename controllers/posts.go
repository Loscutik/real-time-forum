package controllers

import (
	"fmt"
	"strconv"

	"forum/application"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

func replyPosts(app *application.Application, currConnection *usersConnection, message wsmodel.WSMessage) error {
	err := checkLoggedStatus(app, currConnection, message)
	if err != nil {
		return err
	}

	portion, err := parse.PayloadToMessagePortions(message.Payload)
	if err != nil {
		return errHelper(app, currConnection, fmt.Sprintf("Invalid payload for the portion of messages '%s'", message.Payload), err)
	}

	postNumbers, err := strconv.Atoi(portion.PostsNumbers)
	if err != nil {
		postNumbers = POSTS_ON_POSTSVIEW
	}

	posts, err := getPosts(app, currConnection, portion.AfterID, postNumbers)
	if err != nil {
		return err
	}

	return sendReply(app, currConnection, message, posts)
}
