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

// Respond to GET request with specific post
func sendFullPost(app *application.Application, conn *websocket.Conn, postId int, sess *session.Session) error {
	userID := 0
	if sess.IsLoggedin() {
		userID = sess.User.ID
	}

	post, err := app.ForumData.GetPostByID(postId, userID)
	if errors.Is(err, model.ErrNoRecord) {
		return ErrNoPost
	}
	if err != nil {
		return fmt.Errorf("GetPostByID failed: %v", err)
	}

	if post == nil {
		return ErrNoPost
	}

	// Create message
	payload, err := json.Marshal(post)
	if err != nil {
		return fmt.Errorf("marshaling post failed: %v", err)
	}

	message := wsmodel.Message{
		Type:    FullPostAndCommentsReply,
		Payload: payload,
	}

	if err = conn.WriteJSON(message); err != nil {
		return fmt.Errorf("WriteJSON failed: %v", err)
	}

	return nil
}

func replyFullPostAndComments(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	postId, err := parse.PayloadToInt(payload)
	if err != nil {
		errorhandle.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for postID '%s'", payload), err)
		return fmt.Errorf("cannot parse the post ID: %v", err)
	}

	err = sendFullPost(app, conn, postId, sess)
	if err != nil {
		if err == ErrNoPost {
			errorhandle.WebSocketError(app, conn, fmt.Sprintf("cannot find a post with id '%d'", postId), nil)
			return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("cannot find a post"))
		} else {
			errorhandle.WebSocketError(app, conn, "cannot send the message with the post", err)
			return fmt.Errorf("cannot send the message with the post: %v", err)
		}
	}
	return nil
}

func sendPostReply(app *application.Application, conn *websocket.Conn, postData wsmodel.Post, authorID int) error {
	dateCreate := time.Now()

	errmessage := postData.Validate()
	if errmessage != "" {
		errorhandle.WebSocketBadRequest(app, conn, newPostReply, errmessage)
		return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New(errmessage))
	}

	for _, id := range postData.CategoriesID {
		_, err := app.ForumData.GetCategoryByID(id)
		if err != nil {
			if errors.Is(err, model.ErrNoRecord) {
				return fmt.Errorf("wrong cathegory id: '%d', err: %s", id, err)
			} else {
				return fmt.Errorf("wrong cathegory id: '%d', err: %s", id, err)
			}
		}
	}

	// add post to the DB
	id, err := app.ForumData.InsertPost(postData.Theme, postData.Text, nil, authorID, dateCreate, postData.CategoriesID)
	if err != nil {
		return fmt.Errorf("insert to DB failed: %v", err)
	}

	app.InfoLog.Printf("Post is added with categories = '%v', id '%d'", postData.CategoriesID, id)

	// Create message
	payload, err := json.Marshal(wsmodel.Payload{Result: "success"}) // TODO do we have to send the new post?
	if err != nil {
		return fmt.Errorf("failed to marshal a reply message: %v", err)
	}

	message := wsmodel.Message{
		Type:    newPostReply,
		Payload: payload,
	}
	fmt.Printf("post's payload for sending: %s\n", payload)
	if err = conn.WriteJSON(message); err != nil {
		return fmt.Errorf("WriteJSON failed: %v", err)
	}

	return nil
}

// Proccess the post creation
func replyCreatePost(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	if !sess.IsLoggedin() {
		return fmt.Errorf("a user has not logged in")
	}
	var err error

	postData, err := parse.PayloadToPost(payload)
	if err != nil {
		errorhandle.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for a new post %s", payload), err)
		return errors.New("invalid payload for a new post")
	}

	err = sendPostReply(app, conn, postData, sess.User.ID)
	if errors.Is(err, wsmodel.ErrWarningAndKeepConnection) {
		app.InfoLog.Printf("incorrect data for a new post: %v", err)
		return errors.Join(errors.New("incorrect data  for a new post"), err)
	}
	if err != nil {
		errorhandle.WebSocketError(app, conn, "failed to create a post", err)
		return err
	}

	return nil
}

/*
// Delete the post
func DeletePost(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id int
		var err error
		var post *model.Post
		var user *model.User

		// Only authenticate users can delete posts
		if r.Context().Value(acl.UserKey) == nil { // we might want to store user id instead
			errMsg := "Authentication needed"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		if user = r.Context().Value(acl.UserKey).(*model.User); user == nil {
			errMsg := "Authentication needed"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		// Check if post id is provided
		if r.FormValue("id") == "" {
			errMsg := "Missing Post Id"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		if id, err = strconv.Atoi(r.FormValue("id")); err != nil {
			errMsg := "Invalid post Id"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		// Check if we have to post
		if post, err = app.ForumData.GetPostByID(int64(id)); err != nil {
			errMsg := "No such post in DB"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		// Check if we are the author of this post
		if post.UserId != user.Id {
			errMsg := "User is not the author of this post"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed to delete post: %s", errMsg)
			return
		}

		if err = post.Delete(); err != nil {
			logger.Error(err)
			http.Error(w, "Internal Error", http.StatusInternalServerError)
			return
		}

		if err = model.RemoveReactionByPostId(post.Id, true); err != nil {
			logger.Error(err)
			http.Error(w, "Internal Error", http.StatusInternalServerError)
			return
		}

		app.InfoLog.Println("Post deleted successfully %v:%v", post.Id, post.Title)
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "redirect": "/"})
	}
}
*/
