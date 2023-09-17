package controllers

import (
	"errors"
	"fmt"
	"time"

	"forum/application"
	"forum/model"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

// Proccess the post creation
func replyNewPost(app *application.Application, currentUserConnection *usersConnection, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentUserConnection, message)
	if err != nil {
		return err
	}

	postData, err := parse.PayloadToPost(message.Payload)
	if err != nil {
		return errHelper(app, currentUserConnection, fmt.Sprintf("Invalid payload for a new post: %s", message.Payload), err)
	}

	errmessage := postData.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentUserConnection, message, errmessage)
	}

	err = savePostToDB(app, currentUserConnection, postData)
	if err != nil {
		return err
	}

	posts, err := getPosts(app, currentUserConnection, 0, POSTS_ON_POSTSVIEW)
	if err != nil {
		return err
	}

	err = sendReply(app, currentUserConnection, message, posts)
	if err != nil {
		return err
	}

	return nil
}

func savePostToDB(app *application.Application, currentUserConnection *usersConnection, postData wsmodel.Post) error {
	dateCreate := time.Now()

	// check if categories ids are valid (exist in DB)
	for _, id := range postData.CategoriesID {
		_, err := app.ForumData.GetCategoryByID(id)
		if err != nil {
			if errors.Is(err, model.ErrNoRecord) {
				return errHelper(app, currentUserConnection, fmt.Sprintf("no cathegory with id: '%d' in DB", id), err)
			} else {
				return errHelper(app, currentUserConnection, fmt.Sprintf("getting a category with id: '%d' from DB faild", id), err)
			}
		}
	}

	id, err := app.ForumData.InsertPost(postData.Theme, postData.Text, nil, currentUserConnection.session.User.ID, dateCreate, postData.CategoriesID)
	if err != nil {
		return errHelper(app, currentUserConnection, "insert a new post to DB failed", err)
	}

	app.InfoLog.Printf("Post is added to DB. id: '%d' categories: '%v' ", id, postData.CategoriesID)
	return nil
}
