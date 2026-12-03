"use strict";

(() => {
    const disclosure = document.getElementById("answer-disclosure");
    const previous = document.getElementById("previous-question");
    const next = document.getElementById("next-question");
    const surface = document.getElementById("main");
    const buttons = document.getElementById("navigation-buttons");
    const guide = document.getElementById("navigation-guide");
    const answer = document.getElementById("answer");
    const popup = document.getElementById("answer-popup");
    const summary = document.getElementById("toggle-answer");
    if (!previous || !next || !surface) return;
    const cardMode = surface.dataset.mode === "card";
    if (!cardMode && (!disclosure || !answer || !popup || !summary)) return;

    document.body.classList.add("edge-navigation");

    if (!cardMode) {
        document.body.classList.add("answer-enhanced");
        // Nonmodal: header links remain available.
        popup.setAttribute("role", "dialog");
        popup.setAttribute("aria-label", "Answer");
        popup.tabIndex = -1;
    }

    const guideKey = "trivia.guideSeen.v1";
    function restoreGuide() {
        try {
            if (sessionStorage.getItem(guideKey) === "1") guide?.classList.add("guide-dimmed");
        } catch {
            // Fading still works for the current page without storage.
        }
    }
    function dimGuide() {
        if (!guide || guide.classList.contains("guide-dimmed")) return;
        guide.classList.add("guide-dimmed");
        try { sessionStorage.setItem(guideKey, "1"); } catch {}
    }
    restoreGuide();

    let focusBeforeAnswer = null;
    function setAnswer(open) {
        if (cardMode || open === disclosure.open) return;
        if (open) focusBeforeAnswer = document.activeElement;
        disclosure.open = open;
        if (open) {
            popup.focus({preventScroll: true});
        } else if (popup.contains(document.activeElement)) {
            if (focusBeforeAnswer && focusBeforeAnswer !== document.body) {
                focusBeforeAnswer.focus({preventScroll: true});
            } else {
                popup.blur();
            }
        }
    }

    // Keep the native disclosure available to keyboard/assistive technology.
    summary?.addEventListener("click", event => {
        if (event.defaultPrevented) return;
        event.preventDefault();
        dimGuide();
        setAnswer(!disclosure.open);
    });

    // The URL remains the server's canonical question URL. Keep the trail
    // in this tab only; a history entry records its position for reloads
    // and browser Back/Forward. Never use browser Back to leave the app.
    const storageKey = cardMode ? "trivia.cardTrail.v1" : "trivia.questionTrail.v1";
    const drawURL = cardMode ? "/card" : "/";
    const entryKey = cardMode ? "triviaCard" : "triviaQuestion";
    const routePattern = cardMode ? /^\/card\/[^/?#]+$/ : /^\/q\/[^/?#]+$/;
    const isQuestionURL = url => typeof url === "string" && routePattern.test(url);
    const validTrail = value => value && typeof value.id === "string" &&
        Array.isArray(value.urls) && value.urls.length > 0 && value.urls.every(isQuestionURL);
    let trail;
    let index;
    let navigating = false;
    let storageAvailable = true;

    function readTrail() {
        try {
            const data = JSON.parse(sessionStorage.getItem(storageKey));
            return validTrail(data) ? data : null;
        } catch {
            return null;
        }
    }

    function writeTrail(value) {
        try {
            sessionStorage.setItem(storageKey, JSON.stringify(value));
            return true;
        } catch {
            storageAvailable = false;
            return false;
        }
    }

    function freshTrail() {
        return {id: Date.now().toString(36) + Math.random().toString(36).slice(2), urls: [location.pathname]};
    }

    function entryMatches(entry, saved) {
        return entry && saved && entry.id === saved.id &&
            Number.isInteger(entry.index) && saved.urls[entry.index] === location.pathname;
    }

    function matchesPending(pending, saved) {
        if (!pending || !Number.isInteger(pending.index) ||
            Date.now() - pending.time > 30000 || pending.index < 0 ||
            pending.index > saved.urls.length) return false;
        if (pending.target === drawURL) {
            if (pending.index !== saved.urls.length) return false;
        } else if (saved.urls[pending.index] !== location.pathname ||
            pending.target !== location.pathname) return false;
        // Referrer can be suppressed by the browser; when present, check
        // that the navigation originated at the recorded question.
        return !document.referrer || document.referrer === pending.source;
    }

    function syncControls() {
        // Read the saved preference again when a page is restored from BFCache.
        // A blocked cookie API falls back to the server-rendered visibility.
        if (buttons && guide) {
            try {
                buttons.hidden = !document.cookie.split(";").some(cookie => cookie.trim() === "showNavigationButtons=on");
            } catch {
                // Keep the server-rendered preference.
            }
            guide.hidden = !buttons.hidden;
        }
        previous.disabled = !storageAvailable || index <= 0;
        clearEdgeHint();
        next.href = storageAvailable && index + 1 < trail.urls.length ? trail.urls[index + 1] : drawURL;
    }

    function rememberEntry() {
        try {
            history.replaceState({...history.state, [entryKey]: {id: trail.id, index}}, "");
        } catch {
            // The controls still work when history state is unavailable.
        }
    }

    function initialize() {
        navigating = false;
        if (!isQuestionURL(location.pathname)) {
            trail = freshTrail();
            trail.urls = [];
            index = -1;
            storageAvailable = false;
            syncControls();
            return;
        }
        const saved = readTrail();
        const entry = history.state?.[entryKey];
        if (entryMatches(entry, saved)) {
            trail = saved;
            index = entry.index;
        } else if (!entry && saved && matchesPending(saved.pending, saved)) {
            trail = saved;
            index = saved.pending.index;
            if (saved.pending.target === drawURL) trail.urls.push(location.pathname);
        } else {
            trail = freshTrail();
            index = 0;
        }
        delete trail.pending;
        writeTrail(trail);
        rememberEntry();
        syncControls();
    }

    function navigate(direction) {
        dimGuide();
        if (navigating) return;
        const targetIndex = index + direction;
        if (targetIndex < 0 || (direction < 0 && !storageAvailable)) return;
        const target = storageAvailable ? (trail.urls[targetIndex] || drawURL) : drawURL;
        navigating = true;
        clearEdgeHint();
        if (storageAvailable) {
            writeTrail({...trail, pending: {
                index: targetIndex, target, source: location.href, time: Date.now()
            }});
        }
        location.assign(target);
    }

    initialize();
    // BFCache restores old DOM and JS state; resync against the latest trail.
    window.addEventListener("pageshow", event => {
        if (event.persisted) {
            initialize();
            setAnswer(false);
            restoreGuide();
        }
    });

    previous.addEventListener("click", () => navigate(-1));
    next.addEventListener("click", event => {
        // Preserve normal link behavior for opening in another tab/window.
        if (event.defaultPrevented || event.button !== 0 || event.ctrlKey ||
            event.metaKey || event.shiftKey || event.altKey) return;
        event.preventDefault();
        navigate(1);
    });

    const editable = "input, select, textarea, [contenteditable], [role='textbox'], [role='slider'], [role='spinbutton'], video, audio";
    const interactive = "a, button, label, [role='button'], pre, table, " + editable;
    // Card rows are native summaries, so horizontal swipes can start on the
    // question itself. Other interactive content still keeps native behavior.
    const swipeExcluded = interactive + (cardMode ? ", summary:not(.trivia-row-question)" : ", summary");
    let suppressClickUntil = 0;
    let pointerStart = null;

    // Hit-test the viewport's outer 10% in the play area. Do not place an
    // invisible element over the page: native controls and scrolling keep
    // receiving events, and the same surface supports taps and swipes.
    function edgeDirection(event) {
        if (!event.target.closest?.("#main") ||
            event.target.closest?.(interactive + ", summary") ||
            !Number.isFinite(event.clientX)) return 0;
        const width = document.documentElement.clientWidth || window.innerWidth;
        if (!width || event.clientX < 0 || event.clientX >= width) return 0;
        if (event.clientX < width * .1) return -1;
        if (event.clientX >= width * .9) return 1;
        return 0;
    }

    function clearEdgeHint() {
        delete document.body.dataset.edgeHint;
    }

    // Hover is a visual hint only; it cannot initiate navigation.
    document.addEventListener("pointermove", event => {
        const direction = event.pointerType === "mouse" && event.buttons === 0 &&
            !navigating && !window.getSelection()?.toString() ? edgeDirection(event) : 0;
        if (direction === 1 || (direction === -1 && !previous.disabled)) {
            document.body.dataset.edgeHint = direction === -1 ? "previous" : "next";
        } else {
            clearEdgeHint();
        }
    }, {passive: true});
    document.addEventListener("pointerout", event => {
        if (!event.relatedTarget) clearEdgeHint();
    }, {passive: true});
    window.addEventListener("blur", clearEdgeHint);
    window.addEventListener("scroll", clearEdgeHint, {passive: true});

    // Capture edge clicks before either the single-question answer toggle
    // or the card's native disclosure handler. A disabled previous zone
    // consumes the tap without opening an answer or leaving the app.
    document.addEventListener("click", event => {
        if (event.defaultPrevented || event.button !== 0 || event.detail === 0 ||
            event.ctrlKey || event.metaKey || event.shiftKey || event.altKey ||
            navigating || Date.now() < suppressClickUntil ||
            window.getSelection()?.toString()) return;
        const direction = edgeDirection(event);
        if (!direction) return;
        event.preventDefault();
        event.stopPropagation();
        navigate(direction);
    }, true);
    document.addEventListener("pointerdown", event => {
        dimGuide();
        clearEdgeHint();
        pointerStart = event.isPrimary && event.button === 0
            ? {id: event.pointerId, x: event.clientX, y: event.clientY} : null;
        // A genuinely new primary press is not the synthetic click from a
        // preceding drag. Allow deliberate taps immediately after a gesture.
        if (pointerStart) suppressClickUntil = 0;
    }, {passive: true});
    document.addEventListener("pointermove", event => {
        if (pointerStart && event.pointerId === pointerStart.id &&
            Math.hypot(event.clientX - pointerStart.x, event.clientY - pointerStart.y) > 12) {
            suppressClickUntil = Date.now() + 500;
        }
    }, {passive: true});
    document.addEventListener("pointerup", event => {
        if (pointerStart && event.pointerId === pointerStart.id) {
            if (Math.hypot(event.clientX - pointerStart.x, event.clientY - pointerStart.y) > 12) {
                suppressClickUntil = Date.now() + 500;
            }
            pointerStart = null;
        }
    }, {passive: true});
    document.addEventListener("pointercancel", () => {
        pointerStart = null;
        clearEdgeHint();
        suppressClickUntil = Date.now() + 500;
    }, {passive: true});

    // A touch swipe or drag must not also toggle a native card disclosure.
    document.addEventListener("click", event => {
        if (cardMode && event.target.closest?.(".trivia-row-question") &&
            (navigating || (event.detail !== 0 && Date.now() < suppressClickUntil) ||
                window.getSelection()?.toString())) {
            event.preventDefault();
            event.stopPropagation();
        }
    }, true);

    document.addEventListener("click", event => {
        dimGuide();
        if (cardMode) return;
        if (event.defaultPrevented || event.button !== 0 || event.ctrlKey ||
            event.metaKey || event.shiftKey || event.altKey || navigating ||
            Date.now() < suppressClickUntil || event.target.closest?.(interactive + ", summary") ||
            window.getSelection()?.toString()) return;
        setAnswer(!disclosure.open);
    });

    document.addEventListener("keydown", event => {
        if (!event.defaultPrevented && !event.ctrlKey && !event.metaKey && !event.altKey &&
            !["Shift", "Control", "Alt", "Meta"].includes(event.key)) dimGuide();
        if (event.defaultPrevented || event.repeat || event.ctrlKey || event.metaKey ||
            event.altKey || event.shiftKey || event.target.closest?.(editable)) return;
        if (!cardMode && event.key === "Escape" && disclosure.open) {
            event.preventDefault();
            setAnswer(false);
        } else if (!cardMode && event.key === " ") {
            // Focused native controls must keep their standard Space behavior.
            if (event.target.closest?.("a, button, summary, [role='button']")) return;
            event.preventDefault();
            setAnswer(!disclosure.open);
        } else if (event.key === "ArrowLeft") {
            if (previous.disabled || event.target.closest?.("pre, table")) return;
            event.preventDefault();
            navigate(-1);
        } else if (event.key === "ArrowRight" || event.key.toLowerCase() === "n") {
            if (event.target.closest?.("pre, table")) return;
            event.preventDefault();
            navigate(1);
        }
    });

    // Recognize horizontal single-finger gestures without preventing native
    // vertical scrolling, pinch zoom, text selection, or control activation.
    let touch = null;
    document.addEventListener("touchstart", event => {
        dimGuide();
        touch = null;
        if (event.touches.length !== 1 || event.target.closest?.(swipeExcluded) ||
            window.getSelection()?.toString()) return;
        const finger = event.touches[0];
        // Leave screen-edge gestures to the browser/OS.
        if (finger.clientX < 24 || finger.clientX > window.innerWidth - 24) return;
        touch = {id: finger.identifier, x: finger.clientX, y: finger.clientY};
    }, {passive: true});
    document.addEventListener("touchmove", event => {
        if (!touch) return;
        if (event.touches.length !== 1) {
            touch = null;
            return;
        }
        const finger = event.touches[0];
        const dx = Math.abs(finger.clientX - touch.x);
        const dy = Math.abs(finger.clientY - touch.y);
        if (finger.identifier !== touch.id || (dy > 20 && dy > dx)) touch = null;
    }, {passive: true});
    document.addEventListener("touchcancel", () => { touch = null; }, {passive: true});
    document.addEventListener("touchend", event => {
        const start = touch;
        touch = null;
        if (!start || event.touches.length || window.getSelection()?.toString()) return;
        const finger = Array.from(event.changedTouches).find(item => item.identifier === start.id);
        if (!finger) return;
        const dx = finger.clientX - start.x;
        const dy = finger.clientY - start.y;
        if (Math.abs(dx) < 65 || Math.abs(dx) < 1.5 * Math.abs(dy)) return;
        suppressClickUntil = Date.now() + 500;
        if (dx < 0) navigate(1);
        else if (!previous.disabled) navigate(-1);
    }, {passive: true});
})();
