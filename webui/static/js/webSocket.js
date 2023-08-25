let socket;

export function initializeWebSocket() {
    socket = new WebSocket("ws://" + document.location.host + "/ws"); //TODO: This could also be in the beginning of this file, so connection is automatically established

    socket.onopen = function() {
        console.log("Websocket connection established")
    }

    socket.onclose = function() {
        console.log("Websocket connection closed")
    };

    socket.onmessage = function(event) {
        const message = JSON.parse(event.data);
        switch (message.type) {
            case 'fullPostAndCommentsReply':
                const showFullPostEvent = new CustomEvent('fullPostReceived', { detail: message.payload });
                window.dispatchEvent(showFullPostEvent);
                break;
            case 'loginReply':
                const loginReplyReceived = new CustomEvent('loginReplyReceived', { detail: message.payload });
                window.dispatchEvent(loginReplyReceived);
                break;
        };
    }
};

export function sendLoginRequest(username, password) {
    socket.send(JSON.stringify({ Type: 'loginRequest', Payload: { "username": username, "password": password } }));
}

export function sendPostRequest(postId) {
    socket.send(JSON.stringify({ Type: 'fullPostAndCommentsRequest', Payload: postId.toString() }));
}