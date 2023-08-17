// TODO remove  sending error messages to client, has to just return an error.
package session

import (
	"database/sql"
	"fmt"
	"net/http"
	"time"

	"forum/application"
	"forum/model"

	"github.com/gofrs/uuid"
)

type loginStatus byte

const (
	loggedin loginStatus = iota
	experied
	notloggedin
)

const (
	EXP_SESSION               = 1200 * time.Second
	TIME_BEFORE_AFTER_REFRESH = 30
)

const SESSION_TOKEN = "session_token"

type Session struct {
	loginStatus loginStatus
	User        *model.User
}

func (s *Session) isExpired() bool {
	exp := s.User.ExpirySession.Time
	return exp.Before(time.Now())
}

func (s *Session) timeToExpired() time.Duration {
	exp := s.User.ExpirySession.Time
	return time.Until(exp)
}

func (s *Session) IsLoggedin() bool {
	return s.loginStatus == loggedin
}

func (s *Session) GetStatus() string {
	var status string
	switch s.loginStatus {
	case loggedin:
		status = "logged"
	case experied:
		status = "experied"
	case notloggedin:
		status = "not logged in"
	}
	return status
}

func NotloggedinSession() *Session {
	return &Session{notloggedin, nil}
}

/*
returns session which contains status of login and uses's data if it's logged in.
If it is left lrss than 30 sec to expiried time, it will refresh the session
If an error occurs it will response to the client with error status and return the error
*/
func Get(app *application.Application, w http.ResponseWriter, r *http.Request) (*Session, error) {
	session := &Session{notloggedin, nil}
	cook, err := r.Cookie(SESSION_TOKEN)
	if err != nil && err != http.ErrNoCookie {
		return nil, fmt.Errorf("getting cookie failed: %s, url: %s", err, r.URL)
	}
	if err == http.ErrNoCookie || cook.Value == "" {
		return session, nil // session status = notloggedin
	}

	// there is a sessionToken
	sessionToken := cook.Value

	user, err := app.ForumData.GetUserByUUID(sessionToken)
	if err != nil {
		if err == model.ErrNoRecord {
			return session, nil
		}
		return nil, fmt.Errorf("getting a user by uuid failed: %w", err)
	}
	session.User = user

	if session.isExpired() {
		// delete the session & return expiried status
		session.User = nil
		err := app.ForumData.DeleteUsersSession(user.ID)
		if err != nil {
			return nil, fmt.Errorf("deleting the expired session failed: %w", err)
		}

		http.SetCookie(w, &http.Cookie{
			Name:    SESSION_TOKEN,
			Value:   "",
			Expires: time.Now(),
		})
		session.loginStatus = experied
		return session, nil
	}

	if session.timeToExpired() < TIME_BEFORE_AFTER_REFRESH*time.Second {
		// refresh the session
		newSessionToken, expiresAt, err := New(app, w, user.ID)
		if err != nil {
			return nil, fmt.Errorf("session creating failed: %w", err)
		}

		session.User.Uuid = newSessionToken.String()
		session.User.ExpirySession = sql.NullTime{Time: expiresAt, Valid: true}
	}

	// user was found and their time was not expired or was renewed:
	session.loginStatus = loggedin
	return session, nil
}

func New(app *application.Application, w http.ResponseWriter, id int) (uuid.UUID, time.Time, error) {
	expiresAt := time.Now().Add(EXP_SESSION)
	newSessionToken, err := uuid.NewV4()
	if err != nil {
		return newSessionToken, expiresAt, fmt.Errorf("UUID creating failed: %w", err)
	}

	err = app.ForumData.AddUsersSession(id, newSessionToken.String(), expiresAt)
	if err != nil {
		return newSessionToken, expiresAt, fmt.Errorf("adding session failed: %w", err)
	}

	app.InfoLog.Printf("session tocken %s is added for the user ID %d", newSessionToken.String(), id)

	http.SetCookie(w, &http.Cookie{
		Name:    SESSION_TOKEN,
		Value:   newSessionToken.String(),
		Expires: expiresAt,
	})
	return newSessionToken, expiresAt, nil
}
