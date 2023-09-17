package controllers

import (
	"fmt"
	"strconv"

	"forum/application"
	"forum/controllers/chat"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

func replyPosts(app *application.Application, currentClient *chat.Client, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentClient, message)
	if err != nil {
		return err
	}

	portion, err := parse.PayloadToPostPortions(message.Payload)
	if err != nil {
		return errHelper(app, currentClient, fmt.Sprintf("Invalid postID '%s'", message.Payload), err)
	}

	postNumbers, err := strconv.Atoi(portion.PostsNumbers)
	if err != nil {
		postNumbers = POSTS_ON_POSTSVIEW
	}

	posts, err := getPosts(app, currentClient, portion.AfterID, postNumbers)
	if err != nil {
		return err
	}

	err = sendReply(app, currentClient, message, posts)
	if err != nil {
		return err
	}

	return nil
}
