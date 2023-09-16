package chat

import (
	"forum/model"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	user *model.User

	// The websocket connection.
	Conn *websocket.Conn
	// Buffered channel of received messages.
	receivedMessages chan []byte
}

func NewClient(user *model.User, conn *websocket.Conn, hub *Hub) *Client {
	client := &Client{user: user, Conn: conn, receivedMessages: make(chan []byte, 256)}
	client.RegisterToHub(hub)
	return client
}

// RegisterToHub registers the client to its hub
func (c *Client) RegisterToHub(hub *Hub) {
	hub.register <- c
}

// RegisterToHub registers the client to its hub
func (c *Client) UnRegisterFromHub(hub *Hub) {
	hub.unregister <- c
}
