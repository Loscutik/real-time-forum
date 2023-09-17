package controllers

import (
	"errors"
	"fmt"
	"time"

	"forum/application"
	"forum/controllers/chat"
	"forum/model"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

// Proccess the post creation
func replyNewPost(app *application.Application, currentClient *chat.Client, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentClient, message)
	if err != nil {
		return err
	}

	postData, err := parse.PayloadToPost(message.Payload)
	if err != nil {
		return errHelper(app, currentClient, fmt.Sprintf("Invalid payload for a new post: %s", message.Payload), err)
	}

	errmessage := postData.Validate()
	if errmessage != "" {
		return badRequestHelper(app, currentClient, message, errmessage)
	}

	err = savePostToDB(app, currentClient, postData)
	if err != nil {
		return err
	}

	posts, err := getPosts(app, currentClient, 0, POSTS_ON_POSTSVIEW)
	if err != nil {
		return err
	}

	err = sendReply(app, currentClient, message, posts)
	if err != nil {
		return err
	}

	return nil
}

func savePostToDB(app *application.Application, currentClient *chat.Client, postData wsmodel.Post) error {
	dateCreate := time.Now()

	// check if categories ids are valid (exist in DB)
	for _, id := range postData.CategoriesID {
		_, err := app.ForumData.GetCategoryByID(id)
		if err != nil {
			if errors.Is(err, model.ErrNoRecord) {
				return errHelper(app, currentClient, fmt.Sprintf("no cathegory with id: '%d' in DB", id), err)
			} else {
				return errHelper(app, currentClient, fmt.Sprintf("getting a category with id: '%d' from DB faild", id), err)
			}
		}
	}

	id, err := app.ForumData.InsertPost(postData.Theme, postData.Text, nil, currentClient.session.User.ID, dateCreate, postData.CategoriesID)
	if err != nil {
		return errHelper(app, currentClient, "insert a new post to DB failed", err)
	}

	app.InfoLog.Printf("Post is added to DB. id: '%d' categories: '%v' ", id, postData.CategoriesID)
	return nil
}
