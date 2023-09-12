import { debounce } from "./helpers.js";

export default class PostsListView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.bottomPostID = 0;
        this.lastScrollTop = 0;
        this.allPostsLoaded = false;
        this.debouncedHandleScroll = debounce(this.handleScroll.bind(this), 300);
        this.webSocketManager.on("PostsPortionReply", this.handlePostsPortionReceived);
    }

    show() {
        this.DOMElements.postsListContainer.style.display = "block";
        this.DOMElements.postsListContainer.addEventListener("click", this.handleFullPostClick);
        this.DOMElements.postsListContainer.addEventListener("mouseover", this.handlePostHover);
        this.DOMElements.postsListContainer.addEventListener("mouseout", this.handlePostHoverOut);
        window.addEventListener("scroll", this.debouncedHandleScroll);
    }

    hide() {
        this.DOMElements.postsListContainer.style.display = "none";
        this.DOMElements.postsListContainer.removeEventListener("click", this.handleFullPostClick);
        this.DOMElements.postsListContainer.removeEventListener("mouseover", this.handlePostHover);
        this.DOMElements.postsListContainer.removeEventListener("mouseout", this.handlePostHoverOut);
        window.removeEventListener("scroll", this.debouncedHandleScroll);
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

    handleScroll = () => {
        let currentScrollPos = window.scrollY || document.documentElement.scrollTop;

        if (currentScrollPos <= 0) {
            this.emptyPostsListAndGetTenNewestPosts();
            return
        }

        if (this.allPostsLoaded === true) {
            return
        }
        const offset = 600;
        if (window.innerHeight + window.scrollY >= document.body.offsetHeight - offset) {
            this.webSocketManager.sendGetPostsPortionRequest(this.bottomPostID, "10");
        }
    }

    emptyPostsListAndGetTenNewestPosts() {
        this.allPostsLoaded = false;
        this.DOMElements.postsListContainer.innerHTML = "";
        this.webSocketManager.sendGetPostsPortionRequest(0, "10");
    }

    handlePostsPortionReceived = (event) => {
        this.removeLoadingSpinner();

        if (event.data === null) {
            this.allPostsLoaded = true;
            this.showEndOfPostsMessage();
            return
        }

        for (let i = 0; i < event.data.length; i++) {
            const postData = event.data[i];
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

            if (i === event.data.length - 1) {
                this.bottomPostID = postData.id;
            };
        };

        this.addLoadingSpinner();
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

    addLoadingSpinner = () => {
        const spinnerHTML = `
        <div id="postsListLoadingSpinner" class="d-flex justify-content-center mb-4">
            <div class="spinner-border text-primary" role="status"></div>
        </div>`
        this.DOMElements.postsListContainer.innerHTML += spinnerHTML;
    }

    removeLoadingSpinner = () => {
        const spinnerEl = document.getElementById("postsListLoadingSpinner");
        if (spinnerEl) {
            spinnerEl.remove();
        }
    }

    showEndOfPostsMessage = () => {
        const messageHTML = `<span class="d-block text-center mb-5">You've read all there is to read.</span>`;
        this.DOMElements.postsListContainer.innerHTML += messageHTML;
        window.scrollTo(0, document.body.scrollHeight);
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