import {makePostRequest} from './helpers.js';

function handleCreatePostResponse(response) {
    if (response.status === 'success') {
        // Close the modal and reload the page
        const createPostModal = bootstrap.Modal.getInstance(document.getElementById('createPostModal'));
        createPostModal.hide();
        if (location.pathname.includes("post")) {
            locaation.replace(response.redirect)
        } else {
            location.reload();
        }
    } else {
        // Display an error message
        const errorMsg = response.error;
        if (errorMsg === "Category missing") {
            document.getElementById("newPostCategory").classList.add("is-invalid")
            document.getElementById("newPostCategoryLabel").innerHTML = "Pick a category which describes your post the most";
        } else if (errorMsg === "Title missing") {
            document.getElementById("newPostTitle").classList.add("is-invalid")
            document.getElementById("newPostTitleLabel").innerHTML = "Your post needs a title";
        } else if (errorMsg === "Text missing") {
            document.getElementById("newPostText").classList.add("is-invalid")
            document.getElementById("newPostTextLabel").innerHTML = "Add some text to your post";
        } else if (errorMsg === "Session expired") {
            alert("Your session has expired")
        }
    }
}
