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