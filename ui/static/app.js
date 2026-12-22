(function () {
  "use strict";

  var appEl = document.getElementById("app");
  if (!appEl) return;

  // DOM references
  var loginView = document.getElementById("login-view");
  var loginForm = document.getElementById("login-form");
  var loginPassword = document.getElementById("login-password");
  var loginError = document.getElementById("login-error");

  var dashboardView = document.getElementById("dashboard-view");
  var logoutBtn = document.getElementById("logout-btn");

  var createForm = document.getElementById("create-form");
  var createTarget = document.getElementById("create-target");
  var createSlug = document.getElementById("create-slug");
  var createTitle = document.getElementById("create-title");
  var createError = document.getElementById("create-error");

  var linksCount = document.getElementById("links-count");
  var linksStatus = document.getElementById("links-status");
  var linksList = document.getElementById("links-list");

  // Client UI state
  var state = {
    authenticated: appEl.dataset.authenticated === "true",
    links: [],
    expandedIds: new Set(),
    editingId: null,
    confirmDeleteId: null,
  };

  // --- Helpers ---

  function showError(el, message) {
    el.textContent = message;
    el.hidden = false;
  }

  function clearError(el) {
    el.textContent = "";
    el.hidden = true;
  }

  function formatApiError(err) {
    if (err && err.fields && typeof err.fields === "object") {
      var parts = Object.keys(err.fields).map(function (key) {
        return key + ": " + err.fields[key];
      });
      if (parts.length > 0) return parts.join("; ");
    }
    return (err && err.message) || "Something went wrong. Please try again.";
  }

  function formatDate(iso) {
    if (!iso) return "Never";
    var date = new Date(iso);
    if (Number.isNaN(date.getTime())) return iso;
    return date.toLocaleString(undefined, {
      year: "numeric",
      month: "short",
      day: "numeric",
      hour: "2-digit",
      minute: "2-digit",
    });
  }

  function hostnameOf(url) {
    try {
      return new URL(url).hostname;
    } catch (_) {
      return url;
    }
  }

  function createEl(tag, className, text) {
    var node = document.createElement(tag);
    if (className) node.className = className;
    if (text !== undefined) node.textContent = text;
    return node;
  }

  function makeTextButton(label, className, onClick) {
    var btn = createEl("button", className, label);
    btn.type = "button";
    btn.addEventListener("click", onClick);
    return btn;
  }

  // --- API client ---

  async function apiRequest(path, options) {
    var opts = Object.assign({ credentials: "same-origin" }, options || {});
    var headers = Object.assign({}, opts.headers);

    if (opts.body !== undefined) {
      headers["Content-Type"] = "application/json";
      opts.body = JSON.stringify(opts.body);
    }
    opts.headers = headers;

    var res = await fetch(path, opts);

    if (res.status === 204) {
      return null;
    }

    var data = null;
    var contentType = res.headers.get("Content-Type") || "";
    if (contentType.indexOf("application/json") !== -1) {
      data = await res.json();
    }

    if (!res.ok) {
      if (res.status === 401 && state.authenticated && path !== "/api/v1/auth/login") {
        setAuthenticated(false, "Your session expired. Please sign in again.");
      }

      var err = new Error((data && data.error) || "Request failed (" + res.status + ")");
      err.status = res.status;
      err.fields = data && data.fields;
      throw err;
    }

    return data;
  }

  // --- Auth & view switching ---

  function setAuthenticated(authed, message) {
    state.authenticated = authed;
    appEl.dataset.authenticated = String(authed);

    loginView.hidden = authed;
    dashboardView.hidden = !authed;

    if (authed) {
      clearError(loginError);
      loginPassword.value = "";
      loadLinks();
      return;
    }

    state.links = [];
    state.expandedIds.clear();
    state.editingId = null;
    state.confirmDeleteId = null;
    linksList.replaceChildren();
    linksCount.textContent = "";
    linksStatus.hidden = true;
    createForm.reset();
    clearError(createError);

    if (message) {
      showError(loginError, message);
    } else {
      clearError(loginError);
    }
    loginPassword.focus();
  }

  // --- Data loading ---

  async function loadLinks() {
    linksStatus.textContent = "Loading links...";
    linksStatus.hidden = false;
    linksCount.textContent = "";

    try {
      var data = await apiRequest("/api/v1/links");
      if (!state.authenticated) return;
      state.links = Array.isArray(data && data.links) ? data.links : [];
      renderLinks();
    } catch (err) {
      if (!state.authenticated) return;
      linksStatus.textContent = formatApiError(err);
      linksStatus.hidden = false;
    }
  }

  // --- Rendering ---

  function buildEditForm(link) {
    var form = createEl("form", "link-form");
    form.noValidate = true;

    var targetField = createEl("div", "field");
    var targetId = "edit-target-" + link.id;
    var targetLabel = createEl("label", "", "Target URL");
    targetLabel.htmlFor = targetId;
    var targetInput = createEl("input");
    targetInput.id = targetId;
    targetInput.type = "url";
    targetInput.value = link.target_url;
    targetInput.required = true;
    targetField.append(targetLabel, targetInput);

    var row = createEl("div", "field-row");

    var slugField = createEl("div", "field");
    var slugId = "edit-slug-" + link.id;
    var slugLabel = createEl("label", "", "Slug");
    slugLabel.htmlFor = slugId;
    var slugInput = createEl("input");
    slugInput.id = slugId;
    slugInput.type = "text";
    slugInput.value = link.slug;
    slugInput.maxLength = 64;
    slugInput.required = true;
    slugInput.autocomplete = "off";
    slugField.append(slugLabel, slugInput);

    var titleField = createEl("div", "field");
    var titleId = "edit-title-" + link.id;
    var titleLabel = createEl("label", "", "Title");
    titleLabel.htmlFor = titleId;
    var titleInput = createEl("input");
    titleInput.id = titleId;
    titleInput.type = "text";
    titleInput.value = link.title || "";
    titleInput.maxLength = 128;
    titleInput.placeholder = "Optional title";
    titleInput.autocomplete = "off";
    titleField.append(titleLabel, titleInput);

    row.append(slugField, titleField);

    var actions = createEl("div", "form-actions");
    var saveBtn = createEl("button", "btn-primary", "Save changes");
    saveBtn.type = "submit";
    var cancelBtn = makeTextButton("Cancel", "text-btn muted", function () {
      state.editingId = null;
      renderLinks();
    });
    var errEl = createEl("p", "form-error");
    errEl.setAttribute("role", "alert");
    errEl.hidden = true;
    actions.append(saveBtn, cancelBtn, errEl);

    form.append(targetField, row, actions);

    form.addEventListener("submit", async function (event) {
      event.preventDefault();
      clearError(errEl);
      saveBtn.disabled = true;

      try {
        var data = await apiRequest("/api/v1/links/" + link.id, {
          method: "PATCH",
          body: {
            slug: slugInput.value.trim(),
            target_url: targetInput.value.trim(),
            title: titleInput.value.trim(),
            version: link.version,
          },
        });

        var updated = data && data.link;
        if (updated) {
          state.links = state.links.map(function (item) {
            return item.id === link.id ? updated : item;
          });
        }
        state.editingId = null;
        renderLinks();
      } catch (err) {
        if (!state.authenticated) return;
        showError(errEl, formatApiError(err));
        saveBtn.disabled = false;
      }
    });

    return form;
  }

  function buildDetails(link) {
    var details = createEl("div", "link-details");

    if (state.editingId === link.id) {
      details.appendChild(buildEditForm(link));
      return details;
    }

    var dl = createEl("dl", "rows");

    var targetDt = createEl("dt", "", "Target");
    var targetDd = createEl("dd");
    var targetAnchor = createEl("a", "", link.target_url);
    targetAnchor.href = link.target_url;
    targetAnchor.target = "_blank";
    targetAnchor.rel = "noopener noreferrer";
    targetDd.appendChild(targetAnchor);

    var createdDt = createEl("dt", "", "Created");
    var createdDd = createEl("dd", "mono muted detail-date", formatDate(link.created_at));

    var clickedDt = createEl("dt", "", "Last click");
    var clickedDd = createEl("dd", "mono muted detail-date", formatDate(link.last_clicked_at));

    dl.append(targetDt, targetDd, createdDt, createdDd, clickedDt, clickedDd);

    var actions = createEl("div", "detail-actions");
    var editBtn = makeTextButton("Edit", "text-btn", function () {
      state.editingId = link.id;
      state.confirmDeleteId = null;
      renderLinks();
    });
    actions.appendChild(editBtn);

    if (state.confirmDeleteId === link.id) {
      var confirmWrap = createEl("div", "delete-confirm");
      var actionError = createEl("p", "form-error");
      actionError.setAttribute("role", "alert");
      actionError.hidden = true;

      var confirmBtn = makeTextButton("Confirm delete", "text-btn danger", async function () {
        confirmBtn.disabled = true;
        clearError(actionError);
        try {
          await apiRequest("/api/v1/links/" + link.id, { method: "DELETE" });
          state.links = state.links.filter(function (item) {
            return item.id !== link.id;
          });
          state.expandedIds.delete(link.id);
          state.confirmDeleteId = null;
          renderLinks();
        } catch (err) {
          if (!state.authenticated) return;
          showError(actionError, formatApiError(err));
          confirmBtn.disabled = false;
        }
      });

      var cancelBtn = makeTextButton("Cancel", "text-btn muted", function () {
        state.confirmDeleteId = null;
        renderLinks();
      });

      confirmWrap.append(confirmBtn, cancelBtn);
      actions.append(confirmWrap, actionError);
    } else {
      var deleteBtn = makeTextButton("Delete", "text-btn danger", function () {
        state.confirmDeleteId = link.id;
        renderLinks();
      });
      actions.appendChild(deleteBtn);
    }

    details.append(dl, actions);
    return details;
  }

  function renderLinks() {
    linksList.replaceChildren();

    var total = state.links.length;
    linksCount.textContent = total === 1 ? "1 link" : total + " links";

    if (total === 0) {
      linksStatus.textContent = "No links yet. Create one above.";
      linksStatus.hidden = false;
      return;
    }

    linksStatus.hidden = true;

    state.links.forEach(function (link) {
      var isExpanded = state.expandedIds.has(link.id);
      var li = createEl("li", isExpanded ? "link-item is-expanded" : "link-item");

      var summary = createEl("div", "link-summary");
      var main = createEl("div", "link-main");

      var shortPath = "/" + link.slug;
      var headline = createEl("div", "link-headline");

      if (link.title) {
        var titleEl = createEl("span", "link-title-primary", link.title);
        titleEl.title = link.title;

        var inlineSlug = createEl("a", "link-slug-inline", shortPath);
        inlineSlug.href = shortPath;
        inlineSlug.target = "_blank";
        inlineSlug.rel = "noopener noreferrer";
        inlineSlug.title = shortPath;

        headline.append(titleEl, inlineSlug);
      } else {
        var primarySlug = createEl("a", "link-slug-primary", shortPath);
        primarySlug.href = shortPath;
        primarySlug.target = "_blank";
        primarySlug.rel = "noopener noreferrer";
        primarySlug.title = shortPath;

        headline.appendChild(primarySlug);
      }

      main.appendChild(headline);

      var clickLabel = link.click_count === 1 ? "1 click" : link.click_count + " clicks";
      var metaText = clickLabel + " · " + hostnameOf(link.target_url);
      main.appendChild(createEl("p", "link-meta", metaText));

      var controls = createEl("div", "link-controls");
      var copyBtn = makeTextButton("Copy", "text-btn", async function () {
        var fullUrl = window.location.origin + shortPath;
        try {
          await navigator.clipboard.writeText(fullUrl);
          copyBtn.textContent = "Copied";
        } catch (_) {
          copyBtn.textContent = "Failed";
        }
        window.setTimeout(function () {
          copyBtn.textContent = "Copy";
        }, 1400);
      });

      var toggleBtn = makeTextButton(isExpanded ? "Hide" : "Details", "text-btn", function () {
        if (state.expandedIds.has(link.id)) {
          state.expandedIds.delete(link.id);
          if (state.editingId === link.id) state.editingId = null;
          if (state.confirmDeleteId === link.id) state.confirmDeleteId = null;
        } else {
          state.expandedIds.add(link.id);
        }
        renderLinks();
      });
      toggleBtn.setAttribute("aria-expanded", String(isExpanded));

      controls.append(copyBtn, toggleBtn);
      summary.append(main, controls);
      li.appendChild(summary);

      if (isExpanded) {
        li.appendChild(buildDetails(link));
      }

      linksList.appendChild(li);
    });
  }

  // --- Event handlers ---

  loginForm.addEventListener("submit", async function (event) {
    event.preventDefault();
    clearError(loginError);

    var password = loginPassword.value;
    if (!password.trim()) {
      showError(loginError, "Password must be provided.");
      return;
    }

    var submitBtn = loginForm.querySelector("button[type='submit']");
    submitBtn.disabled = true;

    try {
      await apiRequest("/api/v1/auth/login", {
        method: "POST",
        body: { password: password },
      });
      setAuthenticated(true);
    } catch (err) {
      showError(loginError, formatApiError(err));
      loginPassword.focus();
    } finally {
      submitBtn.disabled = false;
    }
  });

  logoutBtn.addEventListener("click", async function () {
    logoutBtn.disabled = true;
    try {
      await apiRequest("/api/v1/auth/logout", { method: "POST" });
    } catch (_) {
      // Even if revocation fails (e.g. already expired), return to the login view.
    } finally {
      logoutBtn.disabled = false;
      setAuthenticated(false);
    }
  });

  createForm.addEventListener("submit", async function (event) {
    event.preventDefault();
    clearError(createError);

    var submitBtn = createForm.querySelector("button[type='submit']");
    submitBtn.disabled = true;

    try {
      var data = await apiRequest("/api/v1/links", {
        method: "POST",
        body: {
          target_url: createTarget.value.trim(),
          slug: createSlug.value.trim(),
          title: createTitle.value.trim(),
        },
      });

      if (data && data.link) {
        state.links.unshift(data.link);
      }
      createForm.reset();
      createTarget.focus();
      renderLinks();
    } catch (err) {
      if (!state.authenticated) return;
      showError(createError, formatApiError(err));
    } finally {
      submitBtn.disabled = false;
    }
  });

  // Boot
  if (state.authenticated) {
    loadLinks();
  }
})();
