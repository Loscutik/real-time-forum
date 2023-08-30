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
        this.DOMElements.forumTitle.addEventListener("click", this.handleForumTitleClick);
        this.switchChildView("postsList");
    }

    hide() {
        this.DOMElements.navBar.style.display = "none";
        this.DOMElements.dashboardContainer.style.display = "none";
        this.DOMElements.forumTitle.removeEventListener("click", this.handleForumTitleClick);
    }

    switchChildView = (viewName) => {
        if (this.currentChildView) {
            this.currentChildView.hide();
        }
        this.currentChildView = this.childViews[viewName];
        this.currentChildView.show();
    }

    handleForumTitleClick = () => {
        this.switchChildView("postsList");
    }

    handleFullPostReceived = (event) => {
        this.childViews["fullPost"].setFullPostData(event);
        this.switchChildView("fullPost");
    }
}