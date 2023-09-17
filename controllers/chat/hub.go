package chat

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered Clients.
	Clients map[*Client]bool

	// Inbound messages from the clients.
	// clientToHub chan []byte

	// register requests from the clients.
	register chan *Client

	// Unregister requests from clients.
	unregister chan *Client
}

func NewHub() *Hub {
	return &Hub{
		// clientToHub: make(chan []byte),
		Clients:    make(map[*Client]bool),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.Clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.Clients[client]; ok {
				delete(h.Clients, client)
				close(client.ReceivedMessages)
			}
			// case message := <-h.clientToHub:
			// 	for client := range h.clients {
			// 		select {
			// 		case client.HubToClient <- message:
			// 		default:
			// 			close(client.HubToClient)
			// 			delete(h.clients, client)
			// 		}
			// 	}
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
