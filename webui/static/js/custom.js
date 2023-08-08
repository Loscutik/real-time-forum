document.addEventListener('DOMContentLoaded', function() {
  if (window.location.pathname === "/" ||
  window.location.pathname.includes("profile")) {
    addHoverEffectToPosts();
    keepCategoriesStickyTop();
  }
  if(window.location.pathname.includes("post")) {
    expandCommentFormListener();
    cancelCommentFormListener();
    createCommentBtnListener();
  }
  if (window.location.pathname.includes("profile")) {
    toggleBold();
  }

  loginBtnListener();
  invalidEmailListener();
  signupBtnListener();
  createPostBtnListener();
  clearLoginModalAfterClosing();
  clearSignupModalAfterClosing();
  enableReactionsIfLoggedIn();
  deletePostBtnListener();
});

// func to make post text and title change color when hovering on either one
const addHoverEffectToPosts = () => {
  const postTitles = document.querySelectorAll('.post-title');
  const postPreviews = document.querySelectorAll('.card-body');

  postTitles.forEach(function(postTitle) {
      postTitle.addEventListener('mouseover', function() {
          const leftSection = postTitle.parentNode;
          const postHeader = leftSection.parentNode;
          const postText = postHeader.parentNode.querySelector('.card-body');
          postText.classList.add('hovered');
      });
  
      postTitle.addEventListener('mouseout', function() {
          const leftSection = postTitle.parentNode;
          const postHeader = leftSection.parentNode;
          const postText = postHeader.parentNode.querySelector('.card-body');
          postText.classList.remove('hovered');
      });
  });

  postPreviews.forEach(function(postPreview) {
    postPreview.addEventListener('mouseover', function() {
      const postHeader = postPreview.parentNode.querySelector('.card-header');
      const leftSection = postHeader.querySelector('.left-section');
      const postTitle = leftSection.querySelector('.post-title');
      postTitle.classList.add('hovered');
    });

    postPreview.addEventListener('mouseout', function() {
      const postHeader = postPreview.parentNode.querySelector('.card-header');
      const leftSection = postHeader.querySelector('.left-section');
      const postTitle = leftSection.querySelector('.post-title');
      postTitle.classList.remove('hovered');
    });
  });
}

// listen for log in button click
const loginBtnListener = () => {
  const loginForm = document.getElementById("loginForm");
  loginForm.addEventListener("submit", function(e) {
    e.preventDefault();
    handleLoginSubmit();
  });

  // func to send login data to server and get response
  function handleLoginSubmit() {

    const username = document.getElementById('loginUsername').value;
    const password = document.getElementById('loginPassword').value;

    makePostRequest("/login", "username=" + encodeURIComponent(username) + 
    "&password=" + encodeURIComponent(password), handleLoginResponse);
  }
}

// listen for invalid email address input
const invalidEmailListener = () => {
  let email = document.getElementById("signupEmail");
  email.addEventListener("invalid", function(e) {
    e.preventDefault();
    if (!email.validity.valid) {
      const errMsgField = document.getElementById("signupErrorMsg");
      errMsgField.innerHTML = "E-mail address is not valid";
      errMsgField.removeAttribute('hidden');
      document.getElementById('signupPassword').value = "";
      document.getElementById('signupPassword2').value = "";
      document.getElementById('signupEmail').value = "";
    }
  });
}

// listen for sign up button click
const signupBtnListener = () => {
  const signupForm = document.getElementById("signupForm");
  signupForm.addEventListener("submit", function(e) {
    console.log("Here");
    e.preventDefault();
    handleSignupSubmit();
  });

  // func to send signup data to server and get response
  function handleSignupSubmit() {
    const username = document.getElementById('signupUsername').value;
    const email = document.getElementById('signupEmail').value;
    const password = document.getElementById('signupPassword').value;
    const password2 = document.getElementById('signupPassword2').value;

    if (password !== password2) {
      const errMsgField = document.getElementById("signupErrorMsg");
      errMsgField.innerHTML = "Passwords don't match";
      errMsgField.removeAttribute('hidden');
      document.getElementById('signupPassword').value = "";
      document.getElementById('signupPassword2').value = "";
      return
    };

    makePostRequest("/register", 
    "email=" + encodeURIComponent(email) +
    "&username=" + encodeURIComponent(username) + 
    "&password=" + encodeURIComponent(password),
    handleSignupResponse)
  }
}

// listen for create post button click
const createPostBtnListener = () => {
  const createPostForm = document.getElementById("createPostForm");
  createPostForm.addEventListener("submit", function(e) {
    e.preventDefault();
    submitCreatePost();
  });

  // func to send new post data to server and get response
  function submitCreatePost() {
    const category = Array.from(document.getElementById('newPostCategory').selectedOptions).map(({ value }) => value);
    const title = document.getElementById('newPostTitle').value;
    const text = document.getElementById('newPostText').value;

    cleanCreatePostFormErrors()
  
    makePostRequest("/post/create", 
    "category=" + encodeURIComponent(category) +
    "&title=" + encodeURIComponent(title) + 
    "&text=" + encodeURIComponent(text),
    handleCreatePostResponse)
  }
}

//General function for post requests
function makePostRequest(url, data, callback) {
  const xhr = new XMLHttpRequest();
  xhr.open("POST", url, true);
  xhr.setRequestHeader("Content-Type", "application/x-www-form-urlencoded");

  xhr.onreadystatechange = function() {
    if (this.readyState === XMLHttpRequest.DONE && this.status === 200) {
      callback(JSON.parse(this.responseText));
    }
  }
  
  xhr.send(data);
}

function handleLoginResponse(response) {
  if (response.status === 'success') {
    const loginModal = bootstrap.Modal.getInstance(document.getElementById('loginModal'));
    loginModal.hide();
    location.reload();
  } else {
    // Display an error message
    const loginMsgField = document.getElementById("loginMsgField");
    loginMsgField.innerHTML = response.error;
    if (loginMsgField.classList.contains("text-success")) {
      loginMsgField.classList.remove("text-success");
      loginMsgField.classList.add("text-danger");
    }
    loginMsgField.removeAttribute('hidden');
    document.getElementById('loginPassword').value = "";
    if (response.error !== "No password entered" && 
        response.error !== "Wrong password") {
      document.getElementById('loginUsername').value = "";
    }
  }
};

function handleSignupResponse(response) {
  if (response.status === 'success') {
    // Close the signup modal and open login one
    const signupModal = bootstrap.Modal.getInstance(document.getElementById('signupModal'));
    signupModal.hide();
    const loginModalElement = document.getElementById('loginModal');
    let loginModal = bootstrap.Modal.getInstance(loginModalElement);
    if (!loginModal) {
        loginModal = new bootstrap.Modal(loginModalElement);
    }
    loginModal.show();
    const loginMsgField = document.getElementById("loginMsgField");
    loginMsgField.innerHTML = "Account created, log in to continue";
    loginMsgField.classList.remove("text-danger");
    loginMsgField.classList.add("text-success");
    loginMsgField.removeAttribute('hidden');
  } else {
    // Display an error message
    const errMsgField = document.getElementById("signupErrorMsg");
    errMsgField.innerHTML = response.error;
    errMsgField.removeAttribute('hidden');
    document.getElementById('signupPassword').value = "";
    document.getElementById('signupPassword2').value = "";
    if (response.error.startsWith("Username")) {
      document.getElementById('signupUsername').value = "";
    } else if (response.error.startsWith("Account with")) { // For emails which are already used for account
      document.getElementById('signupEmail').value = "";
    }
  }
}

function handleCreatePostResponse(response) {
  if (response.status === 'success') {
    // Close the modal and reload the page
    const createPostModal = bootstrap.Modal.getInstance(document.getElementById('createPostModal'));
    createPostModal.hide();
    if (location.pathname.includes("post")) {
      locaation.replace(response.redirect)
    } else {
      location.reload();
    }
  } else {
    // Display an error message
    const errorMsg = response.error;
    if (errorMsg === "Category missing") {
      document.getElementById("newPostCategory").classList.add("is-invalid")
      document.getElementById("newPostCategoryLabel").innerHTML = "Pick a category which describes your post the most";
    } else if (errorMsg === "Title missing") {
      document.getElementById("newPostTitle").classList.add("is-invalid")
      document.getElementById("newPostTitleLabel").innerHTML = "Your post needs a title";
    } else if (errorMsg === "Text missing") {
      document.getElementById("newPostText").classList.add("is-invalid")
      document.getElementById("newPostTextLabel").innerHTML = "Add some text to your post";
    } else if (errorMsg === "Session expired") {
      alert("Your session has expired")
    } 
  }
}

// clear form fields and remove error message if login modal is closed
const clearLoginModalAfterClosing = () => {
  const loginModal = document.getElementById('loginModal');
  loginModal.addEventListener('hidden.bs.modal', function () {
      document.getElementById('loginForm').reset();
      const loginMsgField = document.getElementById('loginMsgField');
      loginMsgField.setAttribute('hidden', '');
      if (loginMsgField.classList.contains("text-success")) {
        loginMsgField.classList.remove("text-success");
        loginMsgField.classList.add("text-danger");
      }
  });
}

// clear form fields and remove error message if signup modal is closed
const clearSignupModalAfterClosing = () => {
  const signupModal = document.getElementById('signupModal');
  signupModal.addEventListener('hidden.bs.modal', function () {
      document.getElementById('signupForm').reset();
      document.getElementById('signupErrorMsg').setAttribute('hidden', '');
  });

  // clear form fields and remove error message if create post modal is closed
  const createPostModal = document.getElementById('createPostModal');
  createPostModal.addEventListener('hidden.bs.modal', function () {
    document.getElementById('createPostForm').reset();
    cleanCreatePostFormErrors()
  });
}

//Function to clean error messages from create post form (But keeps input values)
function cleanCreatePostFormErrors() {
  document.getElementById("newPostCategory").classList.remove("is-invalid")
  document.getElementById("newPostCategoryLabel").innerHTML = "Pick a category";
  document.getElementById("newPostTitle").classList.remove("is-invalid")
  document.getElementById("newPostTitleLabel").innerHTML = "Post title";
  document.getElementById("newPostText").classList.remove("is-invalid")
  document.getElementById("newPostTextLabel").innerHTML = "Post text";
}

//Keep categories from hiding when scrolling
const keepCategoriesStickyTop = () => {
  const navbar = document.querySelector('.navbar');
  const navbarHeight = navbar.offsetHeight;
  const categoryWrapper = document.querySelector('#categoryWrapper');
  categoryWrapper.style.top = navbarHeight+40 + 'px';
}

// Helper function to swap classes
function swapClasses(element, remove, add) {
  element.classList.remove(remove);
  element.classList.add(add);
}

// If user is logged in add hovering and click functionalities to reaction buttons
const enableReactionsIfLoggedIn = () => {
  if (document.getElementById("loginStatus").getAttribute("value") === "true") {
    const reactionButtons = document.querySelectorAll('.fa-thumbs-up');

    reactionButtons.forEach(function(reactionBtn) {
      
      setReactionBtnBehavior(reactionBtn);

      // Click handler
      reactionBtn.addEventListener("click", async function() {
        if (reactionBtn.classList.contains("giveLike")) { //If user is giving like but has given dislike already, remove it
          let siblingReaction = reactionBtn.parentNode.querySelector('.reaction:not(.giveLike)');
          if (siblingReaction.dataset.selected === "true") {
            await sendReactionRequest(siblingReaction);
          }
        } else if (reactionBtn.classList.contains("giveDislike")) { //If user is giving dislike, but has given like already, remove it
          let siblingReaction = reactionBtn.parentNode.querySelector('.reaction:not(.giveDislike)');
          if (siblingReaction.dataset.selected === "true") {
            await sendReactionRequest(siblingReaction);
          }
        };
        await sendReactionRequest(reactionBtn); //Give new reaction
      });
    });
  }
}

//Set reaction button default state and hovering behavior
const setReactionBtnBehavior = (reactionBtn) => {
  const userSelected = reactionBtn.dataset.selected === "true";
  const toggleClasses = userSelected ? ["fa-regular", "fa-solid"] : ["fa-solid", "fa-regular"];

  // Set the initial state
  swapClasses(reactionBtn, toggleClasses[0], toggleClasses[1]);
  reactionBtn.style.cursor = "pointer";

  // Toggle on hover
  reactionBtn.addEventListener("mouseover", function() {
    swapClasses(reactionBtn, toggleClasses[1], toggleClasses[0]);
  });

  // Toggle again on mouse leave
  reactionBtn.addEventListener("mouseleave", function() {
    swapClasses(reactionBtn, toggleClasses[0], toggleClasses[1]);
  });
}

//Change state of reaction
const sendReactionRequest = (reactionBtn) => {
  let userId = document.getElementById("userId").getAttribute("value");
  let postId = reactionBtn.dataset.id;

  // Create reaction data
  let reactionData = {
    userID: parseInt(userId, 10),
    postID: parseInt(postId, 10), 
    reaction: reactionBtn.classList.contains("giveLike") ? true : false,
    addOrRemove: (reactionBtn.dataset.selected === "true") ? false : true,
    isPost: (reactionBtn.dataset.comment === "true") ? false : true
  };

  // Post the reaction
  return fetch('/reactions', {
    method: 'POST',
    headers: {
      'Content-Type': 'application/json'
    },
    body: JSON.stringify(reactionData)
  })
  .then(response => {
    if (!response.ok) {
      return response.json().then(error => alert(error.error));
    }
    return response.json();
  })
  .then(data => {
    // Show new likes/dislikes amount next to reaction button
    reactionBtn.nextElementSibling.innerHTML = data.reactionAmount;
    if (reactionData.addOrRemove) {
      reactionBtn.dataset.selected = "true";
    } else {
      reactionBtn.dataset.selected = "false";
    }
    
    setReactionBtnBehavior(reactionBtn);
  })
  .catch(error => console.error('Error:', error));
}

// Comments

//expand new comment form on click
const expandCommentFormListener = () => {
  const createCommentTextbox = document.getElementById("newCommentText");
  if (createCommentTextbox != null) {
    createCommentTextbox.addEventListener("click", function() {
      expandCommentForm();
    });

    function expandCommentForm() {
      const newCommentTextbox = document.getElementById("newCommentText");
      const commentFormButtons = document.getElementById("commentFormButtons");
      newCommentTextbox.style.height = "20vh";
      commentFormButtons.classList.remove("d-none");
    }
  }
}

//close new comment form when clicking Cancel
const cancelCommentFormListener = () => {
  const cancelNewComment = document.getElementById("cancelCreateComment");
  if (cancelNewComment != null) {
    cancelNewComment.addEventListener("click", function() {
      closeCommentForm();
    });

    function closeCommentForm() {
      const newCommentTextbox = document.getElementById("newCommentText");
      const commentFormButtons = document.getElementById("commentFormButtons");
      newCommentTextbox.style.height = "calc(3.5rem + 2px)";
      commentFormButtons.classList.add("d-none");
    }
  }
}

// listen for create comment button click
const createCommentBtnListener = () => {
  const createCommentForm = document.getElementById("createCommentForm");
  if (createCommentForm != null) {
    createCommentForm.addEventListener("submit", function(e) {
      e.preventDefault();
      submitCreateCommentForm();
    });

    // func to send new comment data to server and get response
    function submitCreateCommentForm() {
      const postId = document.getElementById('newCommentPostId').value;
      const text = document.getElementById('newCommentText').value;

      document.getElementById("newCommentText").classList.remove("is-invalid")
      document.getElementById("newCommentTextLabel").innerHTML = "Comment text";

      makePostRequest("/comment/create", 
      "postid="+ encodeURIComponent(postId) +
      "&text=" + encodeURIComponent(text),
      handleCreateCommentResponse)
    }
  }
}

function handleCreateCommentResponse(response) {
  if (response.status === 'success') {
    // Close the modal and reload the page
    location.reload();
    document.getElementById('newCommentText').value = "";

  } else {
    // Display an error message
    const errorMsg = response.error;
    if (errorMsg === "Text missing") {
      document.getElementById("newCommentText").classList.add("is-invalid")
      document.getElementById("newCommentTextLabel").innerHTML = "Add some text to your comment";
    } else if (errorMsg === "Session expired") {
      alert("Your session has expired")
    } 
  }
}

function toggleBold() {
  const links = document.getElementById("profileLinks").children
  var url = window.location.href;
  for (const lnk of links) {

    if (url === lnk.href) {
      lnk.classList.add("fw-semibold");
    } else {
      lnk.classList.remove("fw-semibold");
    }
  }
}

function deletePostBtnListener(){
  const deleteForm = document.querySelectorAll("#modifyPostForm");
  if (deleteForm != null) {
    for (const form of deleteForm){
      form.addEventListener("submit", function(e) {
        e.preventDefault();
        const id = e.submitter.dataset.id;
        makePostRequest(form.action, 
        "id="+ encodeURIComponent(id), response => {
          if (response.status === 'success') {
            location.replace(response.redirect);
          } else {
            alert(response.error)
          }
        })
      });
    }
  }
}