package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"forum/application"
	"forum/errors"
	"forum/logger"
	"forum/model"
	"forum/route/middleware/acl"
	"forum/session"
)

// Proccess the post creation form
func CreateCommentPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var sess *session.Session
		var postId int

		// check if the user is logged in
		if sess, err = session.Get(app, w, r); err != nil {
			errors.ServerError(app, w, r, fmt.Sprintf("func %s failed ", logger.GetCurrentFuncName()), err)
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

		content := r.FormValue("text")
		if strings.TrimSpace(content) == "" {
			app.InfoLog.Println("Failed create post attempt: No text or title provided")
			errMsg := "Text missing"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		if postId, err = strconv.Atoi(r.FormValue("postid")); err != nil {
			errors.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("A comment creating is faild: wrong athor id: %s, err: %s", r.FormValue("postid"), err))
			return
		}

		// add the comment to the DB
		id, err := app.ForumData.InsertComment(postId, r.FormValue("text"), nil, sess.User.ID, time.Now())
		if err != nil {
			errors.ServerError(app, w, r, "insert a comment to DB failed", err)
			return
		}

		app.InfoLog.Printf("New post created - %v", id)
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
}

// Delete the comment
func DeleteComment(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var id int
		var err error
		var comment *model.Comment
		var user *model.User

		// Only authenticate users can delete comments
		if r.Context().Value(acl.UserKey) == nil { // we might want to store user id instead
			errMsg := "Authentication needed"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete comment: %s", errMsg)
			return
		}

		if user = r.Context().Value(acl.UserKey).(*model.User); user == nil {
			errMsg := "Authentication needed"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete comment: %s", errMsg)
			return
		}

		// Check if comment id is provided
		if r.FormValue("id") == "" {
			errMsg := "Missing Comment Id"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete Comment: %s", errMsg)
			return
		}

		if id, err = strconv.Atoi(r.FormValue("id")); err != nil {
			errMsg := "Invalid comment Id"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete comment: %s", errMsg)
			return
		}

		// Check if we have to post
		if comment, err = app.ForumData.GetCommentByID(id); err != nil {
			errMsg := "No such comment in DB"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete comment: %s", errMsg)
			return
		}

		// Check if we are the author of this post
		if comment.Message.Author.ID != user.ID {
			errMsg := "User is not the author of this comment"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			app.InfoLog.Printf("Failed to delete comment: %s", errMsg)
			return
		}

		if err = app.ForumData.Delete(id); err != nil {
			errors.ServerError(app, w, r, fmt.Sprintf("comment delete failed: func %s:", logger.GetCurrentFuncName()), err)
			return
		}

		if err = app.ForumData.DeleteCommentLikeByMessageID(id); err != nil {
			errors.ServerError(app, w, r, fmt.Sprintf("comment delete failed: func %s:", logger.GetCurrentFuncName()), err)
			return
		}

		app.InfoLog.Printf("Post deleted successfully %v", comment.ID)
		json.NewEncoder(w).Encode(map[string]string{"status": "success", "redirect": fmt.Sprintf("/post/%v", comment.PostID)})
	}
}
