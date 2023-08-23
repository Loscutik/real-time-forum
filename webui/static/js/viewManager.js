import { sendPostRequest } from "./webSocket.js"

export function addPostClickListeners() {
    document.getElementById('postsList').addEventListener('click', (event) => {
        const target = event.target.closest('.post-title, .post-text-wrapper');
        if (target) {
          const postId = target.dataset.id;
          sendPostRequest(postId);
        }
    }); 
}