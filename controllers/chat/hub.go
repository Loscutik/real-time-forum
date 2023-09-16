package chat

// Hub maintains the set of active clients and broadcasts messages to the clients.
type Hub struct {
	// Registered clients.
	clients map[int]*Client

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
		clients:    make(map[int]*Client),
		register:   make(chan *Client),
		unregister: make(chan *Client),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client.user.ID] = client
		case client := <-h.unregister:
			if _, ok := h.clients[client.user.ID]; ok {
				delete(h.clients, client.user.ID)
				close(client.receivedMessages)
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

func (h *Hub) GetClient(userID int) (*Client, bool) {
	client, ok := h.clients[userID]
	return client, ok
}

func (h *Hub) CheckID(userID int) bool {
	_, ok := h.clients[userID]
	return ok
}
