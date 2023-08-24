//Get and return actual height of navbar
export const getNavbarHeight = () => {
    const navbar = document.querySelector('.navbar');
    return navbar.offsetHeight
  }
  
//Keep categories from hiding when scrolling
export const keepCategoriesStickyTop = (navbarHeight) => {
const categoryWrapper = document.getElementById('sideCategoryWrapper');
categoryWrapper.style.top = navbarHeight + 40 + 'px';
}

//Keep online users from hiding when scrolling
export const keepOnlineUsersStickyTop = (navbarHeight) => {
const categoryWrapper = document.getElementById('sideCategoryWrapper');
const categoryWrapperHeight = categoryWrapper.offsetHeight;
const onlineUsersWrapper = document.getElementById('onlineUsersWrapper');
onlineUsersWrapper.style.top = navbarHeight + categoryWrapperHeight + 60 + 'px';
}

//Scroll to the bottom of messages in chat
export function scrollToChatBottom() {
    var chatWindow = document.getElementById("chatMessages");
    chatWindow.scrollTop = chatWindow.scrollHeight;
}