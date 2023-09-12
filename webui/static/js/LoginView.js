export default class LoginView {
  constructor(DOMElements, switchView, webSocketManager) {
    this.DOMElements = DOMElements;
    this.switchView = switchView;
    this.webSocketManager = webSocketManager;
    this.webSocketManager.on("loginReply", this.handleLoginReply)
  }

  show() {
    this.DOMElements.loginRegisterWrapper.style.display = "block";
    this.DOMElements.loginContainer.classList.add("d-flex");
    this.DOMElements.loginContainer.style.display = "block";
    document.getElementById("loginUsername").focus();
    this.DOMElements.loginForm.addEventListener("submit", this.handleLoginFormSubmit);
    this.DOMElements.goToRegisterButton.addEventListener("click", this.handleGoToRegisterClick);
  }

  hide() {
    this.DOMElements.loginRegisterWrapper.style.display = "none";
    this.DOMElements.loginContainer.classList.remove("d-flex");
    this.DOMElements.loginContainer.style.display = "none";
    this.DOMElements.loginForm.removeEventListener("submit", this.handleLoginFormSubmit);
    this.DOMElements.goToRegisterButton.removeEventListener("click", this.handleGoToRegisterClick);
    document.getElementById("logoutSuccessMessage").setAttribute('hidden', '');
    this.unfocusLoginFields();
    this.clearLoginForm();
  }

  handleGoToRegisterClick = () => {
    this.switchView("register");
  }

  unfocusLoginFields = () => {
    document.getElementById("loginUsername").blur();
    document.getElementById('loginPassword').blur();
  }

  handleLoginFormSubmit = (event) => {
    event.preventDefault();
    const usernameField = document.getElementById("loginUsername");
    const passwordField = document.getElementById('loginPassword');

    usernameField.classList.remove("is-invalid");
    passwordField.classList.remove("is-invalid");

    const username = usernameField.value;
    const password = passwordField.value;

    if (username.trim() === "") {
      this.showLoginFormError("loginUsername", "Username missing");
      return
    } else if (password.trim() === "") {
      this.showLoginFormError("loginPassword", "Password missing");
      return
    }
    

    this.webSocketManager.sendLoginRequest(username, password);
  }

  handleLoginReply = (payload) => {
    if (payload.result === "success") {
      this.storeSessionAsCookie(payload.data);
      this.switchView("dashboard");
      document.getElementById("navbarUsername").textContent = "Welcome, " + payload.data.User.name + "!"; //TODO: Showing username could be handled in viewManager?
    } else {
      if (payload.data.startsWith("User")) {
        this.showLoginFormError("loginUsername", payload.data);
      } else {
        this.showLoginFormError("loginPassword", payload.data);
      }
    }  
  }

  storeSessionAsCookie = (data) => {
    const uuid = data.User.uuid;
    const expiryTime = (new Date(data.User.expirySession)).toUTCString();
    document.cookie = `forum_session_id=${uuid}; expires=${expiryTime}`;
  }

  showLoginFormError = (fieldID, message) => {
    document.getElementById("logoutSuccessMessage").setAttribute('hidden', '');
    const loginErrorMessageField = document.getElementById("loginErrorMessage");
    loginErrorMessageField.textContent = message;
    loginErrorMessageField.removeAttribute('hidden');
    const passwordField = document.getElementById('loginPassword');
    passwordField.value = "";
    if (fieldID === "loginUsername") {
      const usernameField = document.getElementById('loginUsername');
      usernameField.classList.add("is-invalid");
      usernameField.value = "";
      usernameField.focus();
    } else {
      passwordField.classList.add("is-invalid");
    }
  }

  clearLoginForm() {
    document.getElementById('loginForm').reset();
    const loginErrorMessageField = document.getElementById('loginErrorMessage');
    loginErrorMessageField.setAttribute('hidden', '');
    document.getElementById('loginUsername').classList.remove("is-invalid");
    document.getElementById('loginPassword').classList.remove("is-invalid");
  }

  showLoggedOutMessage() {
    document.getElementById("loginWelcomeToTxt").setAttribute('hidden', '');
    document.getElementById("logoutSuccessMessage").removeAttribute("hidden");
  }
}