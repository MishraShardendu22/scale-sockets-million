const protocol = location.protocol === "https:" ? "wss" : "ws";
const ws = new WebSocket(`${protocol}://${location.host}/ws`);

const input = document.getElementById("msg");
const messages = document.getElementById("messages");

ws.onopen = () => {
    console.log("connected");
};

ws.onmessage = (event) => {
    const li = document.createElement("li");
    li.innerText = event.data;
    messages.appendChild(li);
};

ws.onclose = () => {
    console.log("disconnected");
};

ws.onerror = (err) => {
    console.error(err);
};

function sendMessage() {
    const value = input.value.trim();
    if (!value) {
        return;
    }

    ws.send(value);
    input.value = "";
}

input.addEventListener("keydown", (event) => {
    if (event.key === "Enter") {
        sendMessage();
    }
});