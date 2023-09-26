import { DOMElements } from "./DOMElements.js";
import WebSocketManager from "./WebSocketManager.js";
import RegisterView from "./RegisterView.js";
import LoginView from "./LoginView.js";
import DashboardView from "./DashboardView.js";

const webSocketManager = new WebSocketManager();
const loginView = new LoginView(DOMElements, switchView, webSocketManager);
const registerView = new RegisterView(DOMElements, switchView, webSocketManager);
const dashboardView = new DashboardView(DOMElements, switchView, webSocketManager);

webSocketManager.on("currentSession", handleExistingSession);
webSocketManager.on("loginReply", handleLoginReply);
webSocketManager.on("registerReply", handleRegisterReply)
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

function handleLogOut(payload) {
  if (payload.result === "success") {
    dashboardView.removeChatRecipientData();
    document.cookie = "forum_session_id=; expires=Thu, 01 Jan 1970 00:00:00 UTC; path=/;";
    loginView.showLoggedOutView();
    switchView("login");
  }
}

function handleExistingSession(payload) {
  if (payload.result !== "success") {
    return
  }

  setTimeout(() => {
    if (payload.data.User !== null) {
      handleLoginReply(payload);
    } else {
      loginView.showLoginForm();
    }
  }, 250)
}

function handleLoginReply(payload) {
  if (payload.result === "success") {
    handleSuccessfulLogin(payload);
  } else {
    loginView.handleLoginError(payload);
  }
}

function handleRegisterReply(payload) {
  if (payload.result === "success") {
    handleSuccessfulLogin(payload);
  } else {
    registerView.handleRegisterError(payload);
  }
}

function handleSuccessfulLogin(payload) {
    storeSessionAsCookie(payload.data);
    dashboardView.storeCurrentSessionUserData(payload.data.User);
    dashboardView.showUsernameInNavbar();
    switchView("dashboard");
}

function storeSessionAsCookie(data) {
  const uuid = data.User.uuid;
  const expiryTime = (new Date(data.User.expirySession)).toUTCString();
  document.cookie = `forum_session_id=${uuid}; expires=${expiryTime}`;
}