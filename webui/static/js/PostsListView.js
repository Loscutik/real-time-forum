export default class PostsListView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.postsListContainer.style.display = "block";
        this.DOMElements.postsListContainer.addEventListener("click", this.handleFullPostClick);
        this.DOMElements.postsListContainer.addEventListener("mouseover", this.handlePostHover);
        this.DOMElements.postsListContainer.addEventListener("mouseout", this.handlePostHoverOut);
    }

    hide() {
        this.DOMElements.postsListContainer.style.display = "none";
        this.DOMElements.postsListContainer.removeEventListener("click", this.handleFullPostClick);
        this.DOMElements.postsListContainer.removeEventListener("mouseover", this.handlePostHover);
        this.DOMElements.postsListContainer.removeEventListener("mouseout", this.handlePostHoverOut);
    }

    handleFullPostClick = (event) => {
        const target = event.target.closest(".post-title, .post-text-wrapper");
        if (target) {
            const postId = target.dataset.id;
            this.webSocketManager.sendFullPostRequest(Number(postId));
        }
    }

    handlePostHover = (event) => {
        const target = event.target.closest(".post-title, .post-text-wrapper");
        if (target) {
            this.togglePostHoverEffect(target, true);
        }
    }

    handlePostHoverOut = (event) => {
        const target = event.target.closest(".post-title, .post-text-wrapper");
        if (target) {
            this.togglePostHoverEffect(target, false);
        }
    }

    togglePostHoverEffect(target, add) {
        let relatedElement;
        const postContainer = target.closest(".card");
        if (target.classList.contains("post-title")) {
            relatedElement = postContainer.querySelector(".post-text-wrapper");
        } else {
            relatedElement = postContainer.querySelector(".post-title");
        }

        if (relatedElement) {
            add ? relatedElement.classList.add("hovered") : relatedElement.classList.remove("hovered");
        }
    }
}