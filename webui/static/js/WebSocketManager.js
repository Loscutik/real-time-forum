export default class WebSocketManager {
    constructor() {
        this.socket = new WebSocket("ws://" + document.location.host + "/ws");
        this.initialize();
        this.eventListeners = {};
    }

    on(event, callback) {
        if (!this.eventListeners[event]) {
            this.eventListeners[event] = [];
        }
        this.eventListeners[event].push(callback);
    }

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

    sendPostRequest(postId) {
        socket.send(JSON.stringify({ Type: 'fullPostAndCommentsRequest', Payload: postId }));
    }
}