export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        
        this.webSocketManager.on("sendMessageToOpendChatReply", this.handleSentMessageServerResponse);

        this.chatRecipientOnline = true;
        this.pendingSentMessageData = {};
        this.currentSessionUserData = {};
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.DOMElements.chatInput.placeholder = "Type message";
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
            const dateObj = new Date();
            const isoDate = dateObj.toISOString();
            const message = this.DOMElements.chatInput.value;
            this.pendingSentMessageData = { date: dateObj, messageContent: message };
            this.webSocketManager.sendChatMessage(isoDate, message);
        }
    }

    handleSentMessageServerResponse = (payload) => {
        if (payload.result !== "success") {
            return
        }

        this.DOMElements.chatInput.value = "";
        this.DOMElements.chatInput.placeholder = "";
        this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");

        const userClass = "currentUser";
        const username = "You";
        const messageDate = this.formatDateToLocalString(this.pendingSentMessageData.date);
        const messageContent = this.pendingSentMessageData.messageContent;
        this.addMessageToDOM(userClass, username, messageDate, messageContent);
        this.scrollToChatBottom();
    }

    formatDateToLocalString = (dateData) => {
        const dateOptions = { day: '2-digit', month: '2-digit', year: '2-digit' };
        const formattedDate = dateData.toLocaleDateString("en-GB", dateOptions);

        const timeOptions = { hour: '2-digit', minute: '2-digit' };
        const formattedTime = dateData.toLocaleTimeString("en-GB", timeOptions);

        return `${formattedDate} ${formattedTime}`;
    }

    generateMessageHTML = (userClass, username, messageDate, messageContent) => {
        return `<div class="message ${userClass}">
                    <div class="message-info">${username} - ${messageDate}</div>
                    <div class="message-bubble">
                        <span class="message-content">${messageContent}</span>
                    </div>
                </div>`
    }

    addMessageToDOM = (userClass, username, messageDate, messageContent) => {
        const messageHTML = this.generateMessageHTML(userClass, username, messageDate, messageContent);
        this.DOMElements.chatMessagesWrapper.insertAdjacentHTML('beforeend', messageHTML);
    }

    handleChatRecipientOnline = () => {
        console.log("Hiir 3")
        //Do nothing if chat recipient has been online since last online users update
        if (this.chatRecipientOnline) {
            return
        }

        this.DOMElements.userOfflineOverlay.style.display = "none";
        window.removeEventListener('resize', this.updateUserOfflineOverlayPosition);
        this.chatRecipientOnline = true;
    }

    handleChatRecipientGoneOffline = (chatRecipientUsername) => {
        console.log("Hiir");
        this.DOMElements.userOfflineMessage.innerHTML = `${chatRecipientUsername} has gone offline<br>You can continue messaging when they are back`
        this.DOMElements.userOfflineOverlay.style.display = "block";
        console.log("Hiir2");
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

    updateCurrentUserData = (userData) => {
        this.currentSessionUserData = userData;
    }

    handleReceivingNewMessage = (payload) => {
        const userClass = "otherUser";
        const username = payload.data.author.name;
        const messageDate = this.formatDateToLocalString(new Date(payload.data.date));
        const messageContent = payload.data.messageText;
        this.addMessageToDOM(userClass, username, messageDate, messageContent);
        this.scrollToChatBottom();
    }
}