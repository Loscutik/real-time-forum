import {makePostRequest} from './helpers.js';

// listen for create post button click
export const createPostBtnListener = () => {
    //const createPostForm = document.getElementById("createPostForm"); 
    const createPostForm = document.forms.namedItem("createPostForm")

    createPostForm.addEventListener("submit", function (e) {
        const formData = new FormData(createPostForm);
        makePostRequest("/post/create",
        formData,
        handleCreatePostResponse)
        
        e.preventDefault();
        cleanCreatePostFormErrors()
        
        //submitCreatePost();
    });
}

//Function to clean error messages from create post form (But keeps input values)
export function cleanCreatePostFormErrors() {
    document.getElementById("newPostCategory").classList.remove("is-invalid")
    document.getElementById("newPostCategoryLabel").innerHTML = "Pick a category";
    document.getElementById("newPostTitle").classList.remove("is-invalid")
    document.getElementById("newPostTitleLabel").innerHTML = "Post title";
    document.getElementById("newPostText").classList.remove("is-invalid")
    document.getElementById("newPostTextLabel").innerHTML = "Post text";
}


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

export function deletePostBtnListener() {
    const deleteForm = document.querySelectorAll("#modifyPostForm");
    if (deleteForm != null) {
        for (const form of deleteForm) {
            form.addEventListener("submit", function (e) {
                e.preventDefault();
                const id = e.submitter.dataset.id;
                makePostRequest(form.action,
                    "id=" + encodeURIComponent(id), response => {
                        if (response.status === 'success') {
                            location.replace(response.redirect);
                        } else {
                            alert(response.error)
                        }
                    })
            });
        }
    }
}
