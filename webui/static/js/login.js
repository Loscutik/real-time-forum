import { makePostRequest } from './helpers.js';

// listen for log in button click
export const loginBtnListener = () => {
  const loginForm = document.getElementById("loginForm");
  loginForm.addEventListener("submit", function (e) {
    e.preventDefault();
    makePostRequest("/login", new FormData(loginForm), handleLoginResponse);
   // handleLoginSubmit();
  });

  // func to send login data to server and get response
  function handleLoginSubmit() {

    const username = document.getElementById('loginUsername').value;
    const password = document.getElementById('loginPassword').value;

    makePostRequest("/login", "username=" + encodeURIComponent(username) +
      "&password=" + encodeURIComponent(password), handleLoginResponse);
  }
}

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
  logoutBtn.addEventListener("click",  (e) => {
    makePostRequest("/logout", null, () => location.reload());
  });

}
