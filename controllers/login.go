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

	"golang.org/x/crypto/bcrypt"
)

func HandleLoginError(app *application.Application, w http.ResponseWriter, errMsg string) {
	app.InfoLog.Printf("Failed login attempt: %s", errMsg)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
}

// Process the login form
func LoginPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		var user *model.User
		username := r.PostFormValue("username")
		password := r.FormValue("password")
fmt.Printf("username: %v, password: %v\n", username, password)
		// if the form values are empty, send them back to login page (needs rework for better validation)
		if username == "" || username == "undefined" {
			HandleLoginError(app, w, "Username missing")
			return
		}
		if password == "" || password == "undefined" {
			HandleLoginError(app, w, "No password entered")
			return
		}

		// Does the given username exist in database?
		if user, err = app.ForumData.GetUserByName(username); err != nil {

			if err == model.ErrNoRecord {
				HandleLoginError(app, w, fmt.Sprintf("User \"%s\" doesn't exist", username))
				return
			}

			errors.ServerError(app, w, r, "Login attempt failed", err)
			return
			// Does the password match?
		}

		if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
			HandleLoginError(app, w, "Wrong password")
			return
		}
		
		app.InfoLog.Printf("User %v signed in", username)
		
		// make the session for this user
		session.New(app, w, user.ID)
		
		// Login was successful, send successful JSON response
		json.NewEncoder(w).Encode(map[string]string{"status": "success"})
	}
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
		//w.WriteHeader(200)
		fmt.Fprint(w, `{"status": "success"}`)

		// json.NewEncoder(w).Encode(map[string]string{"status": "success"})

		// Logout was successful and send them back to home page
		//http.Redirect(w, r, "/", http.StatusFound)
	}
}
