import { enableReactionsIfLoggedIn } from './reactions.js';
import { showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {

  enableReactionsIfLoggedIn();

  showLoginView(); 
});

// TODO: Redundant func, delete if doesn't become useful again
// function checkIfSessionMayExist() {
//   const allCookies = document.cookie.split("; ");

//   return allCookies.some((cookie) => {
//     const cookieNameValuePair = cookie.split("=");
//     return decodeURIComponent(cookieNameValuePair[0]) === "forum_session_id";
//   })
// }