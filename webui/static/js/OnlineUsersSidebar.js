import { STRINGS } from "./ConstantStrings.js";

export default class OnlineUsersSidebar {
    constructor(DOMElements, switchChildView, webSocketManager, chatView) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.chatView = chatView;
        
        this.webSocketManager.on("onlineUsers", this.handleOnlineUsersListReceived);
        this.webSocketManager.on("newOnlineUser", this.handleNewOnlineUserReceived);
        this.webSocketManager.on("offlineUser", this.handleOfflineUserReceived);

        this.currentSessionUserData = {};
        this.currentChatRecipientData = {};
        this.onlineUsersArray = [];
    }

    initalize() {
        this.DOMElements.onlineUsersList.addEventListener("click", this.handleOnlineUserClick);
        this.adjustSidebarPosition();
    }

    uninitalize() {
        this.DOMElements.onlineUsersList.removeEventListener("click", this.handleOnlineUserClick);
    }

    // ---------------------------- ON INITALIZATION --------------------------

    //To keep the sidebar on position when scrolling
    adjustSidebarPosition = () => {
        const navbarHeight = this.DOMElements.navBar.offsetHeight;
        const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
        onlineUsersWrapper.style.top = navbarHeight + 40 + 'px';
    }

    // ---------- FILL ONLINE USERS LIST AFTER LOGIN OR PAGE RELOAD -----------

    //Handles online users message received from server
    handleOnlineUsersListReceived = async (payload) => {
        if (payload.result !== STRINGS.SUCCESS) {
            console.log("Error: Could not get online users");
            return
        }

        this.clearOnlineUsersList();

        //Await once current username is set to check if there was other online users than the current one
        const hasOnlineUsers = await this.fillOnlineUsersList(payload.data);

        if (!hasOnlineUsers) {
            this.showNoOnlineUsersText();
        }

        //TODO: This here should be redundant
        //If there is a chat opened, check if the current chat recipient is still online
        if (this.currentChatRecipientData.username) {    
            this.handleUpdatedUsersAndChatState(payload.data);
        }
    }

    fillOnlineUsersList = async (usersData) => {
        if (usersData === null) {
            return false
        }
        
        //Show online users list only when current username has been set to avoid showing them in the list
        if (!(await this.confirmCurrentUsernameSet())) {
            return false
        };

        let hasOnlineUsers = false;

        //Add online users, except the current user to users list and an array. Set flag true if any online user exists
        usersData.forEach((userData) => {
            if (userData.name === this.currentSessionUserData.username) {
                return
            }
            this.addOnlineUserToDOM(userData);
            hasOnlineUsers = true;
        });

        return hasOnlineUsers;
    }

    clearOnlineUsersList = () => {
        this.DOMElements.onlineUsersList.innerHTML = "";
    }

    // ------------------------ CHANGE IN USERS LIST --------------------------

    handleNewOnlineUserReceived = (payload) => {
        //Pseudocode:
        // 1) Add user to array
        // 2) Sort the array
        // 3) Add to DOM to appropriate position
        // 4) If it's current chat recipient:
        //      2.1) Make name unclickable
        //      2.2) this.chatView.handleChatRecipientOnline();
        console.log(payload)
    };

    handleOfflineUserReceived = (payload) => {
        //Pseducode:
        // 1) Remove from DOM
        // 2) If it was last online user, show noone online text
        // 3) If it was current chat recipient: this.chatView.handleChatRecipientGoneOffline
        console.log(payload)
    };

    //TODO: This func should become redundant
    //If current chat recipient is still online, make their name unclickable
    //Notify chat view if they are online or offline 
    handleUpdatedUsersAndChatState = (usersData) => {
        if (usersData.some((usersData) => usersData.name === this.currentChatRecipientData.username)) {
            this.makeCurrentChatUsernameUnclickable();
            this.chatView.handleChatRecipientOnline();
        } else {
            this.chatView.handleChatRecipientGoneOffline(this.currentChatRecipientData.username);
        }
    }

    // -------------------------- ADD/REMOVE USER -----------------------------

    generateOnlineUserHTML = (userData) => {
        return `
        <div class="onlineUser selectableUser ps-2 pb-1 d-inline-flex align-items-center" data-id=${userData.id} data-username=${userData.name}>
            <div class="greenCircle"></div>
            <span>${userData.name}</span>
            <div class="newMsgNotificationBubble">0</div>
        </div>`
    }

    addOnlineUserToDOM = (userData) => {
        const userHTML = this.generateOnlineUserHTML(userData);
        this.DOMElements.onlineUsersList.insertAdjacentHTML("beforeend", userHTML);
    }

    addOnlineUserToArray = (userData) => {
        //TODO: Add user to array
    }

    // -------------------------- CLICKING ON USERS ---------------------------

    handleOnlineUserClick = (event) => {
        //Get the user element closest to click
        const target = event.target.closest('.onlineUser');

        if (target) {
            const recipientUserID = target.dataset.id;
            const recipientUsername = target.dataset.username;

            //Do nothing if chat with this user is already open
            if (recipientUsername === this.currentChatRecipientData.username) {
                return
            }

            //Send open chat request if user doesn't have this chat already opened
            this.webSocketManager.sendOpenChatRequest(Number(recipientUserID));
        }
    }

    makePreviousChatUsernameClickable = () => {
        if (this.currentChatRecipientData.username === "") {
            return
        }

        const usernameEl = document.querySelector(`.onlineUser[data-username="${this.currentChatRecipientData.username}"]`);

        if (usernameEl !== null) {
            usernameEl.classList.add("selectableUser");
        }
    }

    makeCurrentChatUsernameUnclickable = () => {
        if (!this.currentChatRecipientData.username) {
            return
        }

        const usernameEl = document.querySelector(`.onlineUser[data-username="${this.currentChatRecipientData.username}"]`);

        if (usernameEl !== null) {
            usernameEl.classList.remove("selectableUser");
        }
    }

    // -------------------------- HANDLE OPENING CHAT -------------------------

    handleOpeningChat = (recipientUserID, recipientUsername) => {
        this.resetNotificationsBubble(recipientUsername);
        this.makePreviousChatUsernameClickable();
        this.storeCurrentChatRecipientData(recipientUserID, recipientUsername);
        this.makeCurrentChatUsernameUnclickable();
    }

    // ------------------------- NOTIFICATION BUBBLES -------------------------

    showAndIncreaseNotificationsBubble = (username) => {
        const usernameEl = document.querySelector(`.onlineUser[data-username="${username}"]`);
        const notificationBubbleEl = usernameEl.querySelector(".newMsgNotificationBubble");
        const currentNotificationsAmount = Number(notificationBubbleEl.textContent);
        notificationBubbleEl.textContent = currentNotificationsAmount + 1;
        notificationBubbleEl.style.display = "flex";
    }

    resetNotificationsBubble = (username) => {
        const usernameEl = document.querySelector(`.onlineUser[data-username="${username}"]`);
        const notificationBubbleEl = usernameEl.querySelector(".newMsgNotificationBubble");
        notificationBubbleEl.textContent = "0";
        notificationBubbleEl.style.display = "none";
    }

    // -------------- STORING CURRENT USER AND CHAT RECIPIENT DATA ------------

    updateCurrentUserData = (userData) => {
        this.currentSessionUserData = userData;
    }

    storeCurrentChatRecipientData = (userID, username) => {
        this.currentChatRecipientData = {
            userID: userID,
            username: username
        }
    }

    removeCurrentChatRecipientData = () => {
        this.currentChatRecipientData = {};
    }

    // ---------------------------- HELPER METHODS ----------------------------

    //After login, wait once the current session username is set, before updating the online users list (current user will be also included there)
    confirmCurrentUsernameSet = async () => {
        const MAX_ATTEMPTS = 10;
        const DELAY = 100;
        let attempts = 0;

        while (!this.currentSessionUserData.username && attempts < MAX_ATTEMPTS) {
            await new Promise(res => setTimeout(res, DELAY));
            attempts++;
        }

        if (!this.currentSessionUserData.username) {
            console.error("Current session username not set after maximum attempts.");
            return false
        }

        return true
    }

    //To notify user if no other users are online
    showNoOnlineUsersText = () => {
        const noUsersHTML = `<div id="nooneOnlineText">No users online</div>`
        this.DOMElements.onlineUsersList.insertAdjacentHTML("afterbegin", noUsersHTML);
    }
}