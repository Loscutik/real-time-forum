import { sendPostRequest } from "./webSocket.js"

const DOMElements = {
  loginRegisterWrapper: document.getElementById("loginRegisterWrapper"),
  showRegisterButton: document.getElementById("goToRegisterButton"),
  showLoginButton: document.getElementById("goBackToLoginButton"),
  loginContainer: document.getElementById("loginContainer"),
  registerContainer: document.getElementById("registerContainer"),
  mainView: document.getElementById("mainContainer"),
  navBar: document.getElementById("navbar"),
  forumTitle: document.getElementById("forumTitle"),
  postsListContainer: document.getElementById("postsList"),
  fullPostContainer: document.getElementById("fullPostContainer"),
  fullPostTitle: document.getElementById("fullPostTitle"),
  fullPostUsername: document.getElementById("fullPostUsername"),
  fullPostCommentAmount: document.getElementById("fullPostCommentAmount"),
  fullPostCategoriesWrapper: document.getElementById("fullPostCategoriesWrapper"),
  fullPostContent: document.getElementById("fullPostContent"),
  fullPostCommentsContainer: document.getElementById("fullPostCommentsContainer"),
  arrowBackButton: document.getElementById("backBtn"),
}

let currentView = "login";

const views = { //TODO: Needs rework
  login: {
    show: function() {
      currentView = "login";
      DOMElements.loginContainer.classList.add("d-flex");
      DOMElements.loginContainer.style.display = "none";
      document.getElementById("loginUsername").focus();
    },
    hide: function() {
      DOMElements.loginContainer.classList.remove("d-flex");
      DOMElements.loginContainer.style.display = "none";
    },
  },
  register: {
    show: function() {
      currentView = "register";
      DOMElements.registerContainer.classList.add("d-flex");
      DOMElements.registerContainer.style.display = "block";
      document.getElementById("registerUsername").focus();
      this.listeners();
    },
    hide: function() {
      DOMElements.registerContainer.classList.remove("d-flex");
      DOMElements.registerContainer.style.display = "none";
    },
    listeners: function() {
      goToLoginButtonListener();
    }
  },
  postsList: {
    show: function() {
      DOMElements.postsListContainer.style.display = "block";
      // Attach event listeners specific to this view
      this.listeners();
    },
    hide: function() {
      DOMElements.postsListContainer.style.display = "none";
    },
    listeners: function() {
      // Event listeners specific to this view
      // document.getElementById('postsContainer').addEventListener('click', handlePostClick);
    }
  },
  fullPost: {
    show: function() {
      document.getElementById('fullPostContainer').style.display = 'block';
      // Attach event listeners specific to this view
      this.listeners();
    },
    hide: function() {
      document.getElementById('fullPostContainer').style.display = 'none';
    },
    listeners: function() {
      
    }
  },
};

export function switchView(viewName) {
  if (viewName==="mainView") {
    DOMElements.loginRegisterWrapper.style.display = "none";
    DOMElements.navBar.style.display = "block";
    DOMElements.mainView.style.display = "block";
    return;
  }
  views[currentView].hide();
  views[viewName].show();
}

export function addPostClickListeners() { //TODO: Rename function or remove backBtn & pageTitle click listeners from here
  DOMElements.arrowBackButton.addEventListener("click", () => {
    switchView("postsList");
  });
  DOMElements.forumTitle.addEventListener("click", () => {
    switchView("postsList");
  });
  document.getElementById('postsList').addEventListener('click', (event) => {
      const target = event.target.closest('.post-title, .post-text-wrapper');
      if (target) {
        const postId = target.dataset.id;
        sendPostRequest(postId);
      }
  }); 
}

export function showRegisterButtonListener() {
  DOMElements.showRegisterButton.addEventListener("click", () => {
    switchView("register");
  })
}

function goToLoginButtonListener() {
  DOMElements.showLoginButton.addEventListener("click", () => {
    switchView("login");
  })
}

//Create option elements from choosing age between 14-99 when creating a new account
export function createAgeOptions() { //TODO: This could only execute when switching to register view
  const ageSelectContainer = document.getElementById("registerAge");
  for (let i = 14; i<=99; i++) {
    const ageOption = document.createElement("option");
    ageOption.value = i;
    ageOption.textContent = i;
    ageSelectContainer.appendChild(ageOption);
  }
}

//Show password when registering and hovering over peeking icon
export function peekPassword() {
  const passwordField = document.getElementById('registerPassword');
  const toggleIcon = document.getElementById('togglePassword');

  toggleIcon.addEventListener('mouseover', function() {
    passwordField.type = 'text';
  });

  toggleIcon.addEventListener('mouseout', function() {
    passwordField.type = 'password';
  });


}

//When reveiving full post, fill the DOM with received data and show full post
window.addEventListener("fullPostReceived", function(event) {
  const { Theme, Message: { Author: { Name: username }, Content: content }, CommentsQuantity, Categories, Comments } = event.detail;

  //Update title, username, comments amount and post text
  DOMElements.fullPostTitle.textContent = Theme;
  DOMElements.fullPostUsername.textContent = username;
  DOMElements.fullPostCommentAmount.textContent = CommentsQuantity;
  DOMElements.fullPostContent.textContent = content;

  //Remove old categories and append new post ones
  DOMElements.fullPostCategoriesWrapper.innerHTML = "";
  Categories.forEach(({ ID, Name}) => {
    const categoryDiv = document.createElement("div");
    categoryDiv.classList.add("categoryBubble");
    categoryDiv.dataset.id = ID;
    categoryDiv.textContent = Name;
    DOMElements.fullPostCategoriesWrapper.appendChild(categoryDiv);
  });

  //Remove old comments and add new ones if any
  DOMElements.fullPostCommentsContainer.innerHTML = "";
  if (Comments) {
    Comments.forEach(({ Message: { Author: { Name: commentAuthor }, Content: commentText }}) => {
      fullPostAddCommentToDOM(commentAuthor, commentText);
    })
  }

  switchView("fullPost");
})

//Creates DOM elements with author and text for a comment
function fullPostAddCommentToDOM(commentAuthor, commentText) {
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

  DOMElements.fullPostCommentsContainer.innerHTML += commentHTML;
}