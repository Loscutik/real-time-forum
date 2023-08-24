package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"forum/application"
	"forum/errors"
	"forum/logger"
	"forum/model"
	"forum/session"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

func HandleLoginError(app *application.Application, w http.ResponseWriter, errMsg string) {
	app.InfoLog.Printf("Failed login attempt: %s", errMsg)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
}

// Process the login form
func sendLoginReply(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, userCredentials userCredentials, sess *session.Session) error {
	if sess.IsLoggedin() {
		return fmt.Errorf("a user has already logged in")
	}

	var err error
	var user *model.User
	// username := r.PostFormValue("username")
	// password := r.FormValue("password")

	// if the form values are empty, send them back to login page (needs rework for better validation)
	if userCredentials.username == "" || userCredentials.username == "undefined" {
		errors.WebSocketInfo(app, conn, "Username missing")
		return nil
	}
	if userCredentials.password == "" || userCredentials.password == "undefined" {
		errors.WebSocketInfo(app, conn, "Password missing")
		return nil
	}

	// Does the given username exist in database?
	if user, err = app.ForumData.GetUserByName(userCredentials.username); err != nil {
		if err == model.ErrNoRecord {
			errors.WebSocketInfo(app, conn, fmt.Sprintf("User \"%s\" doesn't exist", userCredentials.username))
			return nil
		}

		return fmt.Errorf("GetUserByName failed %v", err)
		// Does the password match?
	}

	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userCredentials.password)); err != nil {
		errors.WebSocketInfo(app, conn, "Wrong password")
		return nil
	}

	app.InfoLog.Printf("User %v signed in", userCredentials.username)

	sess, err = session.New(app, w, user)
	if err != nil {
		return fmt.Errorf("session creation failed: %v", err)
	}

	// Create message
	message := application.Message{
		Type:    "loginReply",
		Payload: "success", // TODO should this send something, like username
	}

	if err = conn.WriteJSON(message); err != nil {
		return fmt.Errorf("WriteJSON failed: %v", err)
	}

	return nil
}

// Logging out handler/controller
func Logout(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ses, err := session.Get(app, w, r)
		if err != nil {
			errors.ServerError(app, w, r, fmt.Sprintf("func %s failed ", logger.GetCurrentFuncName()), err)
			return
		}

		if ses.IsLoggedin() {
			err = app.ForumData.DeleteUsersSession(ses.User.ID)
			if err != nil {
				errors.ServerError(app, w, r, "deleting the expired session failed", err)
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:    "session_token",
				Value:   "",
				Expires: time.Now(),
			})
		}
		// w.WriteHeader(200)
		fmt.Fprint(w, `{"status": "success"}`)

		// json.NewEncoder(w).Encode(map[string]string{"status": "success"})

		// Logout was successful and send them back to home page
		// http.Redirect(w, r, "/", http.StatusFound)
	}
}
