export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.scrollToChatBottom();
    }

    hide() {
        this.DOMElements.chatContainer.style.display = "none";
    }

    scrollToChatBottom = () => {
        this.DOMElements.chatMessagesWrapper.scrollTop = this.DOMElements.chatMessagesWrapper.scrollHeight;
    }

    setChatUsername = (username) => {
        this.DOMElements.chatTitle.textContent = "Chat with " + username;
    }
}