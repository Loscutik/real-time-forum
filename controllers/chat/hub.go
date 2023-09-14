package chat

func NewHub() *Hub {
	return &Hub{
		clientToHub: make(chan []byte),
		register:    make(chan *Client),
		unregister:  make(chan *Client),
		clients:     make(map[*Client]bool),
	}
}

func (h *Hub) Run() {
	for {
		select {
		case client := <-h.register:
			h.clients[client] = true
		case client := <-h.unregister:
			if _, ok := h.clients[client]; ok {
				delete(h.clients, client)
				close(client.HubToClient)
			}
		case message := <-h.clientToHub:
			for client := range h.clients {
				select {
				case client.HubToClient <- message:
				default:
					close(client.HubToClient)
					delete(h.clients, client)
				}
			}
		}
	}
}

// RegisterToHub registers the client to its hub
func  (c *Client) RegisterToHub() {
	c.Hub.register <- c
}
// RegisterToHub registers the client to its hub
func  (c *Client) UnRegisterFromHub() {
	c.Hub.unregister <- c
}

func (c *Client) SendMessageToHub(message []byte) {
	c.Hub.clientToHub <- message
}
