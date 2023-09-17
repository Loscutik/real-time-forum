package controllers

import (
	"fmt"

	"forum/application"
	"forum/controllers/chat"
	"forum/model"
	"forum/wsmodel"
	"forum/wsmodel/parse"
)

func createPostsPreview(posts []*model.Post) {
	for _, post := range posts {
		if len(post.Message.Content) < POST_PREVIEW_LENGTH {
			continue
		}
		for i := POST_PREVIEW_LENGTH - 10; i < len(post.Message.Content); i++ { // find first space after 440 char
			if string(post.Message.Content[i]) == " " {
				post.Message.Content = post.Message.Content[0:i] + "..."
				break
			}
		}
	}
}

func replyFullPostAndComments(app *application.Application, currentClient *chat.Client, message wsmodel.Message) error {
	err := checkLoggedStatus(app, currentClient, message)
	if err != nil {
		return err
	}

	postId, err := parse.PayloadToInt(message.Payload)
	if err != nil {
		return errHelper(app, currentClient, fmt.Sprintf("Invalid postID '%s'", message.Payload), err)
	}

	post, err := getPost(app, currentClient, postId, message) // TODO should it close the connection if a post with the given ID wasn't found?
	if err != nil {
		return err
	}

	err = sendReply(app, currentClient, message, post)
	if err != nil {
		return err
	}

	app.InfoLog.Printf("Post is sent. id: '%d'", post.ID)
	return nil
}
