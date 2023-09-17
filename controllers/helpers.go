package controllers

import (
	"encoding/json"
	"errors"
	"fmt"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/wsmodel"
)

func errHelper(app *application.Application, currentUserConnection *usersConnection, errMessage string, err error) error {
	errorhandle.WebSocketError(app, currentUserConnection.chatClient.ReceivedMessages, errMessage, err)
	return fmt.Errorf("%s: %w", errMessage, err)
}

func errCreateMessage(app *application.Application, currentUserConnection *usersConnection, err error) error {
	return errHelper(app, currentUserConnection, "creating message to websocket failed", err)
}

func errMarshalJSON(app *application.Application, currentUserConnection *usersConnection, err error) error {
	return errHelper(app, currentUserConnection, "Marshaling to JSON failed", err)
}

func badRequestHelper(app *application.Application, currentUserConnection *usersConnection, requestMessage wsmodel.Message, errMessage string) error {
	errorhandle.WebSocketBadRequest(app, currentUserConnection.chatClient.ReceivedMessages, requestMessage, errMessage)
	return errors.Join(wsmodel.ErrWarning, errors.New(errMessage))
}

/*
checks the session status, changes it if necessary. Returns nil only if the session has Loggedin status,
otherwise sends an error message to the websocket connection ('conn') and returns an error
*/
func checkLoggedStatus(app *application.Application, currentUserConnection *usersConnection, requestMessage wsmodel.Message) error {
	_, err := currentUserConnection.session.Tidy(app)
	if err != nil {
		return errHelper(app, currentUserConnection, "invalid session status", err)
	}
	if !currentUserConnection.session.IsLoggedin() {
		return badRequestHelper(app, currentUserConnection, requestMessage, "not logged in")
	}

	return nil
}

func sendReply(app *application.Application, currentUserConnection *usersConnection, requestMessage wsmodel.Message, data any) error {
	message, err := requestMessage.CreateMessageReply("success", data)
	if err != nil {
		return errCreateMessage(app, currentUserConnection, err)
	}

	wsMessage, err := json.Marshal(message)
	if err != nil {
		return errMarshalJSON(app, currentUserConnection, err)
	}
	currentUserConnection.chatClient.ReceivedMessages <- wsMessage

	return nil
}

/*
gets a post from DB by its ID
*/
func getPost(app *application.Application, currentUserConnection *usersConnection, postId int,  message wsmodel.Message) (*model.Post, error) {
	post, err := app.ForumData.GetPostByID(postId, currentUserConnection.session.User.ID)
	if errors.Is(err, model.ErrNoRecord) {
		return nil, badRequestHelper(app, currentUserConnection, message, fmt.Sprintf("cannot find a post with id '%d'", postId))
	}
	if err != nil {
		return nil, errHelper(app, currentUserConnection, "get post from DB failed", err)
	}
	if post == nil {
		return nil, badRequestHelper(app, currentUserConnection, message, fmt.Sprintf("cannot find a post with id '%d'", postId))
	}

	return post, nil
}

/*
gets 'postNumbers' posts from DB with ids less than 'afterId'
*/
func getPosts(app *application.Application, currentUserConnection *usersConnection, afterId, postsNumber int) ([]*model.Post, error) {
	posts, err := app.ForumData.GetPosts(afterId, postsNumber, &model.Filter{}, currentUserConnection.session.User.ID)
	if err != nil {
		return nil, errHelper(app, currentUserConnection, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}
