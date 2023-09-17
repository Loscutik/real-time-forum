package controllers

import (
	"errors"
	"fmt"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/wsmodel"

	"github.com/gorilla/websocket"
)

func errHelper(app *application.Application, conn *websocket.Conn, errMessage string, err error) error {
	errorhandle.WebSocketError(app, conn, errMessage, err)
	return fmt.Errorf("%s: %w", errMessage, err)
}

func errCreateMessage(app *application.Application, conn *websocket.Conn, err error) error {
	return errHelper(app, conn, "creating message to websocket failed", err)
}

func errWriteJSON(app *application.Application, conn *websocket.Conn, err error) error {
	return errHelper(app, conn, "WriteJSON to websocket failed", err)
}

func badRequestHelper(app *application.Application, conn *websocket.Conn, requestMessage wsmodel.Message, errMessage string) error {
	errorhandle.WebSocketBadRequest(app, conn, requestMessage, errMessage)
	return errors.Join(wsmodel.ErrWarning, errors.New(errMessage))
}

/*
checks the session status, changes it if necessary. Returns nil only if the session has Loggedin status,
otherwise sends an error message to the websocket connection ('conn') and returns an error
*/
func checkLoggedStatus(app *application.Application, currentUserConnection *usersConnection, requestMessage wsmodel.Message) error {
	_, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, "invalid session status", err)
	}
	if !currentUserConnection.session.IsLoggedin() {
		return badRequestHelper(app, currentUserConnection.conn, requestMessage, "not logged in")
	}

	return nil
}

func sendReply(app *application.Application, conn *websocket.Conn, requestMessage wsmodel.Message, data any) error {
	message, err := requestMessage.CreateMessageReply("success", data)
	if err != nil {
		return errCreateMessage(app, conn, err)
	}


	if err = conn.WriteJSON(message); err != nil {
		return errWriteJSON(app, conn, err)
	}
	

	return nil
}
/*
gets a post from DB by its ID
*/
func getPost(app *application.Application, conn *websocket.Conn, postId int, userIDForReactions int, message wsmodel.Message) (*model.Post, error) {
	post, err := app.ForumData.GetPostByID(postId, userIDForReactions)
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

/*
gets 'postNumbers' posts from DB with ids less than 'afterId'
*/
func getPosts(app *application.Application, conn *websocket.Conn, userIDForReactions, afterId, postsNumber int) ([]*model.Post, error) {
	posts, err := app.ForumData.GetPosts(afterId, postsNumber, &model.Filter{}, userIDForReactions)
	if err != nil {
		return nil, errHelper(app, conn, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}
