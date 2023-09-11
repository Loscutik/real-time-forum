import { DOMElements } from "./DOMElements.js";
import WebSocketManager from "./WebSocketManager.js";
import RegisterView from "./RegisterView.js";
import LoginView from "./LoginView.js";
import DashboardView from "./DashboardView.js";

const webSocketManager = new WebSocketManager();
const loginView = new LoginView(DOMElements, switchView, webSocketManager);
const registerView = new RegisterView(DOMElements, switchView, webSocketManager);
const dashboardView = new DashboardView(DOMElements, switchView, webSocketManager);

webSocketManager.on("logoutReply", handleLogOut);

const views = {
  login: loginView,
  register: registerView,
  dashboard: dashboardView,
};

let currentView = views["login"];

function switchView(newView) {
  currentView.hide();
  currentView = views[newView];
  currentView.show();
}

export function showLoginView() {
  views["login"].show();
}

function handleLogOut(event) {
  if (event.result === "success") {
    document.cookie = "forum_session_id=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;";
    loginView.showLoggedOutMessage();
    switchView("login");
  }
}