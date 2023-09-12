export default class PostsListView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.webSocketManager.on("PostsPortionReply", this.handlePostsPortionReceived);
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
            this.togglePostHoverEffect(target, false);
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

    emptyPostsListAndGetTenNewestPosts() {
        this.DOMElements.postsListContainer.innerHTML = "";
        this.webSocketManager.sendGetPostsPortionRequest(0, "10");
    }

    handlePostsPortionReceived = (event) => {
        event.data.forEach((postData) => {
            const parsedPostData = {
                postID: postData.id,
                postLikesQty: postData.message.likes[0],
                postDislikesQty: postData.message.likes[1],
                postCommentsQty: postData.commentsQuantity ? postData.commentsQuantity : 0,
                postTheme: postData.theme,
                postAuthor: postData.message.author.name,
                postContent: postData.message.content,
            }
            this.addPostToDOM(parsedPostData)
        });
    }

    addPostToDOM = (postData) => {
        let postHTML = `
        <div class="card mb-3 border-0 pb-3">
            <div class="card-header d-flex bg-transparent border-0 ps-0 pb-0 justify-content-between">
                <div class="left-section d-flex align-items-center">
                    <span class="post-title fw-bolder fs-5 text-decoration-none me-2" data-id="${postData.postID}">
                        ${postData.postTheme}</span>
                </div>
                <div class="right-section d-flex flex-nowrap align-items-center">
                    <span class="username me-3">${postData.postAuthor}</span>
                    <i class="giveLike reaction fa-regular fa-thumbs-up fa-xl me-1" data-id="${postData.postID}"
                        data-selected="{{$UserLiked}}"></i>
                    <span class="like-count me-3">${postData.postLikesQty}</span>
                    <i class="giveDislike reaction fa-regular fa-thumbs-up fa-flip-vertical fa-xl me-1"
                        data-id="${postData.postID}" data-selected="{{$UserDisliked}}"></i>
                    <span class="dislike-count me-3">${postData.postDislikesQty}</span>
                    <i class="fa-regular fa-comment fa-xl me-1"></i>
                    <span class="comment-count">${postData.postCommentsQty}</span>
                </div>
            </div>
            <div class="post-text-wrapper card-body text-decoration-none ps-0 pt-1" data-id="${postData.postID}">
                <p class="post-text mb-0">
                    ${postData.postContent}
                </p>
            </div>
        </div>`

        this.DOMElements.postsListContainer.innerHTML += postHTML;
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