export function createConnection() {
    const conn = new WebSocket("ws://" + document.location.host + "/chatws/");
    conn.onclose = function (evt) {
        console.log("Websocket connection closed")
    };
    conn.onmessage = function (evt) {
        var messages = evt.data.split('\n');
        for (var i = 0; i < messages.length; i++) {
            var item = document.createElement("div");
            item.innerText = messages[i];
        }
    };
}

export function scrollToChatBottom() {
    var chatWindow = document.getElementById("chatMessages");
    chatWindow.scrollTop = chatWindow.scrollHeight;
}