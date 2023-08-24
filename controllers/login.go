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
func sendLoginReply(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, userCredentials userCredentials, sess *session.Session) (*session.Session,error) {
	if sess.IsLoggedin() {
		return sess, fmt.Errorf("a user has already logged in")
	}

	var err error
	var user *model.User
	// username := r.PostFormValue("username")
	// password := r.FormValue("password")

	// if the form values are empty, send them back to login page (needs rework for better validation)
	if userCredentials.Username == "" || userCredentials.Username == "undefined" {
		errors.WebSocketInfo(app, conn, "Username missing")
		return sess, nil
	}
	if userCredentials.Password == "" || userCredentials.Password == "undefined" {
		errors.WebSocketInfo(app, conn, "Password missing")
		return sess, nil
	}

	// Does the given username exist in database?
	if user, err = app.ForumData.GetUserByName(userCredentials.Username); err != nil {
		if err == model.ErrNoRecord {
			errors.WebSocketInfo(app, conn, fmt.Sprintf("User \"%s\" doesn't exist", userCredentials.Username))
			return sess, nil
		}

		return sess, fmt.Errorf("GetUserByName failed %v", err)
	}
	
	// Does the password match?
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userCredentials.Password)); err != nil {
		errors.WebSocketInfo(app, conn, "Wrong password")
		return sess, nil
	}

	app.InfoLog.Printf("User %v signed in", userCredentials.Username)

	newSess, err := session.New(app, w, user)
	if err != nil {
		return sess,fmt.Errorf("session creation failed: %v", err)
	}

	// Create message
	payload, err := json.Marshal(newSess)
	if err != nil {
		return sess,fmt.Errorf("marshaling new session failed: %v", err)
	}
	message := application.Message{
		Type:    "loginReply",
		Payload: payload, // TODO should this send something, like username
	}
	fmt.Printf("payload for sending: %s\n", payload)
	if err = conn.WriteJSON(message); err != nil {
		return sess,fmt.Errorf("WriteJSON failed: %v", err)
	}

	return newSess, nil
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
