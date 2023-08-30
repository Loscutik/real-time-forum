export default class FullPostView {
    constructor(DOMElements, switchChildView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchChildView = switchChildView;
        this.webSocketManager = webSocketManager;
    }

    show() {
        this.DOMElements.fullPostContainer.style.display = 'block';
        this.DOMElements.arrowBackButton.addEventListener("click", this.handleBackArrowClick);
    }

    hide() {
        this.DOMElements.fullPostContainer.style.display = 'none';
        this.DOMElements.arrowBackButton.removeEventListener("click", this.handleBackArrowClick);
    }

    setFullPostData(fullPostData) {
        const { theme, message: { author: { name: username }, content: content }, commentsQuantity, categories, comments } = fullPostData;
    
        //Update title, username, comments amount and post text
        this.DOMElements.fullPostTitle.textContent = theme;
        this.DOMElements.fullPostUsername.textContent = username;
        this.DOMElements.fullPostCommentAmount.textContent = commentsQuantity;
        this.DOMElements.fullPostContent.textContent = content;
    
        //Remove old categories and append new post ones
        this.DOMElements.fullPostCategoriesWrapper.innerHTML = "";
        categories.forEach(({ id, name}) => {
            const categoryDiv = document.createElement("div");
            categoryDiv.classList.add("categoryBubble");
            categoryDiv.dataset.id = id;
            categoryDiv.textContent = name;
            this.DOMElements.fullPostCategoriesWrapper.appendChild(categoryDiv);
        });
    
        //Remove old comments and add new ones if any
        this.DOMElements.fullPostCommentsContainer.innerHTML = "";
        if (comments) {
            comments.forEach(({ message: { author: { name: commentAuthor }, content: commentText }}) => {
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
            <div class="mt-3">
                <input type="button" id="deletePostBtn" class="btn btn-primary" data-id="{{.Id}}" value="Delete"/>
            </div>
            </div>`
    
        this.DOMElements.fullPostCommentsContainer.innerHTML += commentHTML;
    }

    handleBackArrowClick = () => {
        this.switchChildView("postsList");
    }
}