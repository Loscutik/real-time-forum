package controllers

import (
	"errors"
	"fmt"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

func createPostsPreview(posts []*model.Post) {
	for _, post := range posts {
		if len(post.Message.Content) < POST_PREVIEW_LENGTH {
			continue
		}
		for i := POST_PREVIEW_LENGTH - 10; i < len(post.Message.Content); i++ { // find first space after 440 char
			if string(post.Message.Content[i]) == " " {
				post.Message.Content = post.Message.Content[0:i] + "..."
				break
			}
		}
	}
}

func replyFullPostAndComments(app *application.Application, conn *websocket.Conn, sess *session.Session, message wsmodel.Message) error {
	err := checkLoggedStatus(app, conn, message, sess)
	if err != nil {
		return err
	}

	postId, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return errHelper(app, conn, fmt.Sprintf("Invalid postID '%s'", message.Payload), err)
	}

	post, err := getPostFromDB(app, conn, postId, sess, message) // TODO should it close the connection if a post with the given ID wasn't found?
	if err != nil {
		return err
	}

	err = sendReply(app, conn, message, post)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("Post is sent. id: '%d'", post.ID)
	return nil
}

func getPostFromDB(app *application.Application, conn *websocket.Conn, postId int, sess *session.Session, message wsmodel.Message) (*model.Post, error) {
	post, err := app.ForumData.GetPostByID(postId, sess.User.ID)
	if errors.Is(err, model.ErrNoRecord) {
		return nil, badRequestHelper(app, conn, message, fmt.Sprintf("cannot find a post with id '%d'", postId))
	}
	if err != nil {
		return nil, errHelper(app, conn, "get post from DB failed", err)
	}
	if post == nil {
		return nil, badRequestHelper(app, conn, message, fmt.Sprintf("cannot find a post with id '%d'", postId))
	}

	return post, nil
}
