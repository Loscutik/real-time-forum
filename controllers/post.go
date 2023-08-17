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

// Respond to GET request with specific post
func PostGET(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var user *model.User
		var userID int
		viewVars := make(map[string]any)

		// add user to view vars if logged in
		if val := r.Context().Value(acl.UserKey); val != nil { // we might want to store user id instead
			if user = val.(*model.User); user != nil { // we can skip this?
				viewVars["User"] = user
				userID = user.ID
			}
		}

		postId, err := strconv.Atoi(r.URL.Path[len("/post/"):])
		if err != nil {
			errors.NotFound(app, w, r)
			return
		}

		// get the post to be rendered in the view
		post, err := app.ForumData.GetPostByID(postId, userID)
		if err != nil || post == nil {
			logger.Error(err)
			http.NotFound(w, r)
			return
		}

		// get all categories that have posts
		allCategories, err := app.ForumData.GetCategories()
		if err != nil {
			logger.Error(err)
		}

		viewVars["AllCategories"] = allCategories

		viewVars["Categories"] = post.Categories

		viewVars["Comments"] = post.Comments

		viewVars["Post"] = post

		if err := app.View.Execute(w, viewVars); err != nil {
			errors.ServerError(app, w, r, "tamplate executing faild", err)
			return
		}
	}
}

// Proccess the post creation form
func CreatePostPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var sess *session.Session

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

		dateCreate := time.Now()
		fmt.Printf("form %#v",r)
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
			app.ErrLog.Println("empty categories list")
			errMsg := "NO category"
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		categoriesID := make([]int, len(categories))
		for i, c := range categories {
			id, err := strconv.Atoi(c)
			if err != nil || id < 1 {
				app.ErrLog.Printf("wrong cathegory id: %s, err: %s", r.PostFormValue(F_AUTHORID), err)
				errMsg := "Category missing"
				json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
				return
			}

			_, err = app.ForumData.GetCategoryByID(id)
			if err != nil {
				app.ErrLog.Printf("wrong cathegory id: %s, err: %s", r.PostFormValue(F_AUTHORID), err)
				errMsg := "Category missing"
				json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
				return
			}

			categoriesID[i] = id
		}

		// add post to the DB
		id, err := app.ForumData.InsertPost(title, text, nil, sess.User.ID, dateCreate, categoriesID)
		if err != nil {
			errors.ServerError(app, w, r, "insert to DB failed", err)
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
