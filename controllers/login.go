package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"forum/application"
	"forum/errors"
	"forum/logger"
	"forum/session"

	"golang.org/x/crypto/bcrypt"
)

// Process the login form
func LoginPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var err error
		username := r.FormValue("username")
		password := r.FormValue("password")

		// if the form values are empty, send them back to login page (needs rework for better validation)
		if r.FormValue("username") == "" || r.FormValue("username") == "undefined" {
			errStr := "Failed login attempt: No username received"
			errMsg := "Username missing"
			logger.Error(errStr)
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}
		if r.FormValue("password") == "" || r.FormValue("password") == "undefined" {
			errStr := "Failed login attempt: No password received"
			errMsg := "No password entered"
			logger.Error(errStr)
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
		}

		// Does the given username exist in database?
		if user, err := app.ForumData.GetUserByName(username); err != nil {
			// TODO: maybe it was a internal error?
			fmt.Printf("Failed login attempt: No such user %s\n", username)
			errMsg := fmt.Sprintf("User \"%s\" doesn't exist", username)
			logger.Error(err)
			json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
			return
			// Does the password match?
		} else if err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err == nil {
			logger.Info("User %v signed in", username)

			// make the session for this user
			session.New(app, w, user.ID)

			// Login was successful, send successful JSON response
			json.NewEncoder(w).Encode(map[string]string{"status": "success"})
			return
		}

		// Login failed, send unsuccessful JSON response
		// TODO: err value in logger.Error(err) is nil?
		errMsg := "Wrong password"
		logger.Error(err)
		json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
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
				Name:    "SID",
				Value:   "",
				Expires: time.Now(),
			})
		}

		// Logout was successful and send them back to home page
		http.Redirect(w, r, "/", http.StatusFound)
	}
}
