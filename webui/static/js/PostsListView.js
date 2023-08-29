export default class PostsListView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        DOMElements.postsListContainer.style.display = "block";
    }

    hide() {
        DOMElements.postsListContainer.style.display = "none";
    }
}