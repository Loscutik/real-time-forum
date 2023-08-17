
// Comments

//expand new comment form on click
export const expandCommentFormListener = () => {
    const createCommentTextbox = document.getElementById("newCommentText");
    if (createCommentTextbox != null) {
        createCommentTextbox.addEventListener("click", function () {
            expandCommentForm();
        });

        function expandCommentForm() {
            const newCommentTextbox = document.getElementById("newCommentText");
            const commentFormButtons = document.getElementById("commentFormButtons");
            newCommentTextbox.style.height = "20vh";
            commentFormButtons.classList.remove("d-none");
        }
    }
}

//close new comment form when clicking Cancel
export const cancelCommentFormListener = () => {
    const cancelNewComment = document.getElementById("cancelCreateComment");
    if (cancelNewComment != null) {
        cancelNewComment.addEventListener("click", function () {
            closeCommentForm();
        });

        function closeCommentForm() {
            const newCommentTextbox = document.getElementById("newCommentText");
            const commentFormButtons = document.getElementById("commentFormButtons");
            newCommentTextbox.style.height = "calc(3.5rem + 2px)";
            commentFormButtons.classList.add("d-none");
        }
    }
}

// listen for create comment button click
export const createCommentBtnListener = () => {
    const createCommentForm = document.getElementById("createCommentForm");
    if (createCommentForm != null) {
        createCommentForm.addEventListener("submit", function (e) {
            e.preventDefault();
            submitCreateCommentForm();
        });

        // func to send new comment data to server and get response
        function submitCreateCommentForm() {
            const postId = document.getElementById('newCommentPostId').value;
            const text = document.getElementById('newCommentText').value;

            document.getElementById("newCommentText").classList.remove("is-invalid")
            document.getElementById("newCommentTextLabel").innerHTML = "Comment text";

            makePostRequest("/comment/create",
                "postid=" + encodeURIComponent(postId) +
                "&text=" + encodeURIComponent(text),
                handleCreateCommentResponse)
        }
    }
}

function handleCreateCommentResponse(response) {
    if (response.status === 'success') {
        // Close the modal and reload the page
        location.reload();
        document.getElementById('newCommentText').value = "";

    } else {
        // Display an error message
        const errorMsg = response.error;
        if (errorMsg === "Text missing") {
            document.getElementById("newCommentText").classList.add("is-invalid")
            document.getElementById("newCommentTextLabel").innerHTML = "Add some text to your comment";
        } else if (errorMsg === "Session expired") {
            alert("Your session has expired")
        }
    }
}