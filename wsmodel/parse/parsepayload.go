package parse

import (
	"encoding/json"

	"forum/wsmodel"
)

func PayloadToInt(payload json.RawMessage) (int, error) {
	var number int
	err := json.Unmarshal(payload, &number)
	if err != nil {
		return 0, err
	}

	return number, nil
}

func PayloadToUserCredential(payload json.RawMessage) (wsmodel.UserCredentials, error) {
	var uC wsmodel.UserCredentials
	err := json.Unmarshal(payload, &uC)
	return uC, err
}

func PayloadToPost(payload json.RawMessage) (wsmodel.Post, error) {
	var post wsmodel.Post
	err := json.Unmarshal(payload, &post)
	return post, err
}

func PayloadToPostPortions(payload json.RawMessage) (wsmodel.PostPortions, error) {
	var portion wsmodel.PostPortions
	err := json.Unmarshal(payload, &portion)
	return portion, err
}
