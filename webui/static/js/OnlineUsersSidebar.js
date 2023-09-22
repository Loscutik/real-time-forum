export default class OnlineUsersSidebar {
    constructor(DOMElements, switchChildView, webSocketManager, chatView) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.chatView = chatView;
        
        this.webSocketManager.on("onlineUsersReply", this.handleOnlineUsersReceived);

        this.currentSessionUserData = {};
        this.currentChatRecipientData = {};
    }

    initalize() {
        this.DOMElements.onlineUsersList.addEventListener("click", this.handleOnlineUserClick);
        this.adjustSidebarPosition();
    }

    uninitalize() {
        this.DOMElements.onlineUsersList.removeEventListener("click", this.handleOnlineUserClick);
    }

    getUsernameByID = (userID) => {
        const usernameEl = document.querySelector(`.onlineUser[data-id="${userID}"]`);
        return usernameEl.getAttribute("data-username")
    }

    handleOnlineUserClick = (event) => {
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

    handleOpeningChat = (recipientUserID, recipientUsername) => {
        this.resetNotificationsBubble(recipientUsername);
        this.makePreviousChatUsernameClickable();
        this.storeCurrentChatRecipientData(recipientUserID, recipientUsername);
        this.makeCurrentChatUsernameUnclickable();
    }

    resetNotificationsBubble = (username) => {
        const usernameEl = document.querySelector(`.onlineUser[data-username="${username}"]`);
        const notificationBubbleEl = usernameEl.querySelector(".newMsgNotificationBubble");
        notificationBubbleEl.textContent = "0";
        notificationBubbleEl.style.display = "none";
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

    adjustSidebarPosition = () => {
        const navbarHeight = this.DOMElements.navBar.offsetHeight;
        const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
        onlineUsersWrapper.style.top = navbarHeight + 40 + 'px';
    }

    handleOnlineUsersReceived = async (payload) => {
        if (payload.result !== "success") {
            return
        }

        this.clearOnlineUsersList();

        const hasOnlineUsers = await this.updateOnlineUsersList(payload.data);

        if (!hasOnlineUsers) {
            this.showNoOnlineUsersText();
        }

        if (this.currentChatRecipientData.username) {    
            this.handleUpdatedUsersAndChatState(payload.data);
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

    clearOnlineUsersList = () => {
        this.DOMElements.onlineUsersList.innerHTML = "";
    }

    handleUpdatedUsersAndChatState = (usersData) => {
        console.log("Current recipient: ", this.currentChatRecipientData.username);
        console.log("usersData: ", usersData);
        if (usersData.some((usersData) => usersData.name === this.currentChatRecipientData.username)) {
            console.log("Here 1");
            this.makeCurrentChatUsernameUnclickable();
            this.chatView.handleChatRecipientOnline();
        } else {
            console.log("Here 2");
            this.chatView.handleChatRecipientGoneOffline(this.currentChatRecipientData.username);
        }
    }

    updateOnlineUsersList = async (usersData) => {
        if (usersData === null) {
            console.log("There was no online users data (null)")
            return false
        }
        
        //Show online users list only when current username has been set to avoid showing them in the list
        if (!(await this.confirmCurrentUsernameSet())) {
            return false
        };

        let hasOnlineUsers = false;
        usersData.forEach((userData) => {
            if (userData.name === this.currentSessionUserData.username) {
                return
            }
            this.addOnlineUserToDOM(userData);
            hasOnlineUsers = true;
        });
        return hasOnlineUsers;
    }

    showNoOnlineUsersText = () => {
        const noUsersHTML = `<div id="nooneOnlineText">No users online</div>`
        this.DOMElements.onlineUsersList.innerHTML += noUsersHTML;
    }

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
        this.DOMElements.onlineUsersList.innerHTML += userHTML;
    }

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
}