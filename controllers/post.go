package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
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
		errorhandle.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for postID %s", payload), err)
		return fmt.Errorf("cannot parse the post ID: %v", err)
	}

	err = sendFullPost(app, conn, postId, sess)
	if err != nil {
		if err == ErrNoPost {
			errorhandle.WebSocketError(app, conn, fmt.Sprintf("cannot find a post with id %d", postId), nil)
			return errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("cannot find a post"))
		} else {
			errorhandle.WebSocketError(app, conn, "cannot send the message with the post", err)
			return fmt.Errorf("cannot send the message with the post: %v", err)
		}
	}
	return nil
}

// Proccess the post creation form
func CreatePostPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var sess *session.Session

		// check if the user is logged in

		if sess, err = session.Get(app, w, r); err != nil {
			errorhandle.ServerError(app, w, r, "getting a session failed", err)
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": err.Error()})
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		if !sess.IsLoggedin() {
			errMsg := "Session " + sess.GetStatus()
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Println("Failed create post attempt: User session has expired")
			return
		}

		dateCreate := time.Now()
		fmt.Printf("form %#v", r)
		title := r.PostFormValue(F_THEME)
		text := r.PostFormValue(F_CONTENT)

		if strings.TrimSpace(title) == "" {
			app.InfoLog.Println("Failed create post attempt: No text or title provided")
			errMsg := "Title missing"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		if strings.TrimSpace(text) == "" {
			app.InfoLog.Println("Failed create post attempt: No text or title provided")
			errMsg := "Text missing"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		categories := r.PostForm[F_CATEGORIESID]
		if len(categories) == 0 {
			app.ErrLog.Output(2, "empty categories list")
			errMsg := "NO category"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		categoriesID := make([]int, len(categories))
		for i, c := range categories {
			id, err := strconv.Atoi(c)
			if err != nil || id < 1 {
				app.ErrLog.Output(2, fmt.Sprintf("wrong cathegory id: %s, err: %s", r.PostFormValue(F_AUTHORID), err))
				errMsg := "Category missing"
				json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
				return
			}

			_, err = app.ForumData.GetCategoryByID(id)
			if err != nil {
				app.ErrLog.Output(2, fmt.Sprintf("wrong cathegory id: %s, err: %s", r.PostFormValue(F_AUTHORID), err))
				errMsg := "Category missing"
				json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
				return
			}

			categoriesID[i] = id
		}

		// add post to the DB
		id, err := app.ForumData.InsertPost(title, text, nil, sess.User.ID, dateCreate, categoriesID)
		if err != nil {
			errorhandle.ServerError(app, w, r, "insert to DB failed", err)
			return
		}

		app.InfoLog.Printf("Post is added with categories = %v", categories)

		app.InfoLog.Printf("New post created - %v", id)
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "redirect": fmt.Sprintf("/post/%v", id)})
	}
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
