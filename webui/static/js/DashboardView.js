import PostsListView from "./PostsListView.js";
import FullPostView from "./FullPostView.js";
import ChatView from "./ChatView.js";

export default class DashboardView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;

        this.webSocketManager.on("fullPostAndCommentsReply", this.handleFullPostReceived);
        this.webSocketManager.on("newPostReply", this.handleNewPostReply);
        this.webSocketManager.on("onlineUsersReply", this.handleOnlineUsersReceived);
        this.webSocketManager.on("openChatReply", this.handleOpenChatReply);
        this.webSocketManager.on("inputChatMessage", this.handleIncomingChatMessage);

        this.childViews = {
            "postsList": new PostsListView(this.DOMElements, this.switchChildView, this.webSocketManager),
            "fullPost": new FullPostView(this.DOMElements, this.switchChildView, this.webSocketManager),
            "chat": new ChatView(this.DOMElements, this.switchChildView, this.webSocketManager)
        }

        this.viewStack = [];
        this.currentChildView = "";
        this.currentSessionUserData = {};
        this.currentChatRecipientData = {};
    }

    show() {
        this.DOMElements.navBar.style.display = "block";
        this.DOMElements.dashboardContainer.style.display = "block";
        this.DOMElements.forumTitle.addEventListener("click", this.updateAndNavitagateToPostsList);
        this.DOMElements.onlineUsersList.addEventListener("click", this.handleOnlineUserClick);
        this.DOMElements.logOutButton.addEventListener("click", this.handleLogOutClick);
        this.DOMElements.createNewPostModal.addEventListener("hidden.bs.modal", this.clearNewPostForm);
        this.DOMElements.createNewPostForm.addEventListener("submit", this.handleSubmittingNewPost);
        Array.from(this.DOMElements.arrowBackButtons).forEach((arrow) => arrow.addEventListener("click", this.switchToPreviousView));
        this.switchChildView("postsList");
        this.adjustSidebarPosition();
        this.childViews["postsList"].emptyPostsListAndGetTenNewestPosts();
    }

    hide() {
        this.DOMElements.navBar.style.display = "none";
        this.DOMElements.dashboardContainer.style.display = "none";
        this.DOMElements.forumTitle.removeEventListener("click", this.updateAndNavitagateToPostsList);
        this.DOMElements.onlineUsersList.removeEventListener("click", this.handleOnlineUserClick);
        this.DOMElements.logOutButton.removeEventListener("click", this.handleLogOutClick);
        this.DOMElements.createNewPostModal.removeEventListener("hidden.bs.modal", this.clearNewPostForm);
        this.DOMElements.createNewPostForm.removeEventListener("submit", this.handleSubmittingNewPost);
        Array.from(this.DOMElements.arrowBackButtons).forEach((arrow) => arrow.removeEventListener("click", this.switchToPreviousView));
    }

    switchChildView = (viewName) => {
        if (this.currentChildView) {
            this.childViews[this.currentChildView].hide();
        }

        if (this.viewStack[this.viewStack.length - 1] !== viewName) {
            this.viewStack.push(viewName);
        }
        
        this.currentChildView = viewName;
        this.childViews[this.currentChildView].show();
    }

    handleClosingChatIfNavigatingAway = () => {
        if (this.currentChildView === "chat") {
            this.webSocketManager.sendCloseChatRequest();
            this.makePreviousChatUsernameClickable();
            this.currentChatRecipientData = {};
        }
    }

    switchToPreviousView = () => {
        if (this.viewStack.length <= 1) {
            return
        }

        this.handleClosingChatIfNavigatingAway();

        this.viewStack.pop();

        const previousViewName = this.viewStack[this.viewStack.length - 1]

        this.switchChildView(previousViewName);
    }

    handleLogOutClick = () => {
        this.webSocketManager.sendLogOutRequest();
    }

    updateAndNavitagateToPostsList = () => {
        this.handleClosingChatIfNavigatingAway();
        this.viewStack = [];
        this.childViews["postsList"].emptyPostsListAndGetTenNewestPosts();
        this.switchChildView("postsList");
    }

    handleFullPostReceived = (payload) => {
        this.childViews["fullPost"].setFullPostData(payload);
        this.switchChildView("fullPost");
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

    handleUpdatedUsersAndChatState = (usersData) => {
        if (usersData.some((usersData) => usersData.name === this.currentChatRecipientData.username)) {
            this.makeCurrentChatUsernameUnclickable();
            this.childViews["chat"].handleChatRecipientOnline();
        } else {
            this.childViews["chat"].handleChatRecipientGoneOffline(this.currentChatRecipientData.username);
        }
    }

    clearOnlineUsersList = () => {
        this.DOMElements.onlineUsersList.innerHTML = "";
    }

    updateOnlineUsersList = async (usersData) => {
        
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

    //Function to wait after login that current username gets set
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

    showNoOnlineUsersText = () => {
        const noUsersHTML = `<div id="nooneOnlineText">No users online</div>`
        this.DOMElements.onlineUsersList.innerHTML += noUsersHTML;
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

            //TODO: Next line should wait executing if there was closeChat request being sent
            //Send open chat request if user doesn't have this chat already opened
            this.webSocketManager.sendOpenChatRequest(Number(recipientUserID));
            
            //TODO: Next lines should execute after receiving openChatReply
            this.resetNotificationsBubble(recipientUsername);
            this.makePreviousChatUsernameClickable();
            target.classList.remove("selectableUser");
            this.storeChatRecipientUserData(recipientUserID, recipientUsername);
            this.childViews.chat.setChatUsername(recipientUsername);
            this.switchChildView("chat");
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

    makePreviousChatUsernameClickable = () => {
        if (this.currentChatRecipientData.username === "") {
            return
        }

        const usernameEl = document.querySelector(`.onlineUser[data-username="${this.currentChatRecipientData.username}"]`);

        if (usernameEl !== null) {
            usernameEl.classList.add("selectableUser");
        }
    }

    handleSubmittingNewPost = (event) => {
        event.preventDefault();
        this.cleanNewPostFormErrors();

        //Get new post data from form
        const formData = new FormData(event.target);
        const postTheme = formData.get("title");
        const postText = formData.get("text");
        const postCategories = formData.getAll("categoriesID");

        //Convert categoryIDs from strings to integers
        postCategories.forEach((value, index, array) => {
            array[index] = Number(value);
        });

        const error = this.validateNewPostFormData(postTheme, postText, postCategories);

        if (error) {
          this.showNewPostCreationError(error.field, error.message);
          return;
        }

        this.webSocketManager.sendCreateNewPostRequest(postTheme, postText, postCategories);
    }

    handleNewPostReply = (payload) => {
        if (payload.result !== "success") {
            return
        }
        const bsNewPostModal = bootstrap.Modal.getInstance(this.DOMElements.createNewPostModal);
        bsNewPostModal.hide();

        this.childViews["postsList"].resetPostsList();
        this.childViews["postsList"].handleReceivedPostsPortion(payload);
        this.switchChildView("postsList");
    }

    validateNewPostFormData = (postTheme, postText, postCategories) => {
        if (postCategories.length < 1) {
            return { field: "newPostCategoryWrapper", message: "Select at least 1 category for your post" };
        } else if (postTheme.trim() === "") {
            return { field: "newPostTitle", message: "Post title missing"};
        } else if (postText.trim() === "") {
            return { field: "newPostText", message: "Post text missing"};
        }
    }

    showNewPostCreationError = (fieldID, message) => {
        document.getElementById(fieldID).classList.add("is-invalid");
        document.getElementById(`${fieldID}Label`).innerHTML = message;
    }

    cleanNewPostFormErrors() {
        document.getElementById("newPostCategoryWrapper").classList.remove("is-invalid")
        document.getElementById("newPostCategoryLabel").innerHTML = "Pick a category";
        document.getElementById("newPostTitle").classList.remove("is-invalid")
        document.getElementById("newPostTitleLabel").innerHTML = "Post title";
        document.getElementById("newPostText").classList.remove("is-invalid")
        document.getElementById("newPostTextLabel").innerHTML = "Post text";
    }

    clearNewPostForm = () => {
        this.DOMElements.createNewPostForm.reset();
        this.cleanNewPostFormErrors();
    }

    adjustSidebarPosition = () => {
        const navbarHeight = this.DOMElements.navBar.offsetHeight;
        const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
        onlineUsersWrapper.style.top = navbarHeight + 40 + 'px';
    }

    storeCurrentSessionUserData = (userData) => {
        this.currentSessionUserData = {
            userID: String(userData.id),
            username: userData.name
        }
        this.childViews["chat"].updateCurrentUserData(this.currentSessionUserData);
        this.showUsernameInNavbar();
    }

    storeChatRecipientUserData = (userID, username) => {
        this.currentChatRecipientData = {
            userID: userID,
            username: username
        }
    }

    showUsernameInNavbar = () => {
        document.getElementById("navbarUsername").textContent = "Welcome, " + this.currentSessionUserData.username + "!";
    }

    handleOpenChatReply = (payload) => {
        console.log(payload);
    }

    handleIncomingChatMessage = (payload) => {
        const senderUsername = payload.data.author.name;
    
        if (this.currentChatRecipientData.username !== senderUsername) {
            const senderUsername = payload.data.author.name;
            this.showAndIncreaseNotificationsBubble(senderUsername);
        } else {
            this.childViews["chat"].handleReceivingNewMessage(payload);
        }
    }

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
}