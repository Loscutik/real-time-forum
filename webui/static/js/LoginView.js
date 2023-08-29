// export const logoutBtnListener = () => {
//   const logoutBtn = document.getElementById("logout");
//   logoutBtn?.addEventListener("click",  (e) => {
//     makePostRequest("/logout", null, () => location.reload());
//   });
// }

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
    this.clearLoginForm();
  }

  handleGoToRegisterClick = () => {
    this.switchView("register");
  }

  handleLoginFormSubmit = (event) => {
    event.preventDefault();
    const username = document.getElementById("loginUsername").value;
    const password = document.getElementById("loginPassword").value;
    this.webSocketManager.sendLoginRequest(username, password);
  }

  handleLoginReply = (payload) => {
    if (payload.result === "success") {
      this.switchView("dashboard");
      document.getElementById("navbarUsername").textContent = "Welcome, " + payload.data.User.name + "!"; //TODO: Showing username could be handled in viewManager?
    } else {
      const loginMsgField = document.getElementById("loginMsgField");
      loginMsgField.innerHTML = payload.data;
      loginMsgField.removeAttribute('hidden');
      document.getElementById('loginPassword').value = "";
      if (payload.data.startsWith("User ")) {
        const usernameField = document.getElementById('loginUsername')
        usernameField.value = "";
        usernameField.focus();
      }
    }  
  }

  clearLoginForm() {
    document.getElementById('loginForm').reset();
    const loginMsgField = document.getElementById('loginMsgField');
    loginMsgField.setAttribute('hidden', '');
  }
}