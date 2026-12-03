"use strict";

(() => {
    const list = document.getElementById("category-list");
    if (!list) return;
    const boxes = [...list.querySelectorAll("input[type=checkbox]")];
    const search = document.getElementById("category-search");
    const count = document.getElementById("category-count");
    const status = document.getElementById("category-status");
    const save = document.getElementById("set-categories");
    const selectAll = document.getElementById("select-all");
    const selectNone = document.getElementById("select-none");
    const empty = document.getElementById("no-category-results");
    let saving = false;
    let saved = boxes.map(box => box.checked);
    function message(text, error = false) {
        status.textContent = text;
        status.dataset.state = error ? "error" : "";
    }
    function update() {
        const selected = boxes.filter(box => box.checked).length;
        const dirty = boxes.some((box, index) => box.checked !== saved[index]);
        count.textContent = selected + " of " + boxes.length + " selected";
        save.disabled = saving || selected === 0 || !dirty;
        if (!saving) {
            if (selected === 0) message("Select at least one category to save.", true);
            else if (dirty) message("Unsaved changes");
            else message("");
        }
    }
    function filter() {
        const query = search.value.trim().toLocaleLowerCase();
        let matches = 0;
        boxes.forEach(box => {
            const visible = box.name.toLocaleLowerCase().includes(query);
            box.closest("li").hidden = !visible;
            if (visible) matches++;
        });
        empty.hidden = matches !== 0;
    }
    search.addEventListener("input", filter);
    list.addEventListener("change", update);
    selectAll.addEventListener("click", () => {
        boxes.forEach(box => { box.checked = true; });
        update();
    });
    selectNone.addEventListener("click", () => {
        boxes.forEach(box => { box.checked = false; });
        update();
    });
    save.addEventListener("click", async () => {
        if (saving || save.disabled) return;
        const selection = boxes.map(box => box.checked);
        const categories = boxes.filter(box => box.checked).map(box => box.name);
        saving = true;
        boxes.forEach(box => { box.disabled = true; });
        selectAll.disabled = selectNone.disabled = true;
        update();
        message("Saving…");
        try {
            const response = await fetch("/settings/categories", {
                method: "POST", headers: {"Content-Type": "application/json"},
                body: JSON.stringify({categories})
            });
            if (!response.ok) throw new Error("Unable to save");
            saved = selection;
            message("Categories saved.");
        } catch {
            message("Could not save categories. Please try again.", true);
        } finally {
            saving = false;
            boxes.forEach(box => { box.disabled = false; });
            selectAll.disabled = selectNone.disabled = false;
            save.disabled = !boxes.some((box, index) => box.checked !== saved[index]);
        }
    });
    update();
})();
