const API = "/api/v1";
const tokenKey = "nebula_admin_token";

let entitlements = [];

const $ = (id) => document.getElementById(id);

function token() {
  return localStorage.getItem(tokenKey) || "";
}

function setToken(value) {
  if (value) {
    localStorage.setItem(tokenKey, value);
  } else {
    localStorage.removeItem(tokenKey);
  }
  renderSession();
}

function renderSession() {
  $("sessionState").textContent = token() ? "Админ-токен активен" : "Нет сессии";
}

function toast(message) {
  const node = $("toast");
  node.textContent = message;
  node.classList.add("show");
  window.setTimeout(() => node.classList.remove("show"), 3600);
}

async function api(path, options = {}) {
  const headers = {
    ...(options.headers || {}),
  };

  if (token()) {
    headers.Authorization = `Bearer ${token()}`;
  }

  if (options.body && !headers["Content-Type"]) {
    headers["Content-Type"] = "application/json";
  }

  const response = await fetch(`${API}${path}`, {
    ...options,
    headers,
  });

  const text = await response.text();
  let data = text;
  try {
    data = text ? JSON.parse(text) : null;
  } catch (_) {
    data = text;
  }

  if (!response.ok) {
    throw new Error(typeof data === "string" ? data.trim() : JSON.stringify(data));
  }

  return data;
}

function formatBytes(value) {
  const units = ["B", "KB", "MB", "GB", "TB"];
  let size = Number(value || 0);
  let unit = 0;

  while (size >= 1024 && unit < units.length - 1) {
    size /= 1024;
    unit += 1;
  }

  return `${size.toFixed(unit === 0 ? 0 : 1)} ${units[unit]}`;
}

function formatDate(value) {
  if (!value) {
    return "без срока";
  }

  return new Date(value).toLocaleString("ru-RU", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function metric(label, value) {
  return `<div class="metric"><span>${label}</span><strong>${value}</strong></div>`;
}

function renderMetrics(dashboard) {
  $("metrics").innerHTML = [
    metric("Активные", dashboard.active ?? 0),
    metric("Всего доступов", dashboard.entitlements ?? 0),
    metric("Устройства", `${dashboard.active_devices ?? 0}/${dashboard.device_limit ?? 0}`),
    metric("Трафик", formatBytes(dashboard.traffic)),
    metric("Stats offline", dashboard.stats_unavailable ?? 0),
  ].join("");
}

function filteredEntitlements() {
  const query = $("searchInput").value.trim().toLowerCase();
  if (!query) {
    return entitlements;
  }

  return entitlements.filter((item) => {
    return [item.email, item.user_id, item.plan, item.status]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(query));
  });
}

function renderEntitlements() {
  const rows = filteredEntitlements().map((item) => {
    const stats = item.stats_error
      ? `<span class="muted">${item.stats_error}</span>`
      : formatBytes(item.traffic);

    return `
      <tr>
        <td>
          <strong>${item.email}</strong>
          <div class="muted">${item.user_id}</div>
        </td>
        <td>${item.plan}</td>
        <td><span class="status ${item.status}">${item.status}</span></td>
        <td>${item.active_devices}/${item.max_devices}</td>
        <td>${stats}</td>
        <td>${formatDate(item.expires_at)}</td>
        <td>
          <div class="actions">
            <button class="small" data-action="resume" data-user="${item.user_id}" type="button">Resume</button>
            <button class="small warn" data-action="pause" data-user="${item.user_id}" type="button">Pause</button>
            <button class="small danger" data-action="cancel" data-user="${item.user_id}" type="button">Cancel</button>
          </div>
        </td>
      </tr>
    `;
  });

  $("entitlementsBody").innerHTML = rows.join("") || `
    <tr>
      <td colspan="7" class="muted">VPN-доступы не найдены</td>
    </tr>
  `;
}

async function refresh() {
  if (!token()) {
    renderMetrics({});
    renderEntitlements();
    return;
  }

  const [dashboard, list] = await Promise.all([
    api("/admin/vpn/dashboard"),
    api("/admin/vpn/entitlements"),
  ]);

  entitlements = Array.isArray(list) ? list : [];
  renderMetrics(dashboard || {});
  renderEntitlements();
}

async function login(event) {
  event.preventDefault();

  const data = await api("/auth/login", {
    method: "POST",
    headers: {
      "X-Device-Fingerprint": `admin-ui-${crypto.randomUUID()}`,
      "X-Device-Name": "Nebula Admin UI",
    },
    body: JSON.stringify({
      email: $("email").value,
      password: $("password").value,
    }),
  });

  setToken(data.access_token);
  toast("Вход выполнен");
  await refresh();
}

function localDateTimeToISO(value) {
  if (!value) {
    return null;
  }

  return new Date(value).toISOString();
}

async function grant(event) {
  event.preventDefault();

  const userID = $("grantUserId").value.trim();
  await api(`/admin/users/${userID}/vpn-access`, {
    method: "PUT",
    body: JSON.stringify({
      plan: $("grantPlan").value,
      status: $("grantStatus").value,
      max_devices: Number($("grantMaxDevices").value),
      expires_at: localDateTimeToISO($("grantExpiresAt").value),
    }),
  });

  toast("VPN-доступ сохранён");
  await refresh();
}

async function updateStatus(action, userID) {
  await api(`/admin/users/${userID}/vpn-access/${action}`, {
    method: "POST",
  });

  toast(`VPN-доступ обновлён: ${action}`);
  await refresh();
}

function bind() {
  $("loginForm").addEventListener("submit", (event) => {
    login(event).catch((error) => toast(error.message));
  });

  $("grantForm").addEventListener("submit", (event) => {
    grant(event).catch((error) => toast(error.message));
  });

  $("refreshButton").addEventListener("click", () => {
    refresh().catch((error) => toast(error.message));
  });

  $("logoutButton").addEventListener("click", () => {
    setToken("");
    entitlements = [];
    renderMetrics({});
    renderEntitlements();
    toast("Сессия очищена");
  });

  $("searchInput").addEventListener("input", renderEntitlements);

  $("entitlementsBody").addEventListener("click", (event) => {
    const button = event.target.closest("button[data-action]");
    if (!button) {
      return;
    }

    updateStatus(button.dataset.action, button.dataset.user).catch((error) => toast(error.message));
  });
}

bind();
renderSession();
refresh().catch((error) => toast(error.message));
