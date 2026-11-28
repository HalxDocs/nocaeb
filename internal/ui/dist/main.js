"use strict";
const list = document.querySelector("#events");
const detail = document.querySelector("#detail");
const input = document.querySelector("#seq");
const button = document.querySelector("#explain");
if (!list || !detail || !input || !button) {
    throw new Error("ui elements are missing");
}
async function load() {
    const response = await fetch("/api/trace");
    const events = (await response.json());
    list.replaceChildren();
    for (const event of events) {
        const item = document.createElement("li");
        item.textContent = `#${event.seq} tick=${event.tick} ${event.type}`;
        item.addEventListener("click", () => {
            input.value = String(event.seq);
            void explain();
        });
        list.appendChild(item);
    }
}
async function explain() {
    const seq = Number(input.value);
    if (!Number.isInteger(seq) || seq < 1) {
        detail.textContent = "Enter an event number.";
        return;
    }
    const response = await fetch(`/api/explain?seq=${seq}`);
    if (!response.ok) {
        detail.textContent = await response.text();
        return;
    }
    const chain = (await response.json());
    detail.textContent = chain
        .map((event) => `#${event.seq} tick=${event.tick} ${event.type}`)
        .join("\n");
}
button.addEventListener("click", () => void explain());
void load();
