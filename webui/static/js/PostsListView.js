export default class PostsListView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.postsListContainer.style.display = "block";
        this.DOMElements.postsListContainer.addEventListener("click", this.handleFullPostClick);
    }

    hide() {
        this.DOMElements.postsListContainer.style.display = "none";
        this.DOMElements.postsListContainer.removeEventListener("click", this.handleFullPostClick);
    }

    handleFullPostClick = (event) => {
        const target = event.target.closest('.post-title, .post-text-wrapper');
        if (target) {
            const postId = target.dataset.id;
            this.webSocketManager.sendFullPostRequest(Number(postId));
        }
    }
}