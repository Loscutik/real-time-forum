import PostsListView from "./PostsListView.js";
import FullPostView from "./FullPostView.js";
import ChatView from "./ChatView.js";

export default class DashboardView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;
        this.webSocketManager.on("fullPostAndCommentsReply", this.handleFullPostReceived)

        this.childViews = {
            "postsList": new PostsListView(this.DOMElements, this.switchChildView, this.webSocketManager),
            "fullPost": new FullPostView(this.DOMElements, this.switchChildView, this.webSocketManager),
            "chat": new ChatView(this.DOMElements, this.switchChildView, this.webSocketManager)
        }

        this.currentChildView = null;
    }

    show() {
        this.DOMElements.navBar.style.display = "block";
        this.DOMElements.dashboardContainer.style.display = "block";
        this.DOMElements.forumTitle.addEventListener("click", this.switchToPostsListView);
        this.DOMElements.onlineUsersList.addEventListener("click", this.handleOnlineUserClick);
        Array.from(this.DOMElements.arrowBackButtons).forEach((arrow) => arrow.addEventListener("click", this.switchToPostsListView));
        this.switchChildView("postsList");
        this.adjustSidebarPosition();
    }

    hide() {
        this.DOMElements.navBar.style.display = "none";
        this.DOMElements.dashboardContainer.style.display = "none";
        this.DOMElements.forumTitle.removeEventListener("click", this.switchToPostsListView);
        this.DOMElements.onlineUsersList.removeEventListener("click", this.handleOnlineUserClick);
        Array.from(this.DOMElements.arrowBackButtons).forEach((arrow) => arrow.removeEventListener("click", this.switchToPostsListView));
    }

    switchChildView = (viewName) => {
        if (this.currentChildView) {
            this.currentChildView.hide();
        }
        this.currentChildView = this.childViews[viewName];
        this.currentChildView.show();
    }

    switchToPostsListView = () => {
        this.switchChildView("postsList");
    }

    handleFullPostReceived = (event) => {
        this.childViews["fullPost"].setFullPostData(event);
        this.switchChildView("fullPost");
    }

    handleOnlineUserClick = (event) => {
        const target = event.target.closest('.onlineUser');
        if (target) {
            this.switchChildView("chat");
        }
    }

    adjustSidebarPosition = () => {
        const navbarHeight = this.DOMElements.navBar.offsetHeight;
        const categoryWrapper = document.getElementById('sideCategoryWrapper');
        categoryWrapper.style.top = navbarHeight + 40 + 'px';
        const categoryWrapperHeight = categoryWrapper.offsetHeight;
        const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
        onlineUsersWrapper.style.top = navbarHeight + categoryWrapperHeight + 60 + 'px';
    }
}