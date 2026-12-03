"use strict";

(() => {
    const toggle = document.getElementById("show-navigation");
    const status = document.getElementById("navigation-status");
    if (!toggle || !status) return;

    let saved = toggle.checked;
    toggle.addEventListener("change", async () => {
        const enabled = toggle.checked;
        toggle.disabled = true;
        status.dataset.state = "";
        status.textContent = "Saving…";
        try {
            const response = await fetch("/settings/navigation/" + (enabled ? "on" : "off"), {method: "POST"});
            if (!response.ok) throw new Error("Unable to save");
            saved = enabled;
            status.textContent = "Saved.";
        } catch {
            toggle.checked = saved;
            status.dataset.state = "error";
            status.textContent = "Could not save navigation setting.";
        } finally {
            toggle.disabled = false;
        }
    });
})();
