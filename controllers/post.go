package controllers

import (
	"encoding/json"
	"errors"
	"fmt"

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

func replyFullPostAndComments(app *application.Application, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) error {
	postId, err := parse.PayloadToInt(payload)
	if err != nil {
		return errHandler(app, conn, fmt.Sprintf("Invalid postID '%s'", payload), err)
	}

	post, err:=getPostFromDB(app, conn, postId, sess)
	if err != nil {
		return err
	}

	err = sendFullPost(app, conn, post)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("Post is sent. id: '%d'", post.ID)
	return nil
}

func getPostFromDB(app *application.Application, conn *websocket.Conn, postId int, sess *session.Session) (*model.Post,error) {
	userID := 0
	if sess.IsLoggedin() {
		userID = sess.User.ID
	}

	post, err := app.ForumData.GetPostByID(postId, userID)
	if errors.Is(err, model.ErrNoRecord) {
		errorhandle.WebSocketBadRequest(app, conn, FullPostAndCommentsReply,fmt.Sprintf("cannot find a post with id '%d'", postId))
		return nil, errors.Join(wsmodel.ErrWarning, errors.New("cannot find a post"))
	}
	if err != nil {
		return nil, errHandler(app,conn, "get post from DB failed",err)
	}
	if post == nil {
		errorhandle.WebSocketBadRequest(app, conn, FullPostAndCommentsReply,fmt.Sprintf("cannot find a post with id '%d'", postId))
		return nil, errors.Join(wsmodel.ErrWarning, errors.New("cannot find a post"))
	}

	return post, nil
}

// Respond to GET request with specific post
func sendFullPost(app *application.Application, conn *websocket.Conn, post *model.Post) error {
	// Create message
	payload, err := json.Marshal(post)
	if err != nil {
		return errMarshal(app, conn, err)
	}

	message := wsmodel.Message{
		Type:    FullPostAndCommentsReply,
		Payload: payload,
	}

	if err = conn.WriteJSON(message); err != nil {
		return errWriteJSON(app, conn, err)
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
