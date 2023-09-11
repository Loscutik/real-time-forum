package controllers

import (
	"encoding/json"
	"fmt"
	"strconv"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

func replyPosts(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	err := checkLoggedStatus(app, conn, PostsPortionReply, sess)
	if err != nil {
		return err
	}

	portion, err := parse.PayloadToPostPortions(payload)
	if err != nil {
		return errHelper(app, conn, fmt.Sprintf("Invalid postID '%s'", payload), err)
	}

	postNumbers, err := strconv.Atoi(portion.PostsNumbers)
	if err != nil {
		postNumbers = POSTS_ON_POSTSVIEW
	}

	posts, err := getPosts(app, conn, sess, portion.AfterID, postNumbers)
	if err != nil {
		return err
	}

	err = sendReply(app, conn, PostsPortionReply, posts)
	if err != nil {
		return err
	}

	return nil
}

func getPosts(app *application.Application, conn *websocket.Conn, sess *session.Session, afterId, postsNumber int) ([]*model.Post, error) {
	posts, err := app.ForumData.GetPosts(afterId, postsNumber, &model.Filter{}, sess.User.ID)
	if err != nil {
		return nil, errHelper(app, conn, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}
