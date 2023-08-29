export let DOMElements = {};

export function initializeDOMElements() {
    DOMElements = {
        loginRegisterWrapper: document.getElementById("loginRegisterWrapper"),
        
        loginContainer: document.getElementById("loginContainer"),
        goToRegisterButton: document.getElementById("goToRegisterButton"),
    
        registerContainer: document.getElementById("registerContainer"),
        ageSelectContainer: document.getElementById("registerAge"),
        passwordFieldForRegister: document.getElementById('registerPassword'),
        peekPasswordIcon: document.getElementById('togglePassword'),
        goToLoginButton: document.getElementById("goBackToLoginButton"),
    
        mainView: document.getElementById("mainContainer"),
        navBar: document.getElementById("navbar"),
        forumTitle: document.getElementById("forumTitle"),
        postsListContainer: document.getElementById("postsList"),
    
        fullPostContainer: document.getElementById("fullPostContainer"),
        fullPostTitle: document.getElementById("fullPostTitle"),
        fullPostUsername: document.getElementById("fullPostUsername"),
        fullPostCommentAmount: document.getElementById("fullPostCommentAmount"),
        fullPostCategoriesWrapper: document.getElementById("fullPostCategoriesWrapper"),
        fullPostContent: document.getElementById("fullPostContent"),
        fullPostCommentsContainer: document.getElementById("fullPostCommentsContainer"),
        arrowBackButton: document.getElementById("backBtn"),
    };
};3