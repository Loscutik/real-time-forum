package controllers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/session"
	"forum/wsmodel"
	"forum/wsmodel/parse"

	"github.com/gorilla/websocket"
	"golang.org/x/crypto/bcrypt"
)

func HandleLoginError(app *application.Application, w http.ResponseWriter, errMsg string) {
	app.InfoLog.Printf("Failed login attempt: %s", errMsg)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
}

// Process the login form
func sendLoginReply(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, userCredentials wsmodel.UserCredentials, sess *session.Session) (*session.Session, error) {
	if sess.IsLoggedin() {
		return sess, fmt.Errorf("a user has already logged in")
	}

	var err error
	var user *model.User

	// if the form values are empty, send them back to login page (needs rework for better validation)
	if userCredentials.Username == "" || userCredentials.Username == "undefined" {
		errorhandle.WebSocketBadRequest(app, conn, LoginRequest, "Username missing")
		return sess, errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("username missing"))
	}
	if userCredentials.Password == "" || userCredentials.Password == "undefined" {
		errorhandle.WebSocketBadRequest(app, conn, LoginRequest, "Password missing")
		return sess, errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("password missing"))
	}

	// Does the given username exist in database?
	if user, err = app.ForumData.GetUserByName(userCredentials.Username); err != nil {
		if err == model.ErrNoRecord {
			errorhandle.WebSocketBadRequest(app, conn, LoginRequest, fmt.Sprintf("User \"%s\" doesn't exist", userCredentials.Username))
			return sess, errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("user doesn't exist"))
		}

		return sess, fmt.Errorf("GetUserByName failed %v", err)
	}

	// Does the password match?
	if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(userCredentials.Password)); err != nil {
		errorhandle.WebSocketBadRequest(app, conn, LoginRequest, "Wrong password")
		return sess, errors.Join(wsmodel.ErrWarningAndKeepConnection, errors.New("wrong password"))
	}

	app.InfoLog.Printf("User %v signed in", userCredentials.Username)

	newSess, err := session.New(app, w, user)
	if err != nil {
		return sess, fmt.Errorf("session creation failed: %v", err)
	}

	// Create message
	payload, err := json.Marshal(wsmodel.Payload{Result: "success", Data: newSess})
	if err != nil {
		return sess, fmt.Errorf("marshaling new session failed: %v", err)
	}

	message := wsmodel.Message{
		Type:    LoginReply,
		Payload: payload,
	}
	fmt.Printf("payload for sending: %s\n", payload)
	if err = conn.WriteJSON(message); err != nil {
		return sess, fmt.Errorf("WriteJSON failed: %v", err)
	}

	return newSess, nil
}

func replyLogin(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, sess *session.Session, payload json.RawMessage) (*session.Session, error) {
	fmt.Printf("message.Payload: %s\n", payload)
	userCredentials, err := parse.PayloadToUserCredential(payload)
	if err != nil {
		errorhandle.WebSocketError(app, conn, fmt.Sprintf("Invalid payload for user credential %s", payload), err)
		return sess, errors.New("invalid payload for user credential")
	}

	fmt.Println("userCredentials: ", userCredentials)

	sess, err = sendLoginReply(app, w, conn, userCredentials, sess)
	if errors.Is(err, wsmodel.ErrWarningAndKeepConnection) {
		app.InfoLog.Printf("incorrect login data: %v", err)
		return sess, errors.Join(errors.New("incorrect login data"), err)
	}
	if err != nil {
		errorhandle.WebSocketError(app, conn, "Login attempt failed", err)
		return sess, err
	}

	return sess, nil
}

func replyLogout(app *application.Application, w http.ResponseWriter, conn *websocket.Conn, sess *session.Session) (*session.Session, error) {
	if !sess.IsLoggedin() {
		errorhandle.WebSocketError(app, conn, "Logout attempt failed", errors.New("no logged user"))
		return sess, errors.New("no logged user")
	}

	err := app.ForumData.DeleteUsersSession(sess.User.Uuid) // TODO 1 change to (uuid)
	if err != nil {
		errorhandle.WebSocketError(app, conn, "deleting the session failed", err)
		return sess, err
	}

	newSess := session.NotloggedinSession()
	payload, err := json.Marshal(wsmodel.Payload{Result: "success"})
	if err != nil {
		return sess, fmt.Errorf("marshaling new session failed: %v", err)
	}

	message := wsmodel.Message{
		Type:    LogoutReply,
		Payload: payload,
	}
	if err = conn.WriteJSON(message); err != nil {
		return sess, fmt.Errorf("WriteJSON failed: %v", err)
	}

	return newSess, nil
}
