import { sendPostRequest } from "./webSocket.js"

const DOMElements = {
  postsListContainer: document.getElementById("postsList"),
  fullPostContainer: document.getElementById("fullPostContainer"),
  fullPostTitle: document.getElementById("fullPostTitle"),
  fullPostUsername: document.getElementById("fullPostUsername")
}

const views = { //TODO: Needs rework
  postsList: {
    show: function() {
      document.getElementById('postsContainer').style.display = 'block';
      // Attach event listeners specific to this view
      this.listeners();
    },
    hide: function() {
      document.getElementById('postsContainer').style.display = 'none';
    },
    listeners: function() {
      // Event listeners specific to this view
      document.getElementById('postsContainer').addEventListener('click', handlePostClick);
    }
  },
  fullPost: {
    show: function() {
      document.getElementById('fullPostContainer').style.display = 'block';
      // Attach event listeners specific to this view
      this.listeners();
    },
    hide: function() {
      document.getElementById('fullPostContainer').style.display = 'none';
    },
    listeners: function() {
      // Event listeners specific to this view
    }
  },
};

function switchView(viewName) {
  // Hide all views
  Object.keys(views).forEach((key) => views[key].hide());

  // Show the requested view
  views[viewName].show();
}

export function addPostClickListeners() {
    document.getElementById('postsList').addEventListener('click', (event) => {
        const target = event.target.closest('.post-title, .post-text-wrapper');
        if (target) {
          const postId = target.dataset.id;
          sendPostRequest(postId);
        }
    }); 
}

window.addEventListener("fullPostReceived", function(event) {
  const data = event.detail;
  DOMElements.fullPostTitle.textContent = data.Theme; //TODO: Fill up other fields
  DOMElements.fullPostUsername.textContent = data.Message.Author.Name; //TODO: Simplify data parsing (to avoid Message.Author.Name.So-on)?
  DOMElements.postsListContainer.style.display = "none"; //TODO: Move view change to switchView function
  DOMElements.fullPostContainer.style.display = "block";
})