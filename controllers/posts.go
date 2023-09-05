package controllers

import (
	"encoding/json"
	"fmt"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

func replyPosts(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	portion, err := parse.PayloadToPostPortions(payload)
	if err != nil {
		return errHelper(app, conn, fmt.Sprintf("Invalid postID '%s'", payload), err)
	}

	posts, err := getPosts(app, conn, sess)
	if err != nil {
		return err
	}

	err = sendReply(app, conn, allPosts, posts)
	if err != nil {
		return err
	}

	return nil
}

func getPosts(app *application.Application, conn *websocket.Conn, sess *session.Session) ([]*model.Post, error) {
	posts, err := app.ForumData.GetPosts(&model.Filter{}, sess.User.ID)
	if err != nil {
		return nil, errHelper(app, conn, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}
