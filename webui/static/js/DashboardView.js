import PostsListView from "./PostsListView.js";
import FullPostView from "./FullPostView.js";
import ChatView from "./ChatView.js";
import OnlineUsersSidebar from "./OnlineUsersSidebar.js";

export default class DashboardView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;

        this.webSocketManager.on("fullPostAndCommentsReply", this.handleFullPostReceived);
        this.webSocketManager.on("newPostReply", this.handleNewPostReply);
        this.webSocketManager.on("inputChatMessage", this.handleIncomingChatMessage);
        this.webSocketManager.on("openChatReply", this.handleOpenChatReply);

        this.childViews = {};
        this.childViews.postsList = new PostsListView(this.DOMElements, this.switchChildView, this.webSocketManager);
        this.childViews.fullPost = new FullPostView(this.DOMElements, this.switchChildView, this.webSocketManager);
        this.childViews.chat = new ChatView(this.DOMElements, this.switchChildView, this.webSocketManager);
        this.childViews.onlineUsers = new OnlineUsersSidebar(this.DOMElements, this.switchChildView, this.webSocketManager, this.childViews.chat);

        this.viewStack = [];
        this.currentChildView = "";
        this.currentSessionUserData = {};
        this.currentChatRecipientData = {};
    }

    show() {
        this.DOMElements.navBar.style.display = "block";
        this.DOMElements.dashboardContainer.style.display = "block";
        this.bindEventListeners();
        this.switchChildView("postsList");
        this.childViews.onlineUsers.initalize();
        this.childViews.postsList.emptyPostsListAndGetTenNewestPosts();
    }

    hide() {
        this.DOMElements.navBar.style.display = "none";
        this.DOMElements.dashboardContainer.style.display = "none";
        this.childViews.onlineUsers.uninitalize();
        this.unbindEventListeners();
    }

    // ---------------------------- EVENT LISTENERS ---------------------------

    bindEventListeners = () => {
        this.DOMElements.forumTitle.addEventListener("click", this.updateAndNavitagateToPostsList);
        this.DOMElements.logOutButton.addEventListener("click", this.handleLogOutClick);
        this.DOMElements.createNewPostModal.addEventListener("hidden.bs.modal", this.clearNewPostForm);
        this.DOMElements.createNewPostForm.addEventListener("submit", this.handleSubmittingNewPost);
        Array.from(this.DOMElements.arrowBackButtons).forEach((arrow) => arrow.addEventListener("click", this.switchToPreviousView));
    }

    unbindEventListeners = () => {
        this.DOMElements.forumTitle.removeEventListener("click", this.updateAndNavitagateToPostsList);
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
            this.childViews.onlineUsers.makePreviousChatUsernameClickable();
            this.currentChatRecipientData = {};
            this.childViews.onlineUsers.removeCurrentChatRecipientData();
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
        this.childViews.postsList.emptyPostsListAndGetTenNewestPosts();
        this.switchChildView("postsList");
    }

    handleFullPostReceived = (payload) => {
        this.childViews.fullPost.setFullPostData(payload);
        this.switchChildView("fullPost");
    }

    handleOpenChatReply = (payload) => {
        if (payload.result !== "success") {
            return
        }

        const recipientUserID = this.getChatRecipientID(payload.data.name);
        const recipientUsername = this.childViews.onlineUsers.getUsernameByID(recipientUserID);
        this.childViews.onlineUsers.handleOpeningChat(recipientUserID, recipientUsername);
        this.storeChatRecipientUserData(recipientUserID, recipientUsername);
        this.childViews.chat.initializeChat(recipientUserID, recipientUsername, payload.data.message);
        this.switchChildView("chat");
    }

    getChatRecipientID = (chatMembers) => {
        const membersArray = chatMembers.split("-");
        if (membersArray[0] === this.currentSessionUserData.userID) {
            return membersArray[1]
        }
        return membersArray[0]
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

        this.childViews.postsList.resetPostsList();
        this.childViews.postsList.handleReceivedPostsPortion(payload);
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

    storeCurrentSessionUserData = (userData) => {
        this.currentSessionUserData = {
            userID: String(userData.id),
            username: userData.name
        }
        this.childViews.chat.updateCurrentUserData(this.currentSessionUserData);
        this.childViews.onlineUsers.updateCurrentUserData(this.currentSessionUserData);
        this.showUsernameInNavbar();
    }

    storeChatRecipientUserData = (userID, username) => {
        this.currentChatRecipientData = {
            userID: userID,
            username: username
        }
    }

    removeChatRecipientData = () => {
        this.currentChatRecipientData = {};
        this.childViews.onlineUsers.removeCurrentChatRecipientData();
    }

    showUsernameInNavbar = () => {
        document.getElementById("navbarUsername").textContent = "Welcome, " + this.currentSessionUserData.username + "!";
    }

    handleIncomingChatMessage = (payload) => {
        const senderUsername = payload.data.author.name;
    
        if (this.currentChatRecipientData.username !== senderUsername) {
            const senderUsername = payload.data.author.name;
            this.showAndIncreaseNotificationsBubble(senderUsername);
        } else {
            this.childViews.chat.handleReceivingNewMessage(payload);
        }
    }

    //TODO: Move to ChatView.js
    showAndIncreaseNotificationsBubble = (username) => {
        const usernameEl = document.querySelector(`.onlineUser[data-username="${username}"]`);
        const notificationBubbleEl = usernameEl.querySelector(".newMsgNotificationBubble");
        const currentNotificationsAmount = Number(notificationBubbleEl.textContent);
        notificationBubbleEl.textContent = currentNotificationsAmount + 1;
        notificationBubbleEl.style.display = "flex";
    }
}