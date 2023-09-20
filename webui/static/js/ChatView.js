export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;

        this.chatRecipientOnline = true;
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.DOMElements.chatInput.addEventListener("input", this.activateSendBtnIfValidMsg);
        this.DOMElements.chatMessageForm.addEventListener("submit", this.handleNewMessageSubmit);
        this.updateUserOfflineOverlayPosition();
        this.scrollToChatBottom();
        this.chatRecipientOnline = true;
    }

    hide() {
        this.DOMElements.chatContainer.style.display = "none";
        this.DOMElements.chatInput.removeEventListener("input", this.activateSendBtnIfValidMsg);
        this.DOMElements.chatMessageForm.removeEventListener("submit", this.handleNewMessageSubmit);
        window.removeEventListener('resize', this.updateUserOfflineOverlayPosition);
        this.DOMElements.userOfflineOverlay.style.display = "none";
    }

    scrollToChatBottom = () => {
        this.DOMElements.chatMessagesWrapper.scrollTop = this.DOMElements.chatMessagesWrapper.scrollHeight;
    }

    setChatUsername = (username) => {
        this.DOMElements.chatTitle.textContent = "Chat with " + username;
    }

    activateSendBtnIfValidMsg = (event) => {
        if (this.validChatMessageWritten() && this.chatRecipientOnline) {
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

        if (this.validChatMessageWritten() && this.chatRecipientOnline) {
            const date = new Date().toISOString();
            const message = this.DOMElements.chatInput.value;
            this.webSocketManager.sendChatMessage(date, message);
        }
    }

    handleChatRecipientOnline = () => {
        //If chat recipient has been online since last update do nothing
        if (this.chatRecipientOnline) {
            return
        }

        this.DOMElements.userOfflineOverlay.style.display = "none";
        window.removeEventListener('resize', this.updateUserOfflineOverlayPosition);
        this.chatRecipientOnline = true;
    }

    handleChatRecipientGoneOffline = (chatRecipientUsername) => {
        this.DOMElements.userOfflineMessage.innerHTML = `${chatRecipientUsername} has gone offline<br>You can continue messaging when they are back`
        this.DOMElements.userOfflineOverlay.style.display = "block";
        this.updateUserOfflineOverlayPosition();
        window.addEventListener('resize', this.updateUserOfflineOverlayPosition);
        this.chatRecipientOnline = false;
        this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");
    }

    updateUserOfflineOverlayPosition = () => {
        const chatMessagesPosition = this.DOMElements.chatMessagesWrapper.getBoundingClientRect();
        this.DOMElements.userOfflineOverlay.style.top = chatMessagesPosition.top + "px";
        this.DOMElements.userOfflineOverlay.style.left = chatMessagesPosition.left + "px";
        this.DOMElements.userOfflineOverlay.style.width = chatMessagesPosition.width + "px";
        this.DOMElements.userOfflineOverlay.style.height = chatMessagesPosition.height + "px";
    }
}