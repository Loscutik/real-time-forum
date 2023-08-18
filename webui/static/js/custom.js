import { loginBtnListener, clearLoginModalAfterClosing, logoutBtnListener } from './login.js';
import {signupBtnListener, clearSignupModalAfterClosing,invalidEmailListener} from './signup.js';
import {addHoverEffectToPosts, createPostBtnListener, deletePostBtnListener} from './post.js';
import {enableReactionsIfLoggedIn} from './reactions.js';
import {expandCommentFormListener,cancelCommentFormListener,createCommentBtnListener} from './comments.js';
import {toggleBold} from  './helpers.js';

document.addEventListener('DOMContentLoaded', function () {
  if (window.location.pathname === "/" ||
    window.location.pathname.includes("profile")) {
    addHoverEffectToPosts();
    keepCategoriesStickyTop();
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
  loginBtnListener();
  logoutBtnListener();
  signupBtnListener();

  invalidEmailListener();
  clearLoginModalAfterClosing();
  clearSignupModalAfterClosing();
  enableReactionsIfLoggedIn();
  deletePostBtnListener();
});

//Keep categories from hiding when scrolling
const keepCategoriesStickyTop = () => {
  const navbar = document.querySelector('.navbar');
  const navbarHeight = navbar.offsetHeight;
  const categoryWrapper = document.querySelector('#categoryWrapper');
  categoryWrapper.style.top = navbarHeight + 40 + 'px';
}