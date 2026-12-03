"use strict";

// The disclosure works without JavaScript. These are optional shortcuts.
const disclosure = document.getElementById("answer-disclosure");
const question = document.getElementById("question");
const next = document.getElementById("next-question");
const shortcuts = document.getElementById("keyboard-shortcuts");
if (disclosure && question && next) {
    if (shortcuts) shortcuts.hidden = false;
    question.dataset.clickable = "";
    question.addEventListener("click", event => {
        if (event.defaultPrevented || event.button !== 0 || event.ctrlKey || event.metaKey || event.shiftKey || event.altKey ||
            event.target.closest("a, button, input, select, textarea, label, summary, [contenteditable], video, audio") ||
            window.getSelection()?.toString()) return;
        next.click();
    });
    document.addEventListener("keydown", event => {
        if (event.defaultPrevented || event.repeat || event.ctrlKey || event.metaKey || event.altKey || event.shiftKey ||
            event.target.closest("a, button, input, select, textarea, summary, [contenteditable], [role='button']")) return;
        if (event.key === " ") {
            event.preventDefault();
            disclosure.open = !disclosure.open;
        } else if (event.key.toLowerCase() === "n") {
            event.preventDefault();
            next.click();
        }
    });
}
