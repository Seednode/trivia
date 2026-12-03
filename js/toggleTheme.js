"use strict";

(() => {
    const save = document.getElementById("set-theme");
    if (!save) return;
    const status = document.getElementById("theme-status");
    const radios = [...document.querySelectorAll('input[name="theme"]')];
    let saved = radios.find(radio => radio.checked)?.value;
    let saving = false;
    function selected() { return radios.find(radio => radio.checked)?.value; }
    function update() {
        save.disabled = saving || !selected() || selected() === saved;
    }
    radios.forEach(radio => radio.addEventListener("change", () => {
        status.textContent = selected() === saved ? "" : "Unsaved changes";
        status.dataset.state = "";
        update();
    }));
    save.addEventListener("click", async () => {
        const value = selected();
        if (saving || !value || value === saved) return;
        saving = true;
        radios.forEach(radio => { radio.disabled = true; });
        update();
        status.textContent = "Saving…";
        status.dataset.state = "";
        try {
            const response = await fetch("/settings/theme/" + encodeURIComponent(value), {method: "POST"});
            if (!response.ok) throw new Error("Unable to save");
            // Apply the saved theme without discarding unsaved category edits.
            document.getElementById("theme-stylesheet").href = "/css/" + value + ".css";
            saved = value;
            status.textContent = "Appearance saved.";
        } catch {
            status.textContent = "Could not save appearance. Please try again.";
            status.dataset.state = "error";
        } finally {
            saving = false;
            radios.forEach(radio => { radio.disabled = false; });
            update();
        }
    });
    update();
})();
