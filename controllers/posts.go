package controllers

import (
	"fmt"
	"strconv"

	"forum/application"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

func replyPosts(app *application.Application, currentUserConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentUserConnection, message)
	if err != nil {
		return err
	}

	portion, err := parse.PayloadToPostPortions(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, fmt.Sprintf("Invalid postID '%s'", message.Payload), err)
	}

	postNumbers, err := strconv.Atoi(portion.PostsNumbers)
	if err != nil {
		postNumbers = POSTS_ON_POSTSVIEW
	}

	posts, err := getPosts(app, currentUserConnection.conn, currentUserConnection.session.User.ID, portion.AfterID, postNumbers)
	if err != nil {
		return err
	}

	err = sendReply(app, currentUserConnection.conn, message, posts)
	if err != nil {
		return err
	}

	return nil
}
