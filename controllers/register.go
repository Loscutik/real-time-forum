package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"forum/application"
	"forum/errorhandle"
	"forum/model"
	"forum/session"

	"golang.org/x/crypto/bcrypt"
)

func HandleRegisterError(app *application.Application, w http.ResponseWriter, errMsg string) {
	app.InfoLog.Printf("Failed register attempt: %s", errMsg)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "failure", "error": errMsg})
}

// Process the register form
func RegisterPOST(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		username := r.PostFormValue("username")
		email := r.PostFormValue("email")
		password := r.PostFormValue("password")
		dateBirth := time.Date(2001, time.January,1,1,1,1,1,time.UTC)
gender:="He"
firstName:="John"
lastName:="Doe"

		// if the form values are empty, send them back to login page (needs rework for better validation)
		if username == "" {
			errMsg := "Username missing"
			HandleRegisterError(app, w, errMsg)
			return
		} else if email == "" {
			errMsg := "Email address missing"
			HandleRegisterError(app, w, errMsg)
			return
		} else if password == "" {
			errMsg := "Password missing"
			HandleRegisterError(app, w, errMsg)
			return
		}

		// password
		passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost) // hash the password
		if err != nil {
			errorhandle.ServerError(app, w, r, "password crypting failed", err)
			return
		}
		// add a user  to DB
		now := time.Now()
		user := model.User{
			Name:       username,
			Email:      email,
			DateCreate: now,
			DateBirth:  dateBirth, // TODO: convert to datetime
			Gender:     gender,
			FirstName:  firstName,
			LastName:   lastName,
		}

		id, err := app.ForumData.AddUser(&user, passwordHash)
		if err == nil { // the user is added - redirect to success page
			user.ID = id
			_, err := session.New(app, w, &user)
			if err != nil {
				errorhandle.ServerError(app, w, r, "session creation failed", err)
				return
			}

			app.InfoLog.Printf("Registered new user: %v", username)
			json.NewEncoder(w).Encode(map[string]string{"status": "success"})

		} else { // adding the user is failed
			switch err {
			case model.ErrUniqueUserName:
				errMsg := fmt.Sprintf("Username \"%s\" is already taken", username)
				HandleRegisterError(app, w, errMsg)
				return
			case model.ErrUniqueUserEmail:
				errMsg := fmt.Sprintf("Account with %s already exists", email)
				HandleRegisterError(app, w, errMsg)
				return
			default:
				errorhandle.ServerError(app, w, r, "adding the user failed", err)
				return
			}
		}
	}
}
