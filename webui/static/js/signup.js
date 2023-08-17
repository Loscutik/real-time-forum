import {makePostRequest} from './helpers.js';
import {cleanCreatePostFormErrors} from './post.js'

// listen for sign up button click
export const signupBtnListener = () => {
    const signupForm = document.getElementById("signupForm");
    signupForm.addEventListener("submit", function (e) {
        console.log("Here");
        e.preventDefault();
        handleSignupSubmit();
    });

    // func to send signup data to server and get response
    function handleSignupSubmit() {
        const username = document.getElementById('signupUsername').value;
        const email = document.getElementById('signupEmail').value;
        const password = document.getElementById('signupPassword').value;
        const password2 = document.getElementById('signupPassword2').value;

        if (password !== password2) {
            const errMsgField = document.getElementById("signupErrorMsg");
            errMsgField.innerHTML = "Passwords don't match";
            errMsgField.removeAttribute('hidden');
            document.getElementById('signupPassword').value = "";
            document.getElementById('signupPassword2').value = "";
            return
        };

        makePostRequest("/register",
            "email=" + encodeURIComponent(email) +
            "&username=" + encodeURIComponent(username) +
            "&password=" + encodeURIComponent(password),
            handleSignupResponse)
    }
}

function handleSignupResponse(response) {
    if (response.status === 'success') {
        // Close the signup modal and open login one
        const signupModal = bootstrap.Modal.getInstance(document.getElementById('signupModal'));
        signupModal.hide();
        const loginModalElement = document.getElementById('loginModal');
        let loginModal = bootstrap.Modal.getInstance(loginModalElement);
        if (!loginModal) {
            loginModal = new bootstrap.Modal(loginModalElement);
        }
        loginModal.show();
        const loginMsgField = document.getElementById("loginMsgField");
        loginMsgField.innerHTML = "Account created, log in to continue";
        loginMsgField.classList.remove("text-danger");
        loginMsgField.classList.add("text-success");
        loginMsgField.removeAttribute('hidden');
    } else {
        // Display an error message
        const errMsgField = document.getElementById("signupErrorMsg");
        errMsgField.innerHTML = response.error;
        errMsgField.removeAttribute('hidden');
        document.getElementById('signupPassword').value = "";
        document.getElementById('signupPassword2').value = "";
        if (response.error.startsWith("Username")) {
            document.getElementById('signupUsername').value = "";
        } else if (response.error.startsWith("Account with")) { // For emails which are already used for account
            document.getElementById('signupEmail').value = "";
        }
    }
}

// clear form fields and remove error message if signup modal is closed
export const clearSignupModalAfterClosing = () => {
    const signupModal = document.getElementById('signupModal');
    signupModal.addEventListener('hidden.bs.modal', function () {
        document.getElementById('signupForm').reset();
        document.getElementById('signupErrorMsg').setAttribute('hidden', '');
    });

    // clear form fields and remove error message if create post modal is closed
    const createPostModal = document.getElementById('createPostModal');
    createPostModal.addEventListener('hidden.bs.modal', function () {
        document.getElementById('createPostForm').reset();
        cleanCreatePostFormErrors()
    });
}

// listen for invalid email address input
export const invalidEmailListener = () => {
    let email = document.getElementById("signupEmail");
    email.addEventListener("invalid", function (e) {
        e.preventDefault();
        if (!email.validity.valid) {
            const errMsgField = document.getElementById("signupErrorMsg");
            errMsgField.innerHTML = "E-mail address is not valid";
            errMsgField.removeAttribute('hidden');
            document.getElementById('signupPassword').value = "";
            document.getElementById('signupPassword2').value = "";
            document.getElementById('signupEmail').value = "";
        }
    });
}
