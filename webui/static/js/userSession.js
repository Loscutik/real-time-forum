import { sendLoginRequest } from "./webSocket.js";
import { switchView } from "./viewManager.js";

//Listen for log in click, send login credentials
export const loginBtnListener = () => {
  const loginForm = document.getElementById("loginForm");
  loginForm.addEventListener("submit", function (event) {
    event.preventDefault();
    const username = document.getElementById("loginUsername").value;
    const password = document.getElementById("loginPassword").value;
    sendLoginRequest(username, password);
  });
}

//Handle login response
window.addEventListener("loginReplyReceived", function(event) {
  //TODO: Showing username could be handled in viewManager
  document.getElementById("navbarUsername").textContent = "Welcome, " + event.detail.User.name + "!";
  switchView("mainView");
});

function handleLoginResponse(response) {
  if (response.status === 'success') {
    const loginModal = bootstrap.Modal.getInstance(document.getElementById('loginModal'));
    loginModal.hide();
    location.reload();
  } else {
    // Display an error message
    const loginMsgField = document.getElementById("loginMsgField");
    loginMsgField.innerHTML = response.error;
    if (loginMsgField.classList.contains("text-success")) {
      loginMsgField.classList.remove("text-success");
      loginMsgField.classList.add("text-danger");
    }
    loginMsgField.removeAttribute('hidden');
    document.getElementById('loginPassword').value = "";
    if (response.error !== "No password entered" &&
      response.error !== "Wrong password") {
      document.getElementById('loginUsername').value = "";
    }
  }
};

// clear form fields and remove error message if login modal is closed
export const clearLoginModalAfterClosing = () => {
  const loginModal = document.getElementById('loginModal');
  loginModal.addEventListener('hidden.bs.modal', function () {
    document.getElementById('loginForm').reset();
    const loginMsgField = document.getElementById('loginMsgField');
    loginMsgField.setAttribute('hidden', '');
    if (loginMsgField.classList.contains("text-success")) {
      loginMsgField.classList.remove("text-success");
      loginMsgField.classList.add("text-danger");
    }
  });
}

export const logoutBtnListener = () => {
  const logoutBtn = document.getElementById("logout");
  logoutBtn?.addEventListener("click",  (e) => {
    makePostRequest("/logout", null, () => location.reload());
  });

}
