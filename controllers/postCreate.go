package controllers

import (
	"errors"
	"fmt"
	"time"

	"forum/application"
	"forum/model"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

// Proccess the post creation
func replyNewPost(app *application.Application, currentUserConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentUserConnection, message)
	if err != nil {
		return err
	}

	postData, err := parse.PayloadToPost(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection.conn, fmt.Sprintf("Invalid payload for a new post: %s", message.Payload), err)
	}

	errmessage := postData.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentUserConnection.conn, message, errmessage)
	}

	err = savePostToDB(app, currentUserConnection.conn, postData, currentUserConnection.session.User.ID)
	if err != nil {
		return err
	}

	posts, err := getPosts(app, currentUserConnection.conn, currentUserConnection.session.User.ID, 0, POSTS_ON_POSTSVIEW)
	if err != nil {
		return err
	}

	err = sendReply(app, currentUserConnection.conn, message, posts)
	if err != nil {
		return err
	}

	return nil
}

func savePostToDB(app *application.Application, conn *websocket.Conn, postData wsmodel.Post, authorID int) error {
	dateCreate := time.Now()

	// check if categories ids are valid (exist in DB)
	for _, id := range postData.CategoriesID {
		_, err := app.ForumData.GetCategoryByID(id)
		if err != nil {
			if errors.Is(err, model.ErrNoRecord) {
				return errHelper(app, conn, fmt.Sprintf("no cathegory with id: '%d' in DB", id), err)
			} else {
				return errHelper(app, conn, fmt.Sprintf("getting a category with id: '%d' from DB faild", id), err)
			}
		}
	}

	id, err := app.ForumData.InsertPost(postData.Theme, postData.Text, nil, authorID, dateCreate, postData.CategoriesID)
	if err != nil {
		return errHelper(app, conn, "insert a new post to DB failed", err)
	}

	app.InfoLog.Printf("Post is added to DB. id: '%d' categories: '%v' ", id, postData.CategoriesID)
	return nil
}
