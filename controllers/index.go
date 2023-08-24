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

	"github.com/gorilla/websocket"
)

type viewVarsMap map[string]any

// Home/Index page handler/controller
func Index(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// var categories []*model.Category
		viewVars := make(viewVarsMap, 5)

		if r.URL.Path != "/" {
			errors.NotFound(app, w, r)
			return
		}

		sess, userID := checkAuthenticated(r, &viewVars)

		// get all categories that have posts
		allCategories, err := getCategories(app, &viewVars)
		if err != nil {
			errors.ServerError(app, w, r, "getting categories failed", err)
			return
		}

		filter, err := getFilters(r, &viewVars, allCategories, sess.User)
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

		for {
			var message application.Message
			err := conn.ReadJSON(&message)
			fmt.Printf("message: %#v\n", message)
			if err != nil {
				errors.ServerError(app, w, r, "error during message reading", err)
				return
			}

			switch message.Type {
			case "fullPostAndCommentsRequest":
				postId, ok := parsePayloadToInt(app, conn, message.Payload)
				if !ok {
					return // TODO: parsePayload send error	message to client, should it return an error instead?
				}

				err = sendFullPost(app, conn, postId, sess)
				if err != nil {
					if err == ErrNoPost {
						errors.WebSocketError(app, conn, fmt.Sprintf("Could not find post with id %d", postId), nil) // TODO should it return(close connection)?
					} else {
						errors.WebSocketError(app, conn, "sending message failed", err)
						return
					}
				}
			case "loginRequest":
				fmt.Println("message.Payload: ", message.Payload)
				userCredentials, ok := parsePayloadToUserCredential(app, conn, message.Payload)
				if !ok {
					return // TODO: parsePayload send error	message to client, should it return an error instead?
				}

				fmt.Println("userCredentials: ", userCredentials)

				err = sendLoginReply(app, w, conn, userCredentials, sess)
				if err != nil {
					errors.WebSocketError(app, conn, "Login attempt failed", err)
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

func checkAuthenticated(r *http.Request, viewVars *viewVarsMap) (sess *session.Session, userID int) {
	userID = 0
	sess = r.Context().Value(acl.SessionKey).(*session.Session)
	(*viewVars)["Session"] = sess
	if sess.IsLoggedin() {
		userID = sess.User.ID
	}
	return
}

func getCategories(app *application.Application, viewVars *viewVarsMap) (allCategories []*model.Category, err error) {
	allCategories, err = app.ForumData.GetCategories()
	if err != nil {
		return nil, fmt.Errorf("getting data (set of categories) from DB failed: %v", err)
	}
	(*viewVars)["AllCategories"] = allCategories
	(*viewVars)["CurrentCategory"] = "All" // TODO: think about showing and filtering categories
	return
}

func getFilters(r *http.Request, viewVars *viewVarsMap, allCategories []*model.Category, user *model.User) (filter *model.Filter, err error) {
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

	filter = &model.Filter{
		CategoryID: categoryID,
	}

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

func parsePayloadToInt(app *application.Application, conn *websocket.Conn, payload any) (int, bool) {
	str, ok := payload.(string)
	if !ok {
		errors.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for postID %#v", payload), fmt.Errorf("type assertion failed"))
		return 0, false
	}

	number, err := strconv.Atoi(str)
	if err != nil {
		errors.WebSocketError(app, conn, fmt.Sprintf("Invalid postID %s", str), err)
		return 0, false
	}

	return number, true
}

func parsePayloadToUserCredential(app *application.Application, conn *websocket.Conn, payload any) (userCredentials, bool) {
	uC, ok := payload.(userCredentials)
	if !ok {
		errors.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for user credential %#v", payload), fmt.Errorf("type assertion failed"))
		return uC, false
	}

	return uC, true
}
