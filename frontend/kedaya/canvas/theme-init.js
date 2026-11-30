(function () {
    var storageKey = "infinite-canvas-v1:theme_store";
    var params = new URLSearchParams(window.location.search);
    var q = params.get("theme");
    var theme = "";
    if (q === "light" || q === "dark") {
        theme = q;
        try {
            var prev = JSON.parse(localStorage.getItem(storageKey) || "{}");
            var prevSelection = prev && prev.state && prev.state.selection !== undefined ? prev.state.selection : null;
            localStorage.setItem(storageKey, JSON.stringify({ state: { baseTheme: q, selection: prevSelection }, version: 1 }));
        } catch (e) {}
    } else {
        try {
            var saved = JSON.parse(localStorage.getItem(storageKey) || "{}");
            var candidate = saved && saved.state ? (saved.state.baseTheme || saved.state.theme) : "";
            theme = candidate === "light" || candidate === "dark" ? candidate : "dark";
        } catch (e) {
            theme = "dark";
        }
    }
    document.documentElement.classList.toggle("dark", theme === "dark");
    document.documentElement.style.colorScheme = theme;
})();
