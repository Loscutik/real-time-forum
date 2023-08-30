// import { initializeDOMElements } from './DOMElements.js';
import {signupBtnListener,invalidEmailListener} from './signup.js';
import {addHoverEffectToPosts, createPostBtnListener, deletePostBtnListener} from './post.js';
import {enableReactionsIfLoggedIn} from './reactions.js';
import {expandCommentFormListener,cancelCommentFormListener,createCommentBtnListener} from './comments.js';
import {toggleBold} from  './helpers.js';
import { getNavbarHeight, keepCategoriesStickyTop, keepOnlineUsersStickyTop, scrollToChatBottom } from './layoutHelpers.js'
import { addPostClickListeners, showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {
  if (window.location.pathname === "/" ||
    window.location.pathname.includes("profile")) {
    addHoverEffectToPosts();
    const navbarHeight = getNavbarHeight();
    keepCategoriesStickyTop(navbarHeight);
    keepOnlineUsersStickyTop(navbarHeight);
  }
  if (window.location.pathname.includes("post")) {
    expandCommentFormListener();
    cancelCommentFormListener();
    createCommentBtnListener();
  }
  if (window.location.pathname.includes("profile")) {
    toggleBold();
  }

  createPostBtnListener();
  signupBtnListener();

  // invalidEmailListener();
  enableReactionsIfLoggedIn();
  deletePostBtnListener();

  // initializeDOMElements();
  showLoginView(); 
  addPostClickListeners(); //TODO Move to separate views js file
  scrollToChatBottom(); //TODO Move to separate views js file
});

