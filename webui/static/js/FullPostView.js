//TODO: Restructure and add comments

import { getCurrentISODate } from "./helpers.js";

export default class FullPostView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
        this.webSocketManager.on("newCommentReply", this.handleNewCommentReply);
    }

    show() {
        this.DOMElements.fullPostContainer.style.display = 'block';
        this.DOMElements.newCommentInput.addEventListener("click", this.expandCommentForm);
        this.DOMElements.cancelNewComment.addEventListener("click", this.resetCommentForm);
        this.DOMElements.newCommentForm.addEventListener("submit", this.handleSubmittingNewComment);
    }

    hide() {
        this.DOMElements.fullPostContainer.style.display = 'none';
        this.DOMElements.newCommentInput.removeEventListener("click", this.expandCommentForm);
        this.DOMElements.cancelNewComment.removeEventListener("click", this.resetCommentForm);
        this.DOMElements.newCommentForm.removeEventListener("submit", this.handleSubmittingNewComment);
        this.resetCommentForm();
    }

    setFullPostData(payload) {
        if (payload.result !== "success") {
            return
        }
        const { id, theme, message: { author: { name: username }, content: content }, commentsQuantity, categories, comments } = payload.data;

        //Update id, title, username, comments amount and post text
        this.DOMElements.fullPostIdForComment.value = id;
        this.DOMElements.fullPostTitle.textContent = theme;
        this.DOMElements.fullPostUsername.textContent = username;
        this.DOMElements.fullPostCommentAmount.textContent = commentsQuantity;
        this.DOMElements.fullPostContent.textContent = content;

        //Remove old categories and append new post ones
        this.DOMElements.fullPostCategoriesWrapper.innerHTML = "";
        categories.forEach(({ id, name }) => {
            const categoryDiv = document.createElement("div");
            categoryDiv.classList.add("categoryBubble");
            categoryDiv.dataset.id = id;
            categoryDiv.textContent = name;
            this.DOMElements.fullPostCategoriesWrapper.appendChild(categoryDiv);
        });

        //Remove old comments and add new ones if any
        this.DOMElements.fullPostCommentsContainer.innerHTML = "";
        if (comments) {
            comments.reverse().forEach(({ message: { author: { name: commentAuthor }, content: commentText } }) => {
                this.fullPostAddCommentToDOM(commentAuthor, commentText);
            })
        }
    }

    //Creates DOM elements with author and text for a comment
    fullPostAddCommentToDOM(commentAuthor, commentText) {
        let commentHTML = `
            <div class="comment-box card mb-3 p-3 pt-1 border-0">
                <div class="card-header d-flex bg-transparent border-0 ps-0 pb-1 pe-0 justify-content-between">
                    <div class="left-section d-flex align-items-center">
                        <span class="fw-semibold fs-7">${commentAuthor}:</span>
                    </div>
                    <div class="right-section d-flex flex-nowrap align-items-center">
                        <i class="giveLike reaction fa-regular fa-thumbs-up fa-xl me-1" data-id="{{.Id}}" data-selected="{{.UserLiked}}" data-comment="true"></i>
                        <span class="like-count me-3">?</span>
                        <i class="giveDislike reaction fa-regular fa-thumbs-up fa-flip-vertical fa-xl me-1" data-id="{{.Id}}" data-selected="{{.UserDisliked}}" data-comment="true"></i>
                        <span class="dislike-count">?</span>
                    </div>
                </div>
            <p class="mb-0">${commentText}</p>
            </div>`

        this.DOMElements.fullPostCommentsContainer.innerHTML += commentHTML;
    }

    handleBackArrowClick = () => {
        this.switchChildView("postsList");
    }

    expandCommentForm = () => {
        this.DOMElements.newCommentInput.style.height = "20vh";
        this.DOMElements.commentFormButtons.classList.remove("d-none");
        this.scrollElementIntoViewIfNeeded(commentFormButtons);
    }

    collapseCommentForm = () => {
        this.DOMElements.newCommentInput.style.height = "calc(3.5rem + 2px)";
        this.DOMElements.commentFormButtons.classList.add("d-none");
    }

    handleSubmittingNewComment = (event) => {
        event.preventDefault();
        const postID = Number(this.DOMElements.fullPostIdForComment.value);
        const commentText = this.DOMElements.newCommentInput.value;
        if (commentText.trim() === "") {
            this.DOMElements.newCommentInput.classList.add("is-invalid")
            document.getElementById("newCommentTextLabel").innerHTML = "Add some text to your comment";
            return
        }
        const date = getCurrentISODate();
        this.webSocketManager.sendNewCommentSubmit(date, postID, commentText);
    }

    resetCommentForm = () => {
        this.DOMElements.newCommentInput.value = "";
        this.collapseCommentForm();
    }

    handleNewCommentReply = (payload) => {
        if (payload.result !== "success") {
            console.log("Error: Creating new comment failed")
            return
        }
        this.setFullPostData(payload);
        this.resetCommentForm();
        const newCommentEl = this.DOMElements.fullPostCommentsContainer.firstElementChild;
        this.scrollElementIntoViewIfNeeded(newCommentEl);
    }

    scrollElementIntoViewIfNeeded = (element) => {
        const elementBottomPos = element.getBoundingClientRect().bottom;
        
        if (elementBottomPos > window.innerHeight) {
            element.scrollIntoView({ block: "end", behavior: "smooth" });
        }
    }
}