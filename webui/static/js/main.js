import { enableReactionsIfLoggedIn } from './reactions.js';
import { showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {

  enableReactionsIfLoggedIn();

  const possibleSession = checkIfSessionMayExist();
  showLoginView(possibleSession); 
});

function checkIfSessionMayExist() {
  const allCookies = document.cookie.split("; ");

  return allCookies.some((cookie) => {
    const cookieNameValuePair = cookie.split("=");
    return decodeURIComponent(cookieNameValuePair[0]) === "forum_session_id";
  })
}