export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.DOMElements.chatInput.addEventListener("input", this.checkIfValidMessage);
        this.scrollToChatBottom();
    }

    hide() {
        this.DOMElements.chatContainer.style.display = "none";
        this.DOMElements.chatInput.removeEventListener("input", this.checkIfValidMessage);
    }

    scrollToChatBottom = () => {
        this.DOMElements.chatMessagesWrapper.scrollTop = this.DOMElements.chatMessagesWrapper.scrollHeight;
    }

    setChatUsername = (username) => {
        this.DOMElements.chatTitle.textContent = "Chat with " + username;
    }

    checkIfValidMessage = (event) => {
        console.log(event.target.value);
        if (event.target.value.trim() !== "") {
            this.DOMElements.sendMessageButton.classList.add("sendMessageBtnActive");
        } else {
            this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");
        }
    }
}