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
