import { throttleAndDebounce } from "./helpers.js";
import { STRINGS } from "./ConstantStrings.js";

//TODO: Restructure, add comments

export default class ChatView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.debouncedHandleScroll = throttleAndDebounce(this.handleScroll.bind(this), 300);
        
        this.webSocketManager.on("sendMessageToOpendChatReply", this.handleSentMessageServerResponse);
        this.webSocketManager.on("chatPortionReply", this.handleChatPortionReply)

        this.topMessageID = 0;
        this.chatRecipientOnline = true;
        this.pendingSentMessageData = {};
        this.currentSessionUserData = {};
        this.currentChatRecipientData = {};
    }

    show() {
        this.DOMElements.chatContainer.style.display = "flex";
        this.resetChatInput();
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
        this.DOMElements.chatMessages.scrollTop = this.DOMElements.chatMessages.scrollHeight;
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
        if (payload.result !== STRINGS.SUCCESS) {
            console.log("Error: Could not send message")
            return
        }

        this.DOMElements.chatInput.value = "";
        this.DOMElements.chatInput.placeholder = "";
        this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");
        this.DOMElements.zeroMessagesText.style.display = "none";

        const userClass = "currentUser";
        const username = "You";
        const messageDate = this.formatDateToLocalString(this.pendingSentMessageData.date);
        const messageContent = this.pendingSentMessageData.messageContent;
        this.addMessageToDOM(userClass, username, messageDate, messageContent, true);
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

    addMessageToDOM = (userClass, username, messageDate, messageContent, addToEnd = false) => {
        const messageHTML = this.generateMessageHTML(userClass, username, messageDate, messageContent);
        let direction;
        if (!addToEnd) {
            direction = "afterbegin";
        } else {
            direction = "beforeend";
        };
        this.DOMElements.chatMessages.insertAdjacentHTML(direction, messageHTML);
    }

    handleChatRecipientOnline = () => {
        //Do nothing if chat recipient has been online since last online users update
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

    resetChatInput = () => {
        this.DOMElements.chatInput.value = "";
        this.DOMElements.chatInput.placeholder = "Type message";
        this.DOMElements.sendMessageButton.classList.remove("sendMessageBtnActive");
    }

    updateCurrentUserData = (userData) => {
        this.currentSessionUserData = userData;
    }

    initializeChat = (recipientUserID, recipientUsername, messages) => {
        this.setChatUsername(recipientUsername);
        this.storeCurrentChatRecipientData(recipientUserID, recipientUsername);
        this.DOMElements.chatMessages.innerHTML = "";
        if (!messages) {
            this.DOMElements.zeroMessagesText.style.display = "block";
            return
        }
        this.DOMElements.zeroMessagesText.style.display = "none";

        for (let i = 0; i < messages.length; i++) {
            this.parsePreviousMessagesData(messages[i]);
            if (messages.length >= 10 && i === messages.length - 1) {
                this.topMessageID = messages[i].id;
            }
        }

        this.scrollToChatBottom();

        if (messages.length >= 10) {
            this.addScrollListening();
        };
    }

    addScrollListening = () => {
        this.addLoadingSpinner();
        this.DOMElements.chatMessages.addEventListener("scroll", this.debouncedHandleScroll);
    }

    removeScrollListening = () => {
        this.DOMElements.chatMessages.removeEventListener("scroll", this.debouncedHandleScroll);
    }

    parsePreviousMessagesData = (message) => {
        let userClass;
        let username;
        if (String(message.author.id) === this.currentSessionUserData.userID) {
            userClass = "currentUser";
            username = "You";
        } else if (String(message.author.id) === this.currentChatRecipientData.userID) {
            userClass = "otherUser";
            username = message.author.name;
        } else {
            console.log("Invalid chat message received");
            return
        };
        const messageDate = this.formatDateToLocalString(new Date(message.dateCreate));
        const messageContent = message.content;
        this.addMessageToDOM(userClass, username, messageDate, messageContent);
    }

    storeCurrentChatRecipientData = (recipientUserID, recipientUsername) => {
        this.currentChatRecipientData = {
            userID: recipientUserID,
            recipientUsername: recipientUsername
        };
    }

    handleReceivingNewMessage = (payload) => {
        this.DOMElements.zeroMessagesText.style.display = "none";
        const userClass = "otherUser";
        const username = payload.data.author.name;
        const messageDate = this.formatDateToLocalString(new Date(payload.data.date));
        const messageContent = payload.data.messageContent;
        this.addMessageToDOM(userClass, username, messageDate, messageContent, true);
        this.scrollToChatBottom();
    }

    addLoadingSpinner = () => {
        const spinnerHTML = `
        <div id="chatLoadingSpinner" class="d-flex justify-content-center mb-2">
            <div class="spinner-border text-primary" role="status"></div>
        </div>`
        this.DOMElements.chatMessages.insertAdjacentHTML("afterbegin", spinnerHTML);
    }

    removeLoadingSpinner = () => {
        const loadingSpinner = document.getElementById("chatLoadingSpinner");
        loadingSpinner.classList.remove("d-flex");
        loadingSpinner.style.display = "none";
    }

    handleScroll = () => {
        const offset = 200;
        if (this.DOMElements.chatMessages.scrollTop <= offset) {
            this.webSocketManager.sendChatPortionRequest(this.topMessageID);
        }
    }

    // Version 1: Normal (bad) browser scrolling
    handleChatPortionReply = (payload) => {
        console.log("Scroll height bfr: ", this.DOMElements.chatMessages.scrollHeight);
        console.log("Client height bfr: ", this.DOMElements.chatMessages.clientHeight);
        console.log("Scrolltop bfr: ", this.DOMElements.chatMessages.scrollTop);
        const spinnerHeight = document.getElementById("chatLoadingSpinner").offsetHeight;
        console.log("Spinner height: ", spinnerHeight);
        const currentScrollTopFromBottom = this.DOMElements.chatMessages.scrollHeight - this.DOMElements.chatMessages.scrollTop;
        this.removeLoadingSpinner();
        console.log("Current from bottom: ", currentScrollTopFromBottom);
        const messages = payload.data.message;
        for (let i = 0; i < messages.length; i++) {
            this.parsePreviousMessagesData(messages[i]);
            if (i === messages.length - 1) {
                this.topMessageID = messages[i].id;
            }
        }

        if (messages.length < 10) {
            this.removeScrollListening();
        } else {
            this.addLoadingSpinner();
        }

        let newScrollTop = this.DOMElements.chatMessages.scrollHeight - currentScrollTopFromBottom;
        console.log("Scroll height aft: ", this.DOMElements.chatMessages.scrollHeight);
        console.log("Client height aft: ", this.DOMElements.chatMessages.clientHeight);
        console.log("New scrolltop: ", newScrollTop);

        this.DOMElements.chatMessages.scrollTo({ top: newScrollTop, behavior: "instant" });
    }

    // Version 2: Delay in showing new messages to wait for momentum fade
    // handleChatPortionReply = (payload) => {
    //     setTimeout(() => {
    //         console.log("Scroll height bfr: ", this.DOMElements.chatMessages.scrollHeight);
    //         console.log("Client height bfr: ", this.DOMElements.chatMessages.clientHeight);
    //         console.log("Scrolltop bfr: ", this.DOMElements.chatMessages.scrollTop);
    //         const spinnerHeight = document.getElementById("chatLoadingSpinner").offsetHeight;
    //         console.log("Spinner height: ", spinnerHeight);
    //         const currentScrollTopFromBottom = this.DOMElements.chatMessages.scrollHeight - this.DOMElements.chatMessages.scrollTop;
    //         this.removeLoadingSpinner();
    //         console.log("Current from bottom: ", currentScrollTopFromBottom);
    //         const messages = payload.data.message;
    //         for (let i = 0; i < messages.length; i++) {
    //             this.parsePreviousMessagesData(messages[i]);
    //             if (i === messages.length - 1) {
    //                 this.topMessageID = messages[i].id;
    //             }
    //         }
    
    //         if (messages.length < 10) {
    //             this.removeScrollListening();
    //         } else {
    //             this.addLoadingSpinner();
    //         }
    
    //         let newScrollTop = this.DOMElements.chatMessages.scrollHeight - currentScrollTopFromBottom;
    //         console.log("Scroll height aft: ", this.DOMElements.chatMessages.scrollHeight);
    //         console.log("Client height aft: ", this.DOMElements.chatMessages.clientHeight);
    //         console.log("New scrolltop: ", newScrollTop);
    
    //         this.DOMElements.chatMessages.scrollTo({ top: newScrollTop, behavior: "instant" });
    //     }, 600)
    // }

    // Version 3: Disabling scrolling for a moment to stop momentum. Also hides scrollbar so not very good I think
    // handleChatPortionReply = (payload) => {
    //     this.DOMElements.chatMessages.style.overflowY = "hidden";
    //     console.log("Scroll height bfr: ", this.DOMElements.chatMessages.scrollHeight);
    //     console.log("Client height bfr: ", this.DOMElements.chatMessages.clientHeight);
    //     console.log("Scrolltop bfr: ", this.DOMElements.chatMessages.scrollTop);
    //     const spinnerHeight = document.getElementById("chatLoadingSpinner").offsetHeight;
    //     console.log("Spinner height: ", spinnerHeight);
    //     const currentScrollTopFromBottom = this.DOMElements.chatMessages.scrollHeight - this.DOMElements.chatMessages.scrollTop;
    //     this.removeLoadingSpinner();
    //     console.log("Current from bottom: ", currentScrollTopFromBottom);
    //     const messages = payload.data.message;
    //     for (let i = 0; i < messages.length; i++) {
    //         this.parsePreviousMessagesData(messages[i]);
    //         if (i === messages.length - 1) {
    //             this.topMessageID = messages[i].id;
    //         }
    //     }

    //     if (messages.length < 10) {
    //         this.removeScrollListening();
    //     } else {
    //         this.addLoadingSpinner();
    //     }

    //     let newScrollTop = this.DOMElements.chatMessages.scrollHeight - currentScrollTopFromBottom;
    //     console.log("Scroll height aft: ", this.DOMElements.chatMessages.scrollHeight);
    //     console.log("Client height aft: ", this.DOMElements.chatMessages.clientHeight);
    //     console.log("New scrolltop: ", newScrollTop);

    //     this.DOMElements.chatMessages.scrollTo({ top: newScrollTop, behavior: "instant" });

    //     setTimeout(() => {
    //         this.DOMElements.chatMessages.style.overflowY = "auto";
    //     }, 50);
    // }
}