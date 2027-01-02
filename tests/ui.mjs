// Waits until the update button of the theme shows one of the texts, and presses it on request.
// Usage: node ui.mjs "TEXT|OTHER TEXT" [press], or node ui.mjs --theme NAME to press a theme
const [texts, press] = process.argv.slice(2);

async function evaluate(address, expression) {
    const socket = new WebSocket(address);
    await new Promise((resolve, reject) => {
        socket.onopen = resolve;
        socket.onerror = reject;
    });
    const answer = new Promise(resolve => (socket.onmessage = event => resolve(JSON.parse(event.data))));
    socket.send(JSON.stringify({ id: 1, method: "Runtime.evaluate", params: { expression } }));
    const { result } = await answer;
    socket.close();
    return result.result.value;
}

const expression = texts === "--theme" ? `(() => {
    const button = document.querySelector(".p3-themes button[data-p3-theme=${press}]");
    button?.click();
    return button ? "found: " + button.title : "no themes";
})()` : `(() => {
    const box = document.querySelector(".p3-update:not([hidden])");
    if (!box) return "no button, " + location.href + " " + document.querySelector(".side")?.innerText.slice(-80);
    if (![...document.fonts].some(font => font.family === "P3R" && font.status === "loaded")) return "the font is not loaded";
    const found = ${JSON.stringify(texts.split("|"))}.some(text => box.innerText.includes(text));
    if (found && ${press === "press"}) box.querySelector("button").click();
    return (found ? "found: " : "") + box.innerText;
})()`;

let last = "";
for (let attempt = 0; attempt < 90; attempt++) {
    try {
        const pages = await (await fetch("http://127.0.0.1:9333/json")).json();
        for (const page of pages.filter(({ url }) => !url.includes("#/overlay"))) {
            last = await evaluate(page.webSocketDebuggerUrl, expression);
            if (last?.startsWith("found: ")) {
                console.log(`ok: ${last.replace(/\s+/g, " ")}`);
                process.exit(0);
            }
        }
    } catch (error) {
        last = String(error);
    }
    await new Promise(resolve => setTimeout(resolve, 500));
}
console.log(last);
process.exit(1);
