import { createPostBtnListener, deletePostBtnListener } from './post.js';
import { enableReactionsIfLoggedIn } from './reactions.js';
import { expandCommentFormListener,cancelCommentFormListener,createCommentBtnListener } from './comments.js';
import { toggleBold } from  './helpers.js';
import { showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {
  if (window.location.pathname.includes("post")) {
    expandCommentFormListener();
    cancelCommentFormListener();
    createCommentBtnListener();
  }
  if (window.location.pathname.includes("profile")) {
    toggleBold();
  }

  createPostBtnListener();

  enableReactionsIfLoggedIn();
  deletePostBtnListener();

  showLoginView(); 
});

