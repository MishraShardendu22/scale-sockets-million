const ws = new WebSocket(`ws://${location.host}/ws`);

console.log("Current host:", location.host);

ws.onopen = () => {
    console.log("connected");
};

ws.onmessage = (event) => {
    const li = document.createElement("li");
    li.innerText = event.data;
    document.getElementById("messages").appendChild(li);
};

ws.onclose = () => {
    console.log("disconnected");
};

function sendMessage() {
    const input = document.getElementById("msg");

    if (!input.value) {
        return;
    }

    ws.send(input.value);
    input.value = "";
}