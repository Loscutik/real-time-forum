export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.DOMElements.chatInput.addEventListener("input", this.activateSendBtnIfValidMsg);
        this.DOMElements.chatMessageForm.addEventListener("submit", this.handleNewMessageSubmit);

        this.scrollToChatBottom();
    }

    hide() {
        this.DOMElements.chatContainer.style.display = "none";
        this.DOMElements.chatInput.removeEventListener("input", this.activateSendBtnIfValidMsg);
        this.DOMElements.chatMessageForm.removeEventListener("submit", this.handleNewMessageSubmit);
    }

    scrollToChatBottom = () => {
        this.DOMElements.chatMessagesWrapper.scrollTop = this.DOMElements.chatMessagesWrapper.scrollHeight;
    }

    setChatUsername = (username) => {
        this.DOMElements.chatTitle.textContent = "Chat with " + username;
    }

    activateSendBtnIfValidMsg = (event) => {
        if (this.validChatMessageWritten()) {
            this.DOMElements.sendMessageButton.classList.add("sendMessageBtnActive");
        } else {
            this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");
        }
    }

    validChatMessageWritten = () => {
        if (this.DOMElements.chatInput.value.trim() !== "") {
            return true
        } 
        return false
    }

    handleNewMessageSubmit = (event) => {
        event.preventDefault();

        if (this.validChatMessageWritten()) {
            console.log("Submit message!")
        }
    }
}