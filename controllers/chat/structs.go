package chat

import "github.com/gorilla/websocket"

// ChatClient is a middleman between the websocket connection and the hub.
type ChatClient struct {
	Hub *Hub

	// The websocket connection.
	Conn *websocket.Conn

	// Buffered channel of outbound messages.
	HubToClient chan []byte
}

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients.
	clients map[*ChatClient]bool

	// Inbound messages from the clients.
	clientToHub chan []byte

	// register requests from the clients.
	register chan *ChatClient

	// Unregister requests from clients.
	unregister chan *ChatClient
}
