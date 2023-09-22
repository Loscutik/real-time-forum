package chat

import "fmt"

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered Clients.
	Clients map[*Client]bool

	// Inbound messages from a client.
	messageForAll chan []byte

	// register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client

	clientRegistered chan struct{}
}

func NewHub() *Hub {
	return &Hub{
		messageForAll:    make(chan []byte),
		Clients:          make(map[*Client]bool),
		register:         make(chan *Client),
		unregister:       make(chan *Client),
		clientRegistered: make(chan struct{}),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.Clients[client] = true
			h.clientRegistered <- struct{}{}
		case client := <-h.unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.ReceivedMessages)
			}
		case message := <-h.messageForAll:
			for client := range h.Clients {
				fmt.Printf("hub is going to send '%s' to client '%p' of user '%s'\n", message, client, client.User)
				select {
				case client.ReceivedMessages <- message:
				default:
					close(client.ReceivedMessages)
					delete(h.Clients, client)
				}
			}
		}
	}
}

func (h *Hub) IsUserOnline(userID int) bool {
	for client := range h.Clients {
		if client.User.ID == userID {
			return true
		}
	}
	return false
}

func (h *Hub) GetUsersClient(userID int) (*Client, bool) {
	for client := range h.Clients {
		if client.User.ID == userID {
			return client, true
		}
	}
	return nil, false
}

func (h *Hub) IsThereClient(client *Client) bool {
	_, ok := h.Clients[client]
	return ok
}

func (h *Hub) SendMessageToAllClients(message []byte) {
	h.messageForAll <- message
}

func (h *Hub)WaitForClientRegistration(){
	<-h.clientRegistered
}