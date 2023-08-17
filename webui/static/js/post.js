import {makePostRequest} from './helpers.js';

// func to make post text and title change color when hovering on either one
export const addHoverEffectToPosts = () => {
    const postTitles = document.querySelectorAll('.post-title');
    const postPreviews = document.querySelectorAll('.card-body');

    postTitles.forEach(function (postTitle) {
        postTitle.addEventListener('mouseover', function () {
            const leftSection = postTitle.parentNode;
            const postHeader = leftSection.parentNode;
            const postText = postHeader.parentNode.querySelector('.card-body');
            postText.classList.add('hovered');
        });

        postTitle.addEventListener('mouseout', function () {
            const leftSection = postTitle.parentNode;
            const postHeader = leftSection.parentNode;
            const postText = postHeader.parentNode.querySelector('.card-body');
            postText.classList.remove('hovered');
        });
    });

    postPreviews.forEach(function (postPreview) {
        postPreview.addEventListener('mouseover', function () {
            const postHeader = postPreview.parentNode.querySelector('.card-header');
            const leftSection = postHeader.querySelector('.left-section');
            const postTitle = leftSection.querySelector('.post-title');
            postTitle.classList.add('hovered');
        });

        postPreview.addEventListener('mouseout', function () {
            const postHeader = postPreview.parentNode.querySelector('.card-header');
            const leftSection = postHeader.querySelector('.left-section');
            const postTitle = leftSection.querySelector('.post-title');
            postTitle.classList.remove('hovered');
        });
    });
}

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

    // func to send new post data to server and get response
    function submitCreatePost() {
        const category = Array.from(document.getElementById('newPostCategory').selectedOptions).map(({ value }) => value);
        const title = document.getElementById('newPostTitle').value;
        const text = document.getElementById('newPostText').value;
console.log(category, title, text);
        cleanCreatePostFormErrors()

        makePostRequest("/post/create",
            "categoriesID=" + encodeURIComponent(category) +
            "&title=" + encodeURIComponent(title) +
            "&text=" + encodeURIComponent(text),
            handleCreatePostResponse)
    }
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
