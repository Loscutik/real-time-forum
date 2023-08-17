import { swapClasses } from './helpers.js';

// If user is logged in add hovering and click functionalities to reaction buttons
export const enableReactionsIfLoggedIn = () => {
    if (document.getElementById("loginStatus").getAttribute("value") === "true") {
        const reactionButtons = document.querySelectorAll('.fa-thumbs-up');

        reactionButtons.forEach(function (reactionBtn) {

            setReactionBtnBehavior(reactionBtn);

            // Click handler
            reactionBtn.addEventListener("click", async function () {
                if (reactionBtn.classList.contains("giveLike")) { //If user is giving like but has given dislike already, remove it
                    let siblingReaction = reactionBtn.parentNode.querySelector('.reaction:not(.giveLike)');
                    if (siblingReaction.dataset.selected === "true") {
                        await sendReactionRequest(siblingReaction);
                    }
                } else if (reactionBtn.classList.contains("giveDislike")) { //If user is giving dislike, but has given like already, remove it
                    let siblingReaction = reactionBtn.parentNode.querySelector('.reaction:not(.giveDislike)');
                    if (siblingReaction.dataset.selected === "true") {
                        await sendReactionRequest(siblingReaction);
                    }
                };
                await sendReactionRequest(reactionBtn); //Give new reaction
            });
        });
    }
}

//Set reaction button default state and hovering behavior
const setReactionBtnBehavior = (reactionBtn) => {
    const userSelected = reactionBtn.dataset.selected === "true";
    const toggleClasses = userSelected ? ["fa-regular", "fa-solid"] : ["fa-solid", "fa-regular"];

    // Set the initial state
    swapClasses(reactionBtn, toggleClasses[0], toggleClasses[1]);
    reactionBtn.style.cursor = "pointer";

    // Toggle on hover
    reactionBtn.addEventListener("mouseover", function () {
        swapClasses(reactionBtn, toggleClasses[1], toggleClasses[0]);
    });

    // Toggle again on mouse leave
    reactionBtn.addEventListener("mouseleave", function () {
        swapClasses(reactionBtn, toggleClasses[0], toggleClasses[1]);
    });
}

//Change state of reaction
async function sendReactionRequest(reactionBtn) {
    let userId = document.getElementById("userId").getAttribute("value");
    let postId = reactionBtn.dataset.id;

    // Create reaction data
    let reactionData = {
        userID: parseInt(userId, 10),
        postID: parseInt(postId, 10),
        reaction: reactionBtn.classList.contains("giveLike") ? true : false,
        addOrRemove: (reactionBtn.dataset.selected === "true") ? false : true,
        isPost: (reactionBtn.dataset.comment === "true") ? false : true
    };

    // Post the reaction
    return fetch('/reactions', {
        method: 'POST',
        headers: {
            'Content-Type': 'application/json'
        },
        body: JSON.stringify(reactionData)
    })
        .then(response => {
            if (!response.ok) {
                return response.json().then(error => alert(error.error));
            }
            return response.json();
        })
        .then(data => {
            // Show new likes/dislikes amount next to reaction button
            reactionBtn.nextElementSibling.innerHTML = data.reactionAmount;
            if (reactionData.addOrRemove) {
                reactionBtn.dataset.selected = "true";
            } else {
                reactionBtn.dataset.selected = "false";
            }

            setReactionBtnBehavior(reactionBtn);
        })
        .catch(error => console.error('Error:', error));
}