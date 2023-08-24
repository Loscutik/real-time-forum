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
        switch (message.Type) {
            case 'fullPostAndCommentsReply':
                const showFullPostEvent = new CustomEvent('fullPostReceived', { detail: message.Payload });
                window.dispatchEvent(showFullPostEvent);
        };
    }
};

export function sendPostRequest(postId) {
    socket.send(JSON.stringify({ Type: 'fullPostAndCommentsRequest', Payload: postId.toString() }));
}