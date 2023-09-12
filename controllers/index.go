// TODO if adding filters, change name="author" to "authorID" in home.tmpl
// TODO for security reason perhaps we should validate forms' fields on front-end and close the wedsocket connection after any errors including like "wrong username or password"
// TODO if the server sends an error message "not logged in" the connection will not be closed, so JS can ask the user to login
// TODO simplify the templates, cause javascript now rules the view
// TODO encode the password in the message from front end to base64 (or the all message content)
// TODO delete fmt.Print...
package controllers

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/route/middleware/acl"
	"forum/session"
	"forum/wsmodel"

	"github.com/gorilla/websocket"
)

type viewVarsMap map[string]any

// Home/Index page handler/controller
func Index(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// var categories []*model.Category
		viewVars := make(viewVarsMap, 5)

		if r.URL.Path != "/" {
			errorhandle.NotFound(app, w, r)
			return
		}

		sess, userID := checkAuthenticated(r, &viewVars)

		// get all categories that have posts
		allCategories, err := getCategories(app, &viewVars)
		if err != nil {
			errorhandle.ServerError(app, w, r, "getting categories failed", err)
			return
		}

		filter, err := getFilters(r, &viewVars, allCategories, sess.User)
		if err != nil {
			errorhandle.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("getting filter failed: %v", err))
			return
		}

		posts, err := app.ForumData.GetPosts(0, 0, filter, userID)
		if err != nil {
			errorhandle.ServerError(app, w, r, "getting data from DB failed", err)
			return
		}

		createPostsPreview(posts)

		// set the data to the view
		viewVars["Posts"] = posts

		// render the view
		if err = app.View.Execute(w, viewVars); err != nil {
			errorhandle.ServerError(app, w, r, "tamplate executing faild", err)
			return
		}
	}
}

// IndexWs handles websocket requests from the main page. URL: /ws
func IndexWs(app *application.Application) http.HandlerFunc {
	const (
		pongWait   = 60 * time.Second    // Time allowed to read the next pong message from the peer.
		pingPeriod = (pongWait * 9) / 10 // Send pings to peer with this period. Must be less than pongWait.
	)
	return func(w http.ResponseWriter, r *http.Request) {
		sess, err := session.Get(app, w, r)
		if err != nil {
			errorhandle.ServerError(app, w, r, "getting a session failed", err)
			return
		}

		conn, err := app.Upgrader.Upgrade(w, r, nil)
		if err != nil {
			errorhandle.ServerError(app, w, r, "Upgrade failed:", err)
			return
		}
		ticker := time.NewTicker(pingPeriod) // TODO implement this
		defer func() {
			ticker.Stop()
			conn.Close()
			app.InfoLog.Printf("connection to '%s' is closed", r.URL.Path)
		}()

		app.InfoLog.Printf("connection '%p' to '%s' is upgraded to the WebSocket protocol", conn, r.URL.Path)

		err = sendSession(app, conn, sess)
		if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			return
		}
		for {
			var message wsmodel.Message
			err := conn.ReadJSON(&message)
			fmt.Printf("message: %s,  err: %#v\n", message, err)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					app.ErrLog.Printf("websocket connection '%p' to '%s' was unexpected closed: %#v", conn, conn.LocalAddr(), err)
				}
				app.InfoLog.Printf("websocket connection '%p' to '%s' is closing: %#v", conn, conn.LocalAddr(), err)
				return
			}

			// switch message.Type {
			// 
			// case FullPostAndCommentsRequest: // TODO Naming:  FullPostWithCommentsRequest
			// 	err := replyFullPostAndComments(app, conn, sess, message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case NewPostRequest:
			// 	err := replyNewPost(app, conn, sess, message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case RegisterRequest:
			// 	sess, err = replyRegister(app, w, conn, sess, message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case LoginRequest:
			// 	sess, err = replyLogin(app,w,conn,sess,message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case LogoutRequest:
			// 	sess, err = replyLogout(app,w, conn, sess,[]byte{})
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case PostsPortionRequest:
			// 	err := replyPosts(app, conn, sess, message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// case NewCommentRequest:
			// 	err := replyNewComment(app, conn, sess, message.Payload)
			// 	if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
			// 		return
			// 	}
			// default:
			// 	app.ErrLog.Printf("unknown type message received: %s", message.Type)

			// }
			if message.IsAuthentification() { // authentication repliers return the session as well
				sess, err = replierAuthenticators[message.Type](app, w, conn, sess, message)
				if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
					return
				}

			} else {
				replier, ok := repliers[message.Type]
				if !ok {
					app.ErrLog.Printf("unknown type message received: %s", message.Type)
					continue
				}

				err := replier(app, conn, sess, message)
				if err != nil && !errors.Is(err, wsmodel.ErrWarning) {
					return
				}

			}
		}
	}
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
		return nil, fmt.Errorf("getting data (set of categories) from DB failed: %w", err)
	}
	(*viewVars)["AllCategories"] = allCategories
	return
}

func getFilters(r *http.Request, viewVars *viewVarsMap, allCategories []*model.Category, user *model.User) (filter *model.Filter, err error) {
	// get category filters
	uQ := r.URL.Query()
	var categoryID []int
	if len(uQ[F_CATEGORIESID]) > 0 {
		for _, c := range uQ[F_CATEGORIESID] {
			id, err := strconv.Atoi(c)
			if err != nil || id <= 0 {
				return nil, fmt.Errorf("wrong category id in the filter request: '%s', err: %s", c, err)
			}
			categoryID = append(categoryID, id)
		}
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

func sendSession(app *application.Application, conn *websocket.Conn, sess *session.Session) error {
	
	message, err := wsmodel.CreateMessage(wsmodel.CurrentSession, "success", sess)
	if err != nil {
		return errCreateMessage(app, conn, err)
	}

	if err = conn.WriteJSON(message); err != nil {
		return errWriteJSON(app, conn, err)
	}

	app.InfoLog.Printf("Websocket: send a session message. Status: %s, user: %s", sess.GetStatus(), sess.User)
	return nil
}
