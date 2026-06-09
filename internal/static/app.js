const ws = new WebSocket("ws://localhost:8080/ws");

ws.onmessage = (event) => {
    const li = document.createElement("li");
    li.innerText = event.data;

    document.getElementById("messages").appendChild(li);
};

function sendMessage() {
    const input = document.getElementById("msg");

    ws.send(input.value);

    input.value = "";
}