import { enableReactionsIfLoggedIn } from './reactions.js';
import { showLoginView } from "./RootViewManager.js"

document.addEventListener('DOMContentLoaded', function () {

  enableReactionsIfLoggedIn();

  showLoginView(); 
});



