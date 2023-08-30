package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
)

// Proccess the post creation
func replyCreatePost(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	if !sess.IsLoggedin() {
		return fmt.Errorf("a user has not logged in")
	}
	var err error

	postData, err := parse.PayloadToPost(payload)
	if err != nil {
		return errHandler(app, conn, fmt.Sprintf("Invalid payload for a new post: %s", payload), err)
	}

	errmessage := postData.Validate()
	if errmessage != "" {
		errorhandle.WebSocketBadRequest(app, conn, newPostReply, errmessage)
		return errors.Join(wsmodel.ErrWarning, errors.New(errmessage))
	}

	err = savePostToDB(app, conn, postData, sess.User.ID)
	if err != nil {
		return err
	}

	err = sendPostReply(app, conn, postData, sess.User.ID)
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
				return errHandler(app, conn, fmt.Sprintf("no cathegory with id: '%d' in DB", id), err)
			} else {
				return errHandler(app, conn, fmt.Sprintf("getting a category with id: '%d' from DB faild", id), err)
			}
		}
	}

	id, err := app.ForumData.InsertPost(postData.Theme, postData.Text, nil, authorID, dateCreate, postData.CategoriesID)
	if err != nil {
		return errHandler(app, conn, "insert a new post to DB failed", err)
	}

	app.InfoLog.Printf("Post is added. id: '%d' categories: '%v', ", id, postData.CategoriesID)
	return nil
}

func sendPostReply(app *application.Application, conn *websocket.Conn, postData wsmodel.Post, authorID int) error {
	// Create message
	payload, err := json.Marshal(wsmodel.Payload{Result: "success"}) // TODO do we have to send the new post?
	if err != nil {
		return errMarshal(app, conn, err)
	}

	message := wsmodel.Message{
		Type:    newPostReply,
		Payload: payload,
	}
	fmt.Printf("post's payload for sending: %s\n", payload)
	if err = conn.WriteJSON(message); err != nil {
		return errWriteJSON(app, conn, err)
	}

	return nil
}

func errHandler(app *application.Application, conn *websocket.Conn, errMessage string, err error) error {
	errorhandle.WebSocketError(app, conn, errMessage, err)
	return fmt.Errorf("%s: %v", errMessage, err)
}

func errMarshal(app *application.Application, conn *websocket.Conn, err error) error {
	return errHandler(app,conn,"marshaling post failed",err)
}

func errWriteJSON(app *application.Application, conn *websocket.Conn, err error) error {
	return errHandler(app,conn,"WriteJSON to websocket failed",err)
}
