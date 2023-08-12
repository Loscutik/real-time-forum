package chat

func NewHub() *Hub {
	return &Hub{
		clientToHub: make(chan []byte),
		register:    make(chan *ChatClient),
		unregister:  make(chan *ChatClient),
		clients:     make(map[*ChatClient]bool),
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
