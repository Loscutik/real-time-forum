import PostsListView from "./PostsListView";
import FullPostView from "./FullPostView";
import ChatView from "./ChatView";

export default class DashboardView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.navBar.style.display = "block";
        this.DOMElements.dashboardContainer.style.display = "block";
    }

    hide() {
        this.DOMElements.navBar.style.display = "none";
        this.DOMElements.dashboardContainer.style.display = "none";
    }
}