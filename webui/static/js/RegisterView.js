export default class RegisterView {
    constructor(DOMElements, switchView, webSocketManager) {
        this.DOMElements = DOMElements;
        this.switchView = switchView;
        this.webSocketManager = webSocketManager;
        this.webSocketManager.on("registerReply", this.handleRegisterReply)
    }

    show() {
      this.DOMElements.loginRegisterWrapper.style.display = "block";
      this.DOMElements.registerContainer.classList.add("d-flex");
      this.DOMElements.registerContainer.style.display = "block";
      document.getElementById("registerUsername").focus();
      if (document.getElementById("registerBirthDay").children.length === 1) {
        this.createBirthdayOptions();
      }
      this.DOMElements.registerForm.addEventListener("submit", this.handleRegisterFormSubmit);
      this.DOMElements.goToLoginButton.addEventListener("click", this.handleGoToLoginClick);
      this.enablePeekPassword();
    }

    hide() {
      this.DOMElements.loginRegisterWrapper.style.display = "none";
      this.DOMElements.registerContainer.classList.remove("d-flex");
      this.DOMElements.registerContainer.style.display = "none";
      this.DOMElements.registerForm.removeEventListener("submit", this.handleRegisterFormSubmit);
      this.DOMElements.goToLoginButton.removeEventListener("click", this.handleGoToLoginClick);
      this.disablePeekPassword();
      this.clearRegisterForm();
    }

    handleGoToLoginClick = () => {
      this.switchView("login");
    }

    handleRegisterFormSubmit = (event) => {
      event.preventDefault();

      const birthDateDay = document.getElementById("registerBirthDay").value;
      const birthDateMonth = document.getElementById("registerBirthMonth").value;
      const birthDateYear = document.getElementById("registerBirthYear").value;

      const registerFormData = {
        username: document.getElementById("registerUsername").value,
        firstName: document.getElementById("registerFirstName").value,
        lastName: document.getElementById("registerLastName").value,
        birthDate: birthDateYear + "-" + birthDateMonth + "-" + birthDateDay,
        gender: document.getElementById("registerGender").value,
        email: document.getElementById("registerEmail").value,
        password: this.DOMElements.passwordFieldForRegister.value,
      }

      const error = this.validateRegisterFormData(registerFormData);

      if (error) {
        this.showError(error.field, error.message);
        return;
      }

      this.webSocketManager.sendRegisterRequest(registerFormData.username, 
                                                registerFormData.firstName, 
                                                registerFormData.lastName, 
                                                registerFormData.birthDate, 
                                                registerFormData.gender, 
                                                registerFormData.email, 
                                                registerFormData.password);
    }

    validateRegisterFormData = (formData) => {
      if (formData.username.trim() === "") {
        return { field: "registerUsername", message: "Username missing" };
      }
      return null;
    }

    showError = (fieldID, message) => {
      document.getElementById(fieldID).classList.add("is-invalid");
      document.getElementById("registerTitle").style.marginBottom = "-1vh";
      const registerErrorMessageField = document.getElementById("registerErrorMessage");
      registerErrorMessageField.removeAttribute('hidden');
      registerErrorMessageField.textContent = message;
    }

    resetInvalidFormFields() {
      
    }

    handleRegisterReply = (payload) => {
      if (payload.result === "success") {

      } else {
        document.getElementById("registerTitle").style.marginBottom = "-1vh";
        const registerErrorMessageField = document.getElementById("registerErrorMessage");
        registerErrorMessageField.removeAttribute('hidden');
        registerErrorMessageField.textContent = payload.data;
      }
    }

    //Create option elements for choosing a birthday
    createBirthdayOptions() {
        const birthDayContainer = document.getElementById("registerBirthDay");
        for (let i = 1; i<=31; i++) {
          const dateOption = document.createElement("option");
          dateOption.value = i;
          if (i < 10) {
            dateOption.value = "0" + dateOption.value;
          }
          dateOption.textContent = i;
          birthDayContainer.appendChild(dateOption);
        }
      
        const birthMonthContainer = document.getElementById("registerBirthMonth");
        const months = ["January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"];
        for (let i = 1; i<=12; i++) {
          const monthOption = document.createElement("option");
          monthOption.value = i;
          if (i < 10) {
            monthOption.value = "0" + monthOption.value;
          }
          monthOption.textContent = months[i-1];
          birthMonthContainer.appendChild(monthOption);
        }
      
        const birthYearContainer = document.getElementById("registerBirthYear");
        for (let i = 2009; i >= 1923; i--) {
          const yearOption = document.createElement("option");
          yearOption.value = i;
          yearOption.textContent = i;
          birthYearContainer.appendChild(yearOption);
        }
    }

    //Helper function to enable and disable peeking password field when registering
    togglePasswordFieldPeeking = (action) => {
        if (action === 'show') {
          this.DOMElements.passwordFieldForRegister.type = 'text';
        } else if (action === 'hide') {
          this.DOMElements.passwordFieldForRegister.type = 'password';
        }
    }

    enablePeekPassword = () => {
        // Attach listeners as properties of the DOM element
        this.DOMElements.peekPasswordIcon.showPassword = () => this.togglePasswordFieldPeeking('show');
        this.DOMElements.peekPasswordIcon.hidePassword = () => this.togglePasswordFieldPeeking('hide');
    
        this.DOMElements.peekPasswordIcon.addEventListener('mouseover', this.DOMElements.peekPasswordIcon.showPassword);
        this.DOMElements.peekPasswordIcon.addEventListener('mouseout', this.DOMElements.peekPasswordIcon.hidePassword);
    }

    disablePeekPassword = () => {
        this.DOMElements.peekPasswordIcon.removeEventListener('mouseover', this.DOMElements.peekPasswordIcon.showPassword);
        this.DOMElements.peekPasswordIcon.removeEventListener('mouseout', this.DOMElements.peekPasswordIcon.hidePassword);
    }

    clearRegisterForm() {
        document.getElementById('registerForm').reset();
        document.getElementById("registerErrorMessage").setAttribute('hidden', '');
        document.getElementById("registerTitle").style.marginBottom = "0.5vh";
    }
}