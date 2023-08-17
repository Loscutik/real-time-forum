package controllers

import (
	"fmt"
	"net/http"
	"strconv"

	"forum/application"
	"forum/errors"
	"forum/model"
	"forum/route/middleware/acl"
)

// Home/Index page handler/controller

func Index(app *application.Application) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const (
			AUTHOR    = "author"
			LIKEBY    = "likedby"
			DISLIKEBY = "dislikedby"
		)

		var err error
		var posts []*model.Post
		var categories []*model.Category
		viewVars:= make( map[string]any,5)

		if r.URL.Path != "/" {
			errors.NotFound(app, w, r)
			return
		}

		// Start checking for session and get the user
		var user *model.User
		var userID int
		viewVars["Authenticated"] = false 
		if r.Context().Value(acl.UserKey) != nil {
			if user = r.Context().Value(acl.UserKey).(*model.User); user != nil {
				viewVars["Authenticated"] = true 
				viewVars["User"] = user
				userID = user.ID
			}
		}
		// get all categories that have posts
		allCategories, err := app.ForumData.GetCategories()
		if err != nil {
			errors.ServerError(app, w, r, "getting data (set of categories) from DB failed", err)
			return
		}
		viewVars["AllCategories"] = allCategories
		viewVars["CurrentCategory"] = "All"
		
		// get category filters
		uQ := r.URL.Query()
		var categoryID []int
		if len(uQ[F_CATEGORIESID]) > 0 {
			currentCategory := []string{}
			for _, c := range uQ[F_CATEGORIESID] {
				id, err := strconv.Atoi(c)
				if err != nil || id <= 0 || id > len(categories) {
					errors.ClientError(app, w, r, http.StatusBadRequest, fmt.Sprintf("wrong category id in the filter request: %s, err: %s", c, err))
					return
				}

				categoryID = append(categoryID, id)
				currentCategory = append(currentCategory, pickCategory(allCategories, id).Name)
			}
			viewVars["CurrentCategory"] = currentCategory
		}

		filter := &model.Filter{
			AuthorID:         0,
			CategoryID:       categoryID,
			LikedByUserID:    0,
			DisLikedByUserID: 0,
		}
		
		// get author's filters
		if user != nil {
			if uQ.Get(AUTHOR) != "" {
				filter.AuthorID = userID
			}
			if uQ.Get(LIKEBY) != "" {
				filter.LikedByUserID = userID
			}
			if uQ.Get(DISLIKEBY) != "" {
				filter.DisLikedByUserID = userID
			}
			
		}
		
		if posts, err = app.ForumData.GetPosts(filter, userID); err != nil {
			errors.ServerError(app, w, r, "getting data from DB failed", err)
			return
		}
		
		// shorten the longer posts so only preview would be seen on main page
		for _, post := range posts {
			if len(post.Message.Content) < 450 {
				continue
			}
			for i := 440; i < len(post.Message.Content); i++ { // find first space after 440 char
				if string(post.Message.Content[i]) == " " {
					post.Message.Content = post.Message.Content[0:i] + "..."
					break
				}
			}
		}
		
		// set the data to the view
		viewVars["Posts"] = posts

		// render the view
		if err = app.View.Execute(w,viewVars); err != nil {
			errors.ServerError(app, w, r, "tamplate executing faild", err)
			return
		}
	}
}

func pickCategory(categories []*model.Category, id int) *model.Category {
	for _, category := range categories {
		if category.ID == id {
			return category
		}
	}
	return nil
}
