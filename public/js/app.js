// stegano.cc progressive enhancements. Everything works without this file;
// it adds password toggles, strength/match feedback, previews, copy buttons,
// blurred secrets and the fetch-based PNG download on /embed.
// CSP-safe: no eval, no inline styles; behaviour hangs off data-* attributes.
(function () {
    "use strict";

    var MAX_UPLOAD = 10 * 1024 * 1024;

    function $(sel, root) { return (root || document).querySelector(sel); }
    function $$(sel, root) { return Array.prototype.slice.call((root || document).querySelectorAll(sel)); }

    // once runs fn for every element matching sel that wasn't set up yet, so
    // init can run again after each htmx swap.
    function once(root, sel, key, fn) {
        $$(sel, root).forEach(function (el) {
            if (el.dataset[key]) return;
            el.dataset[key] = "1";
            fn(el);
        });
    }

    // ---- password show/hide ----
    function togglePassword(btn) {
        btn.addEventListener("click", function () {
            var input = document.getElementById(btn.dataset.togglePassword);
            if (!input) return;
            var show = input.type === "password";
            input.type = show ? "text" : "password";
            btn.setAttribute("aria-pressed", String(show));
            btn.setAttribute("aria-label", show ? "Hide password" : "Show password");
        });
    }

    // ---- password strength (rough, length + variety) ----
    var LABELS = ["", "Weak", "Fair", "Good", "Strong"];

    function score(pw) {
        if (!pw) return 0;
        var variety = [/[a-z]/, /[A-Z]/, /[0-9]/, /[^A-Za-z0-9]/].filter(function (r) { return r.test(pw); }).length;
        var s = 0;
        if (pw.length >= 8) s++;
        if (pw.length >= 12) s++;
        if (pw.length >= 16 || (pw.length >= 12 && variety >= 3)) s++;
        if (variety >= 3 && pw.length >= 10) s++;
        if (pw.length < 8) s = 1;
        return Math.min(4, Math.max(1, s));
    }

    function strength(input) {
        var meter = document.getElementById(input.dataset.strength);
        if (!meter) return;
        var label = $(".meter-label", meter);
        var initial = label ? label.textContent : "";
        function update() {
            var lvl = score(input.value);
            meter.dataset.level = String(lvl);
            if (label) label.textContent = lvl ? LABELS[lvl] + (input.value.length < 8 ? " (use at least 8 characters)" : "") : initial;
        }
        input.addEventListener("input", update);
        update();
    }

    // ---- confirm password match ----
    function match(input) {
        var other = document.getElementById(input.dataset.match);
        var out = document.getElementById(input.id + "-match");
        if (!other || !out) return;
        var initial = out.textContent;
        function update() {
            out.classList.remove("is-good", "is-bad");
            if (!input.value) { out.textContent = initial; input.setCustomValidity(""); return; }
            var ok = input.value === other.value;
            out.textContent = ok ? "Passwords match." : "Passwords don't match yet.";
            out.classList.add(ok ? "is-good" : "is-bad");
            input.setCustomValidity(ok ? "" : "Passwords don't match.");
        }
        input.addEventListener("input", update);
        other.addEventListener("input", update);
    }

    // ---- word counter for seed phrases ----
    function wordcount(input) {
        var out = document.getElementById(input.dataset.wordcount);
        if (!out) return;
        var initial = out.textContent;
        function update() {
            var text = input.value.trim();
            out.classList.remove("is-good");
            if (!text) { out.textContent = initial; return; }
            var words = text.split(/\s+/).length;
            var bip39 = [12, 15, 18, 21, 24].indexOf(words) !== -1 && /^[a-z\s]+$/.test(text);
            out.textContent = words + (words === 1 ? " word" : " words") + " · " + text.length + " characters" +
                (bip39 ? " · looks like a recovery phrase ✓" : "");
            if (bip39) out.classList.add("is-good");
        }
        input.addEventListener("input", update);
        update();
    }

    // ---- dropzone: drag & drop, preview, size check ----
    function dropzone(zone) {
        var input = $(".dropzone-input", zone);
        var preview = $(".dropzone-preview", zone);
        var name = $(".dropzone-file", zone);
        var url = null;
        if (!input) return;

        function show() {
            var file = input.files && input.files[0];
            if (url) { URL.revokeObjectURL(url); url = null; }
            input.setCustomValidity("");
            if (!file) {
                zone.classList.remove("has-file");
                if (preview) preview.hidden = true;
                if (name) name.hidden = true;
                return;
            }
            if (file.size > MAX_UPLOAD) input.setCustomValidity("The image must be 10 MB or smaller.");
            zone.classList.add("has-file");
            if (name) {
                name.textContent = file.name + " · " + (file.size / 1024 / 1024).toFixed(1) + " MB" +
                    (file.size > MAX_UPLOAD ? " (too large, max 10 MB)" : "");
                name.hidden = false;
            }
            if (preview && /^image\//.test(file.type)) {
                url = URL.createObjectURL(file);
                preview.src = url;
                preview.hidden = false;
            }
        }

        input.addEventListener("change", show);
        ["dragenter", "dragover"].forEach(function (t) {
            zone.addEventListener(t, function (e) { e.preventDefault(); zone.classList.add("is-dragover"); });
        });
        ["dragleave", "dragend", "drop"].forEach(function (t) {
            zone.addEventListener(t, function () { zone.classList.remove("is-dragover"); });
        });
        zone.addEventListener("drop", function (e) {
            e.preventDefault();
            if (e.dataTransfer && e.dataTransfer.files.length) {
                input.files = e.dataTransfer.files;
                show();
            }
        });
        show();
    }

    // ---- copy to clipboard ----
    function copy(btn) {
        btn.addEventListener("click", function () {
            var el = document.getElementById(btn.dataset.copy);
            if (!el) return;
            var text = ("value" in el ? el.value : el.textContent).trim();
            var label = $("span", btn);
            var original = label ? label.textContent : "";
            var done = function (msg) {
                if (label) label.textContent = msg;
                btn.classList.add("is-done");
                setTimeout(function () {
                    if (label) label.textContent = original;
                    btn.classList.remove("is-done");
                }, 1800);
            };
            if (navigator.clipboard && window.isSecureContext) {
                navigator.clipboard.writeText(text).then(function () { done("Copied!"); }, function () { selectText(el); done("Press Ctrl+C"); });
            } else {
                selectText(el);
                done("Press Ctrl+C");
            }
        });
    }

    function selectText(el) {
        var range = document.createRange();
        range.selectNodeContents(el);
        var sel = window.getSelection();
        sel.removeAllRanges();
        sel.addRange(range);
    }

    // ---- blurred secrets ----
    function secret(box) {
        box.classList.add("is-hidden");
        var btn = $("[data-reveal]", box);
        if (btn) btn.addEventListener("click", function () {
            box.classList.remove("is-hidden");
            var text = $(".secret-text", box);
            if (text) text.focus();
        });
    }

    function hideSecrets(btn) {
        btn.addEventListener("click", function () {
            $$("[data-secret]").forEach(function (b) { b.classList.add("is-hidden"); });
        });
    }

    // ---- embed: required fields follow the selected mode ----
    function embedMode(form) {
        var fields = $$(".mode-encrypt-only input[type=password], .mode-encrypt-only input[type=text]", form);
        function update() {
            var sealed = $("#mode-sealed", form);
            var on = !(sealed && sealed.checked);
            fields.forEach(function (f) { f.required = on; f.disabled = !on; });
        }
        $$("input[name=mode]", form).forEach(function (r) { r.addEventListener("change", update); });
        update();
    }

    // ---- embed: submit with fetch, download the PNG, show the result ----
    function renderErrors(box, errors) {
        box.textContent = "";
        if (!errors || !errors.length) return;
        var alert = document.createElement("div");
        alert.className = "alert alert-error";
        alert.setAttribute("role", "alert");
        var body = document.createElement("div");
        if (errors.length === 1) {
            var p = document.createElement("p");
            p.textContent = errors[0];
            body.appendChild(p);
        } else {
            var head = document.createElement("p");
            var strong = document.createElement("strong");
            strong.textContent = "Please fix the following:";
            head.appendChild(strong);
            var ul = document.createElement("ul");
            errors.forEach(function (msg) {
                var li = document.createElement("li");
                li.textContent = msg;
                ul.appendChild(li);
            });
            body.appendChild(head);
            body.appendChild(ul);
        }
        alert.appendChild(body);
        box.appendChild(alert);
        alert.scrollIntoView({ block: "center", behavior: "smooth" });
    }

    function filenameFrom(header) {
        if (!header) return "stegano.png";
        var m = /filename\*=UTF-8''([^;]+)/i.exec(header);
        if (m) { try { return decodeURIComponent(m[1]); } catch (e) { /* fall through */ } }
        m = /filename="?([^";]+)"?/i.exec(header);
        return m ? m[1] : "stegano.png";
    }

    function embedForm(form) {
        embedMode(form);
        var card = form.parentElement;
        var errorsBox = $("[data-form-errors]", form);
        var result = $("[data-embed-result]", card);
        var preview = $("[data-embed-preview]", card);
        var download = $("[data-embed-download]", card);
        var submit = $("button[type=submit]", form);
        var url = null;

        if (!window.fetch || !window.FormData || !result) return; // plain form post still works

        form.addEventListener("submit", function (e) {
            if (!form.checkValidity()) return;
            e.preventDefault();
            if (submit) { submit.disabled = true; submit.classList.add("is-loading"); }
            form.classList.add("is-loading");

            fetch(form.action, {
                method: "POST",
                body: new FormData(form),
                headers: { "Accept": "application/json" },
                credentials: "same-origin"
            }).then(function (res) {
                var type = res.headers.get("Content-Type") || "";
                if (res.ok && type.indexOf("image/png") === 0) {
                    var name = filenameFrom(res.headers.get("Content-Disposition"));
                    return res.blob().then(function (blob) {
                        if (url) URL.revokeObjectURL(url);
                        url = URL.createObjectURL(blob);
                        if (download) { download.href = url; download.download = name; }
                        if (preview) preview.src = url;
                        if (errorsBox) errorsBox.textContent = "";
                        // reset the form so the secret and password leave the page
                        form.reset();
                        form.hidden = true;
                        result.hidden = false;
                        result.focus();
                        if (download) download.click();
                    });
                }
                if (type.indexOf("application/json") === 0) {
                    return res.json().then(function (body) {
                        renderErrors(errorsBox, body.errors || [body.error || "Something went wrong. Please try again."]);
                    });
                }
                renderErrors(errorsBox, [res.status === 413 ? "The image must be 10 MB or smaller." :
                    res.status === 429 ? "Too many requests. Please wait a minute and try again." :
                        "Something went wrong. Please try again."]);
            }).catch(function () {
                renderErrors(errorsBox, ["Network error. Check your connection and try again."]);
            }).then(function () {
                if (submit) { submit.disabled = false; submit.classList.remove("is-loading"); }
                form.classList.remove("is-loading");
            });
        });
    }

    // ---- loading state for regular (htmx-boosted) forms ----
    function loadingForm(form) {
        if (form.hasAttribute("data-embed-form")) return;
        form.addEventListener("submit", function () {
            if (!form.checkValidity()) return;
            var btn = $("button[type=submit]", form);
            if (btn) btn.classList.add("is-loading");
        });
    }

    function autofocus(el) {
        if (window.matchMedia("(pointer: fine)").matches) el.focus({ preventScroll: true });
    }

    function init(root) {
        root = root || document;
        once(root, "[data-toggle-password]", "jsTp", togglePassword);
        once(root, "[data-strength]", "jsSt", strength);
        once(root, "[data-match]", "jsMa", match);
        once(root, "[data-wordcount]", "jsWc", wordcount);
        once(root, "[data-dropzone]", "jsDz", dropzone);
        once(root, "[data-copy]", "jsCp", copy);
        once(root, "[data-secret]", "jsSe", secret);
        once(root, "[data-hide-secrets]", "jsHs", hideSecrets);
        once(root, "[data-embed-form]", "jsEf", embedForm);
        once(root, "form.form", "jsLf", loadingForm);
        once(root, "[data-autofocus]", "jsAf", autofocus);
    }

    if (document.readyState === "loading") {
        document.addEventListener("DOMContentLoaded", function () { init(document); });
    } else {
        init(document);
    }
    // htmx fires htmx:load for every swapped-in element (and the body on boost)
    document.addEventListener("htmx:load", function (e) { init(e.target); });
    // drop the loading state if a boosted request fails at the network level
    document.addEventListener("htmx:sendError", function () {
        $$(".is-loading").forEach(function (el) { el.classList.remove("is-loading"); });
    });
})();
