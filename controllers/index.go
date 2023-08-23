// TODO tidy filtering of categories (get rid of ["CurrentCategory"], because filter has a method IsCheckedCategory(id)bool)
// TODO change user checking to session check (ses.isLoggedIn)
// TODO if adding filters, change name="author" to "authorID" in home.tmpl
// TODO create session table in DB
package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"forum/application"
	"forum/errors"
	"forum/model"
	"forum/route/middleware/acl"
	"forum/session"
)

type viewVarsMap map[string]any

type Message struct {
	Type    string      `json:"type"`
	Payload interface{} `json:"payload"`
}

// Home/Index page handler/controller
func Index(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// var categories []*model.Category
		viewVars := make(viewVarsMap, 5)

		if r.URL.Path != "/" {
			errors.NotFound(app, w, r)
			return
		}

		user, userID := checkAuthenticated(r, &viewVars)

		// get all categories that have posts
		allCategories, err := getCategories(app, &viewVars)
		if err != nil {
			errors.ServerError(app, w, r, "getting categories failed", err)
			return
		}

		filter, err := getFilters(r, &viewVars, allCategories, user)
		if err != nil {
			errors.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("getting filter failed: %v", err))
			return
		}

		posts, err := app.ForumData.GetPosts(filter, userID)
		if err != nil {
			errors.ServerError(app, w, r, "getting data from DB failed", err)
			return
		}

		createPostsPreview(posts)

		// set the data to the view
		viewVars["Posts"] = posts

		// render the view
		if err = app.View.Execute(w, viewVars); err != nil {
			errors.ServerError(app, w, r, "tamplate executing faild", err)
			return
		}
	}
}

// IndexWs handles websocket requests from the main page. URL: /ws
func IndexWs(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		conn, err := app.Upgrader.Upgrade(w, r, nil)
		if err != nil {
			errors.ServerError(app, w, r, "Upgrade failed:", err)
			return
		}
		defer conn.Close()

		app.InfoLog.Printf("connection to %s is upgraded to the WebSocket protocol", r.URL.Path)

		sess, err := session.Get(app, w, r)
		if err != nil {
			errors.ServerError(app, w, r, "getting a session failed", err)
			return
		}

		var message Message
		for {
			err := conn.ReadJSON(&message)
			if err != nil {
				errors.ServerError(app, w, r, "error during message reading", err)
				return
			}

			// TODO: how to handle conn if there is an error
			switch message.Type {
			case "fullPostAndCommentsRequest":
				payload, ok := message.Payload.(string)
				if !ok {
					errors.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("Invalid payload for postID %#v", message.Payload))
					return
				}

				postId, err := strconv.Atoi(payload)
				if err != nil {
					errors.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("Invalid postID %s", payload))
					return
				}

				userID := 0
				if sess.IsLoggedin() {
					userID = sess.User.ID
				}

				post, err := getPost(app, postId, userID)
				if err != nil {
					errors.ServerError(app, w, r, fmt.Sprintf("getting post for id %d failed", postId), err)
					return
				}
				if post == nil {
					errors.NotFound(app, w, r)
					return
				}

				// Create message
				message := Message{
					Type:    "fullPostAndCommentsReply",
					Payload: post,
				}

				// Send scores to front-end
				if err := conn.WriteJSON(message); err != nil {
					errors.ServerError(app, w, r, "writeJSON failed", err)
					return
				}
			default:
				app.ErrLog.Printf("unknown type message received: %s", message.Type)

			}

		}
		// Allow collection of memory referenced by the caller by doing all work in
		// new goroutines.
		// go client.WritePump(app.ErrLog, app.InfoLog)
		// go client.ReadPump(app.ErrLog)
	}
}

func pickCategory(categories []*model.Category, id int) *model.Category {
	for _, category := range categories {
		if category.ID == id {
			return category
		}
	}
	return nil
}

func checkAuthenticated(r *http.Request, viewVars *viewVarsMap) (user *model.User, userID int) {
	(*viewVars)["Authenticated"] = false
	if r.Context().Value(acl.UserKey) != nil {
		if user = r.Context().Value(acl.UserKey).(*model.User); user != nil {
			(*viewVars)["Authenticated"] = true
			(*viewVars)["User"] = user
			userID = user.ID
		}
	}
	return
}

func getCategories(app *application.Application, viewVars *viewVarsMap) (allCategories []*model.Category, err error) {
	allCategories, err = app.ForumData.GetCategories()
	if err != nil {
		return nil, fmt.Errorf("getting data (set of categories) from DB failed: %v", err)
	}
	(*viewVars)["AllCategories"] = allCategories
	(*viewVars)["CurrentCategory"] = "All"
	return
}

func getFilters(r *http.Request, viewVars *viewVarsMap, allCategories []*model.Category, user *model.User) (filter *model.Filter, err error) {
	filter = &model.Filter{}

	// get category filters
	uQ := r.URL.Query()
	var categoryID []int
	if len(uQ[F_CATEGORIESID]) > 0 {
		currentCategory := []string{}
		for _, c := range uQ[F_CATEGORIESID] {
			id, err := strconv.Atoi(c)
			if err != nil || id <= 0 || id > len(allCategories) {
				return nil, fmt.Errorf("wrong category id in the filter request: %s, err: %s", c, err)
			}

			categoryID = append(categoryID, id)
			currentCategory = append(currentCategory, pickCategory(allCategories, id).Name)
		}
		(*viewVars)["CurrentCategory"] = currentCategory
	}

	filter.CategoryID = categoryID

	// filter = &model.Filter{
	// 	AuthorID:         0,
	// 	CategoryID:       categoryID,
	// 	LikedByUserID:    0,
	// 	DisLikedByUserID: 0,
	// }

	// get author's filters
	if user != nil {
		if uQ.Get(F_AUTHORID) != "" {
			filter.AuthorID = user.ID
		}
		if uQ.Get(F_LIKEBY) != "" {
			filter.LikedByUserID = user.ID
		}
		if uQ.Get(F_DISLIKEBY) != "" {
			filter.DisLikedByUserID = user.ID
		}

	}
	return
}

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
