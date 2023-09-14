package chat

import "github.com/gorilla/websocket"

// Client is a middleman between the websocket connection and the hub.
type Client struct {
	Hub *Hub

	// The websocket connection.
	Conn *websocket.Conn

	// Buffered channel of outbound messages.
	HubToClient chan []byte
}

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients.
	clients map[*Client]bool

	// Inbound messages from the clients.
	clientToHub chan []byte

	// register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}
