export default class WebSocketManager {
    constructor() {
        this.socket = new WebSocket("ws://" + document.location.host + "/ws");
        this.initialize();
        this.eventListeners = {};
    }

    //Function to register callback functions for incoming messages (by message type)
    on(event, callback) {
        if (!this.eventListeners[event]) {
            this.eventListeners[event] = [];
        }
        this.eventListeners[event].push(callback);
    }

    //If message is received, executes all functions which are binded to given message type
    emit(event, data) {
        if (this.eventListeners[event]) {
            this.eventListeners[event].forEach(callback => callback(data));
        }
    }

    initialize() {
        this.socket.onopen = () => console.log("Websocket connection established");
        this.socket.onclose = () => console.log("Websocket connection closed");
        this.socket.onmessage = this.handleMessage;
    }

    //If receiving message, parse it and send to execute with binded functions
    handleMessage = (event) => {
        const message = JSON.parse(event.data);
        console.log(message);
        this.emit(message.type, message.payload);
    }

    sendLoginRequest(username, password) {
        this.socket.send(JSON.stringify({ Type: 'loginRequest', Payload: { "username": username, "password": password } }));
    }

    sendRegisterRequest(username, firstName, lastName, birthDate, gender, email, password) {
        this.socket.send(JSON.stringify({ 
            Type: 'registerRequest', 
            Payload: {
                "username": username,
                "firstName": firstName,
                "lastName": lastName,
                "dateBirth": birthDate,
                "gender": gender,
                "email": email,
                "password": password
            }}));
    }

    sendFullPostRequest(postId) {
        this.socket.send(JSON.stringify({ Type: 'fullPostAndCommentsRequest', Payload: postId }));
    }

    sendCreateNewPostRequest(postTheme, postText, postCategories) {
        this.socket.send(JSON.stringify({ Type: 'newPostRequest', Payload: { "theme": postTheme, "text": postText, "categoriesID": postCategories } }));
    }

    sendLogOutRequest() {
        this.socket.send(JSON.stringify({ Type: 'logoutRequest' }));
    }

    sendGetPostsPortionRequest(afterID, amount) {
        this.socket.send(JSON.stringify({ Type: 'PostsPortionRequest', Payload: { "afterID": afterID, "numbers": amount } }))
    }

    sendNewCommentSubmit(postID, text) {
        this.socket.send(JSON.stringify({ Type: 'newCommentRequest', Payload: { "post_id": postID, "text": text } }));
    }

    sendOnlineUsersRequest() {
        this.socket.send(JSON.stringify({ Type: 'onlineUsersRequest' }));
    }

    sendOpenChatRequest(recipientUsername) {
        this.socket.send(JSON.stringify({ Type: 'openChatRequest', Payload: recipientUsername }));
    }

    sendCloseChatRequest() {
        this.socket.send(JSON.stringify({ Type: 'closeChatRequest' }));
    }

    sendChatMessage(date, messageText) {
        this.socket.send(JSON.stringify({ Type: 'sendMessageToOpendChat', Payload: { "date": date, "messageText": messageText } }));
    }
}