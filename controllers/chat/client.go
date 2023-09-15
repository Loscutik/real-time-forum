package chat

import (
	"forum/model"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	Hub *Hub

	user *model.User

	// The websocket connection.
	Conn *websocket.Conn
	// Buffered channel of received messages.
	receivedMessages chan []byte
}

// RegisterToHub registers the client to its hub
func (c *Client) RegisterToHub() {
	c.Hub.register <- c
}

// RegisterToHub registers the client to its hub
func (c *Client) UnRegisterFromHub() {
	c.Hub.unregister <- c
}

