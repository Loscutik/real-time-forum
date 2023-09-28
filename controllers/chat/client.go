package chat

import (
	"fmt"

	"forum/model"

	"github.com/gorilla/websocket"
)

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	User *model.User

	// The websocket connection.
	Conn *websocket.Conn
	// Buffered channel of received messages.
	ReceivedMessages chan []byte

	clientRegistered chan struct{}
	//OnlineUsers      chan  MapID

	OpenedChatWith struct {
		ChatID     int
		ChatName   string
		UserClient *Client
	}
}

func NewClient(user *model.User, conn *websocket.Conn, hub *Hub) *Client {
	var shortUser *model.User
	if user != nil {
		shortUser = &model.User{ID: user.ID, Name: user.Name}
	}
	client := &Client{
		User:             shortUser,
		Conn:             conn,
		ReceivedMessages: make(chan []byte, 256),
		clientRegistered: make(chan struct{}),
		//OnlineUsers:      make(chan  MapID),
	}
	client.RegisterToHub(hub)

	// Wait for client registration to complete
	<-client.clientRegistered
	return client
}

// RegisterToHub registers the client to its hub
func (c *Client) RegisterToHub(hub *Hub) {
	hub.register <- c
}

// UnRegisterToHub removes the client from its hub
func (c *Client) UnRegisterFromHub(hub *Hub) {
	hub.unregister <- c
}

func (c *Client) WriteMessage(message []byte) {
	c.ReceivedMessages <- message
}

func (c *Client) String() string {
	return fmt.Sprintf("client %p : User: '%s' | connection: %p | channel: %p", c, c.User, c.Conn, c.RegisterToHub)
}
