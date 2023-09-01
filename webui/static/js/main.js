import { enableReactionsIfLoggedIn } from './reactions.js';
import { expandCommentFormListener,cancelCommentFormListener,createCommentBtnListener } from './comments.js';
import { showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {
  if (window.location.pathname.includes("post")) {
    expandCommentFormListener();
    cancelCommentFormListener();
    createCommentBtnListener();
  }

  enableReactionsIfLoggedIn();

  showLoginView(); 
});

