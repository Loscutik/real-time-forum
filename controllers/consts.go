package controllers

import (
	"errors"

	"forum/model"
)

const EXP_SESSION = 86400

// form fields
const (
	F_NAME         = "name"
	F_PASSWORD     = "password"
	F_EMAIL        = "email"
	F_CONTENT      = "text"
	F_IMAGES       = "images"
	F_AUTHORID     = "authorID"
	F_THEME        = "title"
	F_CATEGORIESID = "categoriesID"
	F_LIKEBY       = "likedby"
	F_DISLIKEBY    = "dislikedby"
)

const POST_PREVIEW_LENGTH = 450

const POSTS_ON_POSTSVIEW = 10

const USER_IMAGES_DIR = "./images"

const (
	MaxFileUploadSize = 20 << 20               // 20MB
	MaxUploadSize     = 10 * MaxFileUploadSize // 10 files by 20MB
)

const (
	CurrentSession             = "currentSession"
	FullPostAndCommentsRequest = "fullPostAndCommentsRequest"
	FullPostAndCommentsReply   = "fullPostAndCommentsReply"
	LoginRequest               = "loginRequest"
	LoginReply                 = "loginReply"
	LogoutRequest              = "logoutRequest"
	LogoutReply                = "logoutReply"
	RegisterRequest            = "registerRequest"
	RegisterReply              = "registerReply"
	NewPostRequest             = "newPostRequest"
	NewPostReply               = "newPostReply"
	PostsPortionRequest        = "PostsPortionRequest"
	PostsPortionReply          = "PostsPortionReply"
	NewCommentRequest          = "newCommentRequest"
	NewCommentReply            = "newCommentReply"

	/*
		6) onlineUsers (Server to client) (needed together with 3) allPosts)
		9) newComment (Client to server) (Not sure if it needs a reply too, probably yes at least to be validated server side)
		10) chatHistoryRequest (Client to server, to see past sent messages)
		11) chatHistoryReply (Server to client)
		12) outgoingMessage (Client to server)
		13) incomingMessage (Server to client)
	*/
)

var ErrNoPost = errors.New("could not find post") // TODO Naming:  perhaps ErrMissedPost would be better

type likesStorage struct {
	Post, Comment string
}

var defaultLikesStorage = &likesStorage{model.POSTS_LIKES, model.COMMENTS_LIKES}
