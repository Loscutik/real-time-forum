import { loginBtnListener, clearLoginModalAfterClosing, logoutBtnListener } from './login.js';
import {signupBtnListener, clearSignupModalAfterClosing,invalidEmailListener} from './signup.js';
import {addHoverEffectToPosts, createPostBtnListener, deletePostBtnListener} from './post.js';
import {enableReactionsIfLoggedIn} from './reactions.js';
import {expandCommentFormListener,cancelCommentFormListener,createCommentBtnListener} from './comments.js';
import {toggleBold} from  './helpers.js';
import { createConnection, scrollToChatBottom } from './chat.js'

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
  loginBtnListener();
  logoutBtnListener();
  signupBtnListener();

  invalidEmailListener();
  clearLoginModalAfterClosing();
  clearSignupModalAfterClosing();
  enableReactionsIfLoggedIn();
  deletePostBtnListener();

  scrollToChatBottom();
  // createConnection();
});

const getNavbarHeight = () => {
  const navbar = document.querySelector('.navbar');
  return navbar.offsetHeight
}

//Keep categories from hiding when scrolling
const keepCategoriesStickyTop = (navbarHeight) => {
  const categoryWrapper = document.querySelector('#categoryWrapper');
  categoryWrapper.style.top = navbarHeight + 40 + 'px';
}

//Keep online users from hiding when scrolling
const keepOnlineUsersStickyTop = (navbarHeight) => {
  const categoryWrapper = document.getElementById('categoryWrapper');
  const categoryWrapperHeight = categoryWrapper.offsetHeight;
  const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
  onlineUsersWrapper.style.top = navbarHeight + categoryWrapperHeight + 60 + 'px';
}