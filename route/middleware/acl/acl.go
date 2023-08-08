package acl

import (
	"context"
	"fmt"
	"net/http"

	"forum/application"
	"forum/errors"
	"forum/logger"
	"forum/session"
)

type key string

const UserKey key = "user"

// DisallowAuth does not allow authenticated users to access the page
func DisallowAuth(app *application.Application) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if user := r.Context().Value(UserKey); user != nil {
				app.InfoLog.Printf("Unauthorized access for authenticated user")
				errors.NotFound(app, w, r)
				return
			}
			h.ServeHTTP(w, r)
		})
	}
}

// DisallowAnon does not allow anonymous users to access the page
func DisallowAnon(app *application.Application) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if user := r.Context().Value(UserKey); user == nil {
				app.InfoLog.Printf("Unauthorized access for anonymous user")
				errors.NotFound(app, w, r)
				return
			}
			h.ServeHTTP(w, r)
		})
	}
}

// Add user to the context if any
func AddUser(app *application.Application) func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			sess, err := session.Get(app, w, r)
			if err != nil {
				errors.ServerError(app, w, r, fmt.Sprintf("func %s failed ", logger.GetCurrentFuncName()), err)
				return
			}

			if !sess.IsLoggedin() {
				h.ServeHTTP(w, r)
				return
			}

			ctx := context.WithValue(r.Context(), UserKey, sess.User)
			h.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
