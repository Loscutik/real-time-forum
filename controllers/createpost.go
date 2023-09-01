package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"forum/application"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

// Proccess the post creation
func replyCreatePost(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	if !sess.IsLoggedin() {
		return errHelper(app, conn, "post creating is forbidden", errors.New("user has not logged in"))
	}
	var err error

	postData, err := parse.PayloadToPost(payload)
	if err != nil {
		return errHelper(app, conn, fmt.Sprintf("Invalid payload for a new post: %s", payload), err)
	}

	errmessage := postData.Validate()
	if errmessage != "" {
		return badRequestHelper(app, conn, newPostReply, errmessage)
	}

	err = savePostToDB(app, conn, postData, sess.User.ID)
	if err != nil {
		return err
	}

	posts, err := getPosts(app, conn, sess)
	if err != nil {
		return err
	}

	err = sendReply(app, conn, newPostReply, posts)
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

	app.InfoLog.Printf("Post is added. id: '%d' categories: '%v', ", id, postData.CategoriesID)
	return nil
}

func getPosts(app *application.Application, conn *websocket.Conn, sess *session.Session) ([]*model.Post, error) {
	posts, err := app.ForumData.GetPosts(&model.Filter{}, sess.User.ID) // TODO: so far there is nil instead of filters here
	if err != nil {
		return nil, errHelper(app, conn, "getting posts from DB failed", err)
	}

	createPostsPreview(posts)
	return posts, nil
}
