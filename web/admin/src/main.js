import React, { useEffect, useMemo, useRef, useState } from "react";
import { createRoot } from "react-dom/client";
import { AnimatePresence, motion } from "framer-motion";
import {
  Activity, BadgeDollarSign, ChevronRight, CircleGauge, ClipboardCopy, CreditCard,
  Download, FileKey, Gauge, KeyRound, LogOut, Menu, Network, Play, Plus, RefreshCw,
  Search, Server, ShieldCheck, Users, X, Zap,
} from "lucide-react";
import "../styles.css";

const API = "/api/v1";
const tokenKey = "nebula_admin_token";
const h = React.createElement;

function storedToken() {
  return localStorage.getItem(tokenKey) || "";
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

function formatMoney(cents, currency) {
  return new Intl.NumberFormat("ru-RU", {
    style: "currency",
    currency: currency || "RUB",
  }).format(Number(cents || 0) / 100);
}

function formatDate(value) {
  if (!value) return "без срока";
  return new Date(value).toLocaleString("ru-RU", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    hour: "2-digit",
    minute: "2-digit",
  });
}

function publicURL(path) {
  return path ? `${window.location.origin}${path}` : "";
}

function maskToken(value) {
  if (!value) return "нет токена";
  if (value.length <= 18) return value;
  return `${value.slice(0, 10)}...${value.slice(-8)}`;
}

async function parseResponse(response) {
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

function useApi(adminToken, toast) {
  return async function api(path, options = {}) {
    const headers = { ...(options.headers || {}) };
    if (adminToken) headers.Authorization = `Bearer ${adminToken}`;
    if (options.body && !headers["Content-Type"]) headers["Content-Type"] = "application/json";
    return parseResponse(await fetch(`${API}${path}`, { ...options, headers }));
  };
}

async function apiWithToken(path, accessToken, options = {}) {
  const headers = { ...(options.headers || {}), Authorization: `Bearer ${accessToken}` };
  if (options.body && !headers["Content-Type"]) headers["Content-Type"] = "application/json";
  return parseResponse(await fetch(`${API}${path}`, { ...options, headers }));
}

function SecretBox({ label, value }) {
  const [shown, setShown] = useState(false);
  const text = value || "";

  async function copy() {
    if (!text) return;
    await navigator.clipboard.writeText(text);
  }

  return h("div", { className: "token-box" },
    h("div", null,
      h("span", null, label),
      h("code", null, shown ? text || "нет токена" : maskToken(text)),
    ),
    h("div", { className: "actions" },
      h("button", { className: "small ghost-dark", type: "button", onClick: () => setShown(!shown) }, shown ? "Скрыть" : "Показать"),
      h("button", { className: "small ghost-dark icon-text", type: "button", onClick: copy, disabled: !text }, h(ClipboardCopy, { size: 14 }), "Copy"),
    ),
  );
}

function ChartCard({ title, label, children, wide }) {
  return h("div", { className: `chart-card${wide ? " wide" : ""}` },
    h("div", null, h("span", null, title), h("strong", null, label)),
    children,
  );
}

function DonutChart({ values, colors }) {
  const ref = useRef(null);
  useEffect(() => {
    const canvas = ref.current;
    const ctx = canvas.getContext("2d");
    const total = values.reduce((sum, value) => sum + Math.max(0, Number(value || 0)), 0) || 1;
    const cx = canvas.width / 2;
    const cy = canvas.height / 2;
    const radius = Math.min(canvas.width, canvas.height) * 0.34;
    let start = -Math.PI / 2;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.lineWidth = 22;
    ctx.lineCap = "round";
    values.forEach((value, index) => {
      const end = start + (Math.max(0, Number(value || 0)) / total) * Math.PI * 2;
      ctx.beginPath();
      ctx.strokeStyle = colors[index];
      ctx.arc(cx, cy, radius, start, end);
      ctx.stroke();
      start = end;
    });
    ctx.beginPath();
    ctx.fillStyle = "#303130";
    ctx.arc(cx, cy, radius - 22, 0, Math.PI * 2);
    ctx.fill();
  }, [values, colors]);
  return h("canvas", { ref, width: 280, height: 180 });
}

function BarChart({ bars }) {
  const ref = useRef(null);
  useEffect(() => {
    const canvas = ref.current;
    const ctx = canvas.getContext("2d");
    const max = Math.max(...bars.map((bar) => Number(bar.value || 0)), 1);
    const gap = 18;
    const barWidth = Math.min(92, Math.max(12, (canvas.width - 72 - gap * Math.max(0, bars.length - 1)) / Math.max(1, bars.length)));
    const baseline = canvas.height - 28;
    ctx.clearRect(0, 0, canvas.width, canvas.height);
    ctx.font = "13px -apple-system, BlinkMacSystemFont, Segoe UI, sans-serif";
    ctx.textAlign = "center";
    bars.forEach((bar, index) => {
      const x = 36 + index * (barWidth + gap);
      const height = Math.max(6, (Number(bar.value || 0) / max) * 112);
      const y = baseline - height;
      const r = Math.min(12, barWidth / 2, height / 2);
      ctx.beginPath();
      ctx.moveTo(x + r, y);
      ctx.arcTo(x + barWidth, y, x + barWidth, y + height, r);
      ctx.arcTo(x + barWidth, y + height, x, y + height, r);
      ctx.arcTo(x, y + height, x, y, r);
      ctx.arcTo(x, y, x + barWidth, y, r);
      ctx.closePath();
      ctx.fillStyle = bar.color;
      ctx.fill();
      ctx.fillStyle = "#9da39d";
      ctx.fillText(bar.label, x + barWidth / 2, baseline + 18);
    });
  }, [bars]);
  return h("canvas", { ref, width: 520, height: 180 });
}

function App() {
  const [activePage, setActivePage] = useState("overview");
  const [adminToken, setAdminToken] = useState(storedToken());
  const [toastText, setToastText] = useState("");
  const [dashboard, setDashboard] = useState({});
  const [entitlements, setEntitlements] = useState([]);
  const [usageHistory, setUsageHistory] = useState([]);
  const [auditLogs, setAuditLogs] = useState([]);
  const [billingPlans, setBillingPlans] = useState([]);
  const [billingSubscriptions, setBillingSubscriptions] = useState([]);
  const [billingInvoices, setBillingInvoices] = useState([]);
  const [billingProviderStatus, setBillingProviderStatus] = useState(null);
  const [search, setSearch] = useState("");
  const [xrayOutput, setXrayOutput] = useState("Нажми любую Xray-команду, чтобы увидеть результат.");
  const [xrayState, setXrayState] = useState(null);
  const [xrayBusy, setXrayBusy] = useState(false);
  const [createOutput, setCreateOutput] = useState("Здесь появится созданный пользователь.");
  const [provisionOutput, setProvisionOutput] = useState("Здесь появится config, subscription token и результат второго устройства.");
  const [connection, setConnection] = useState(null);
  const [connectionOutput, setConnectionOutput] = useState("Выбери пользователя или вставь User ID, чтобы получить полный набор подключения.");
  const [userToken, setUserToken] = useState("");
  const [loginBusy, setLoginBusy] = useState(false);
  const [loginError, setLoginError] = useState("");
  const [sidebarOpen, setSidebarOpen] = useState(false);
  const [paymentResult, setPaymentResult] = useState(null);
  const [diagnostics, setDiagnostics] = useState([]);
  const [diagnosticsRunning, setDiagnosticsRunning] = useState(false);
  const [forms, setForms] = useState({
    email: "",
    password: "",
    createEmail: "",
    createPassword: "",
    grantUserId: "",
    grantPlan: "pro",
    grantStatus: "active",
    grantMaxDevices: "3",
    grantExpiresAt: "",
    connectionUserId: "",
    testEmail: "",
    testPassword: "",
    testDeviceName: "Test phone",
    testPlatform: "ios",
    testProtocol: "vless",
    billingUserId: "",
    billingPlanCode: "pro",
    billingStatus: "active",
    billingProvider: "manual",
    billingProviderID: "",
    billingCreatePaidInvoice: true,
    invoiceUserId: "",
    invoiceSubscriptionId: "",
    invoiceStatus: "paid",
    invoiceAmountCents: "59900",
    invoiceCurrency: "RUB",
    invoiceProvider: "manual",
    invoiceProviderID: "",
    paymentID: "",
  });

  const api = useApi(adminToken, showToast);

  function showToast(message) {
    setToastText(message);
    window.setTimeout(() => setToastText(""), 3600);
  }

  function setToken(value) {
    if (value) localStorage.setItem(tokenKey, value);
    else localStorage.removeItem(tokenKey);
    setAdminToken(value || "");
  }

  function updateForm(name, value) {
    setForms((current) => ({ ...current, [name]: value }));
  }

  async function refresh() {
    if (!adminToken) {
      setDashboard({});
      setEntitlements([]);
      return;
    }
    const [stats, list, history] = await Promise.allSettled([
      api("/admin/vpn/dashboard"),
      api("/admin/vpn/entitlements"),
      api("/admin/vpn/usage?days=7"),
    ]);
    if (stats.status === "fulfilled") setDashboard(stats.value || {});
    if (list.status === "fulfilled") setEntitlements(Array.isArray(list.value) ? list.value : []);
    if (history.status === "fulfilled") setUsageHistory(Array.isArray(history.value) ? history.value : []);
    const failures = [stats, list, history].filter((result) => result.status === "rejected");
    if (failures.length) showToast(failures.map((result) => result.reason?.message || "Ошибка загрузки").join(" · "));
  }

  async function refreshAudit() {
    if (!adminToken) {
      setAuditLogs([]);
      return;
    }
    const list = await api("/admin/audit?limit=50");
    setAuditLogs(Array.isArray(list) ? list : []);
  }

  async function refreshBilling() {
    if (!adminToken) {
      setBillingPlans([]);
      setBillingSubscriptions([]);
      setBillingInvoices([]);
      return;
    }

    const [plans, subscriptions, invoices, providerStatus] = await Promise.allSettled([
      api("/admin/billing/plans"),
      api("/admin/billing/subscriptions"),
      api("/admin/billing/invoices?limit=50"),
      api("/admin/billing/provider/status"),
    ]);

    if (plans.status === "fulfilled") setBillingPlans(Array.isArray(plans.value) ? plans.value : []);
    if (subscriptions.status === "fulfilled") setBillingSubscriptions(Array.isArray(subscriptions.value) ? subscriptions.value : []);
    if (invoices.status === "fulfilled") setBillingInvoices(Array.isArray(invoices.value) ? invoices.value : []);
    if (providerStatus.status === "fulfilled") setBillingProviderStatus(providerStatus.value || null);
  }

  useEffect(() => {
    refresh().catch((error) => showToast(error.message));
    refreshAudit().catch((error) => showToast(error.message));
    refreshBilling().catch((error) => showToast(error.message));
  }, [adminToken]);

  useEffect(() => {
    if (!adminToken || activePage !== "xray") return;
    api("/xray/health")
      .then((result) => setXrayState(result || null))
      .catch((error) => setXrayOutput(error.message));
  }, [adminToken, activePage]);

  async function login(event) {
    event.preventDefault();
    setLoginBusy(true);
    setLoginError("");
    try {
      const data = await api("/auth/login", {
        method: "POST",
        headers: {
          "X-Device-Fingerprint": `admin-ui-${crypto.randomUUID()}`,
          "X-Device-Name": "Nebula Admin UI",
        },
        body: JSON.stringify({ email: forms.email, password: forms.password }),
      });
      await apiWithToken("/admin/vpn/dashboard", data.access_token);
      setToken(data.access_token);
      showToast("Администратор авторизован");
    } catch (error) {
      setLoginError(error.message || "Не удалось выполнить вход");
    } finally {
      setLoginBusy(false);
    }
  }

  async function verifyPayment(event) {
    event?.preventDefault();
    try {
      let paymentID = forms.paymentID.trim();
      if (!paymentID) {
        const invoices = await api("/admin/billing/invoices?limit=50");
        const latest = (Array.isArray(invoices) ? invoices : []).find((item) => item.provider === "yookassa" && item.provider_invoice_id);
        if (!latest) throw new Error("Платежи YooKassa пока не найдены");
        paymentID = latest.provider_invoice_id;
        updateForm("paymentID", paymentID);
      }
      const result = await api(`/admin/billing/payments/${encodeURIComponent(paymentID)}/verify`);
      setPaymentResult(result);
      showToast(result.paid ? "Платёж подтверждён YooKassa" : `Статус платежа: ${result.status}`);
    } catch (error) {
      showToast(error.message);
    }
  }

  async function runDiagnostics() {
    const checks = [
      ["Admin API и PostgreSQL", "/admin/vpn/dashboard"],
      ["VPN entitlements", "/admin/vpn/entitlements"],
      ["История трафика", "/admin/vpn/usage?days=7"],
      ["Billing plans", "/admin/billing/plans"],
      ["Billing subscriptions", "/admin/billing/subscriptions"],
      ["Billing invoices", "/admin/billing/invoices?limit=1"],
      ["YooKassa configuration", "/admin/billing/provider/status", (result) => result?.configured || "YooKassa credentials are not configured"],
      ["Xray process", "/xray/status", (result) => result?.running || "Xray process is stopped"],
      ["Xray health", "/xray/health", (result) => result?.process || "Xray health reports stopped process"],
      ["Xray version", "/xray/version", (result) => Boolean(result?.version) || "Xray version is unavailable"],
      ["Xray config", "/xray/validate"],
    ];
    setDiagnosticsRunning(true);
    setDiagnostics(checks.map(([name]) => ({ name, status: "pending", duration: 0 })));
    for (let index = 0; index < checks.length; index += 1) {
      const [name, path, validate] = checks[index];
      setDiagnostics((current) => current.map((item, i) => i === index ? { ...item, status: "running" } : item));
      const started = performance.now();
      try {
        const result = await api(path);
        const validation = validate ? validate(result) : true;
        if (validation !== true) throw new Error(String(validation));
        const duration = Math.round(performance.now() - started);
        setDiagnostics((current) => current.map((item, i) => i === index ? { name, status: "passed", duration } : item));
      } catch (error) {
        const duration = Math.round(performance.now() - started);
        setDiagnostics((current) => current.map((item, i) => i === index ? { name, status: "failed", duration, error: error.message } : item));
      }
    }
    setDiagnosticsRunning(false);
  }

  async function createUser(event) {
    event.preventDefault();
    const data = await api("/auth/register", {
      method: "POST",
      body: JSON.stringify({ email: forms.createEmail.trim(), password: forms.createPassword }),
    });
    setCreateOutput(JSON.stringify(data, null, 2));
    if (data?.id) {
      setForms((current) => ({
        ...current,
        grantUserId: data.id,
        connectionUserId: data.id,
        billingUserId: data.id,
        invoiceUserId: data.id,
        testEmail: current.createEmail.trim(),
        testPassword: current.createPassword,
      }));
    }
    showToast("Пользователь создан");
  }

  async function grant(event) {
    event.preventDefault();
    await api(`/admin/users/${forms.grantUserId.trim()}/vpn-access`, {
      method: "PUT",
      body: JSON.stringify({
        plan: forms.grantPlan,
        status: forms.grantStatus,
        max_devices: Number(forms.grantMaxDevices),
        expires_at: forms.grantExpiresAt ? new Date(forms.grantExpiresAt).toISOString() : null,
      }),
    });
    showToast("VPN-доступ сохранён");
    await refresh();
    await refreshAudit();
  }

  async function createBillingSubscription(event) {
    event.preventDefault();
    await api("/admin/billing/subscriptions", {
      method: "POST",
      body: JSON.stringify({
        user_id: forms.billingUserId.trim(),
        plan_code: forms.billingPlanCode,
        status: forms.billingStatus,
        provider: forms.billingProvider,
        provider_subscription_id: forms.billingProviderID,
        create_paid_invoice: Boolean(forms.billingCreatePaidInvoice),
      }),
    });

    showToast("Billing subscription создана, VPN-доступ синхронизирован");
    await refreshBilling();
    await refresh();
  }

  async function createBillingInvoice(event) {
    event.preventDefault();
    await api("/admin/billing/invoices", {
      method: "POST",
      body: JSON.stringify({
        user_id: forms.invoiceUserId.trim(),
        subscription_id: forms.invoiceSubscriptionId.trim(),
        status: forms.invoiceStatus,
        amount_cents: Number(forms.invoiceAmountCents),
        currency: forms.invoiceCurrency,
        provider: forms.invoiceProvider,
        provider_invoice_id: forms.invoiceProviderID,
        metadata: {
          source: "admin_ui",
        },
      }),
    });

    showToast("Инвойс создан");
    await refreshBilling();
  }

  async function updateStatus(action, userID) {
    await api(`/admin/users/${userID}/vpn-access/${action}`, { method: "POST" });
    showToast(`VPN-доступ обновлён: ${action}`);
    await refresh();
    await refreshAudit();
  }

  async function xray(method, path) {
    try {
      const result = await api(path, { method });
      setXrayOutput(JSON.stringify(result || { ok: true }, null, 2));
      if (path === "/xray/status" || path === "/xray/health") setXrayState(result || null);
    } catch (error) {
      setXrayOutput(error.message);
    }
  }

  async function autoStartXray() {
    setXrayBusy(true);
    const report = [];
    const step = async (label, method, path) => {
      const started = performance.now();
      try {
        const result = await api(path, { method });
        report.push({ label, ok: true, duration: Math.round(performance.now() - started), result: result || { ok: true } });
        setXrayOutput(JSON.stringify(report, null, 2));
        return result;
      } catch (error) {
        report.push({ label, ok: false, duration: Math.round(performance.now() - started), error: error.message });
        setXrayOutput(JSON.stringify(report, null, 2));
        throw error;
      }
    };
    try {
      await step("Синхронизация пользователей и config", "POST", "/xray/deploy");
      await step("Проверка config", "GET", "/xray/validate");
      const status = await step("Проверка процесса", "GET", "/xray/status");
      if (!status?.running) await step("Запуск Xray", "POST", "/xray/start");
      await new Promise((resolve) => window.setTimeout(resolve, 450));
      const health = await step("Итоговая проверка", "GET", "/xray/health");
      setXrayState(health);
      if (!health?.process) throw new Error("Xray завершился сразу после запуска. Проверь вывод и error log.");
      showToast("Xray запущен и прошёл проверку");
    } catch (error) {
      showToast(error.message);
    } finally {
      setXrayBusy(false);
    }
  }

  async function testLogin(event) {
    event.preventDefault();
    const data = await api("/auth/login", {
      method: "POST",
      headers: {
        "X-Device-Fingerprint": `admin-test-${crypto.randomUUID()}`,
        "X-Device-Name": "Nebula Admin Test",
      },
      body: JSON.stringify({ email: forms.testEmail, password: forms.testPassword }),
    });
    setUserToken(data.access_token);
    showToast("User token получен и отображён");
  }

  async function provision(event) {
    event.preventDefault();
    const data = await apiWithToken("/vpn/provision", userToken, {
      method: "POST",
      body: JSON.stringify({
        protocol: forms.testProtocol,
        name: forms.testDeviceName,
        platform: forms.testPlatform,
      }),
    });
    setProvisionOutput(JSON.stringify(data, null, 2));
    showToast("Provision выполнен");
    await refresh();
  }

  async function subscription() {
    const data = await apiWithToken("/vpn/subscription", userToken);
    setProvisionOutput(JSON.stringify(data, null, 2));
  }

  async function getConnection(event, explicitUserID) {
    event?.preventDefault();
    const userID = explicitUserID || forms.connectionUserId.trim();
    const data = await api(`/admin/users/${userID}/vpn-connection`);
    const enriched = {
      ...data,
      public_subscription_url: publicURL(data.public_subscription),
      public_subscription_base64_url: publicURL(data.public_subscription_base64),
      authenticated_subscription_url: publicURL(data.authenticated_subscription),
      authenticated_subscription_base64_url: publicURL(data.authenticated_subscription_base64),
    };
    setConnection(enriched);
    setConnectionOutput(JSON.stringify(enriched, null, 2));
    showToast("Данные подключения получены");
  }

  async function getUserConfigs(userID) {
    const data = await api(`/admin/users/${userID}/vpn-connection`);
    const enriched = {
      ...data,
      public_subscription_url: publicURL(data.public_subscription),
      public_subscription_base64_url: publicURL(data.public_subscription_base64),
      authenticated_subscription_url: publicURL(data.authenticated_subscription),
      authenticated_subscription_base64_url: publicURL(data.authenticated_subscription_base64),
    };
    const configs = Array.isArray(enriched.configs) ? enriched.configs : [];
    const output = configs.length
      ? configs.map((item) => `${item.protocol}\n${item.config}`).join("\n\n")
      : JSON.stringify(enriched, null, 2);

    setForms((current) => ({ ...current, connectionUserId: userID }));
    setConnection(enriched);
    setConnectionOutput(output);
    setActivePage("connection");
    showToast(configs.length ? "Configs готовы к выдаче" : "Готовых configs нет, показан connection bundle");
  }

  const filtered = useMemo(() => {
    const query = search.trim().toLowerCase();
    if (!query) return entitlements;
    return entitlements.filter((item) => [item.email, item.user_id, item.plan, item.status]
      .filter(Boolean)
      .some((value) => String(value).toLowerCase().includes(query)));
  }, [entitlements, search]);

  const activeDevices = connection?.devices?.filter((device) => !device.revoked).length || 0;
  const pageTitle = {
    overview: "VPN Operations",
    auth: "Session",
    create: "Create User",
    billing: "Billing",
    xray: "Xray Control",
    access: "VPN Access",
    connection: "Connection Kit",
    fieldTest: "Field Test",
    users: "Users",
    audit: "Audit",
    diagnostics: "System Check",
  }[activePage] || "VPN Operations";

  let pageContent = h(Overview, { dashboard, usageHistory, onRefresh: () => refresh().catch((error) => showToast(error.message)) });

  if (activePage === "auth") {
    pageContent = h(Panel, { id: "authPanel", eyebrow: "Session", title: "Вход администратора", compact: true },
      h("form", { className: "form-grid", onSubmit: login },
        h(Input, { label: "Email", type: "email", value: forms.email, onChange: (v) => updateForm("email", v), autocomplete: "username" }),
        h(Input, { label: "Пароль", type: "password", value: forms.password, onChange: (v) => updateForm("password", v), autocomplete: "current-password" }),
        h("button", { type: "submit" }, "Войти"),
      ),
      h(SecretBox, { label: "Admin JWT token", value: adminToken }),
    );
  }

  if (activePage === "create") {
    pageContent = h(Panel, { id: "create-user", eyebrow: "User factory", title: "Создать пользователя", note: "Создаёт аккаунт и сразу подставляет User ID в формы VPN и Billing." },
      h("form", { className: "create-grid", onSubmit: createUser },
        h(Input, { label: "Email", type: "email", value: forms.createEmail, onChange: (v) => updateForm("createEmail", v) }),
        h(Input, { label: "Пароль", type: "text", value: forms.createPassword, onChange: (v) => updateForm("createPassword", v), minLength: 8 }),
        h("button", { type: "submit" }, "Создать пользователя"),
      ),
      h("pre", { className: "output small-output" }, createOutput),
    );
  }

  if (activePage === "billing") {
    pageContent = h(BillingPanel, {
      plans: billingPlans,
      subscriptions: billingSubscriptions,
      invoices: billingInvoices,
      forms,
      updateForm,
      onRefresh: () => refreshBilling().catch((error) => showToast(error.message)),
      createSubscription: createBillingSubscription,
      createInvoice: createBillingInvoice,
      verifyPayment,
      paymentResult,
      providerStatus: billingProviderStatus,
    });
  }

  if (activePage === "xray") {
    pageContent = h(XrayPanel, { xrayOutput, xray, xrayState, busy: xrayBusy, onAutoStart: autoStartXray });
  }

  if (activePage === "access") {
    pageContent = h(AccessPanel, { forms, updateForm, grant });
  }

  if (activePage === "connection") {
    pageContent = h(ConnectionPanel, {
      forms,
      updateForm,
      getConnection,
      connection,
      connectionOutput,
      activeDevices,
      onCopy: () => navigator.clipboard.writeText(connectionOutput).then(() => showToast("Connection JSON скопирован")),
    });
  }

  if (activePage === "fieldTest") {
    pageContent = h(FieldTestPanel, { forms, updateForm, userToken, setUserToken, testLogin, provision, subscription, provisionOutput });
  }

  if (activePage === "users") {
    pageContent = h(UsersPanel, {
      filtered,
      search,
      setSearch,
      onGrantFill: (userID) => {
        updateForm("grantUserId", userID);
        setActivePage("access");
      },
      onConnection: (userID) => {
        setForms((current) => ({ ...current, connectionUserId: userID }));
        setActivePage("connection");
        getConnection(null, userID).catch((error) => showToast(error.message));
      },
      onConfigs: (userID) => {
        getUserConfigs(userID).catch((error) => showToast(error.message));
      },
      onBilling: (userID) => {
        setForms((current) => ({
          ...current,
          billingUserId: userID,
          invoiceUserId: userID,
        }));
        setActivePage("billing");
      },
      updateStatus,
    });
  }

  if (activePage === "audit") {
    pageContent = h(AuditPanel, { logs: auditLogs, onRefresh: () => refreshAudit().catch((error) => showToast(error.message)) });
  }

  if (activePage === "diagnostics") {
    pageContent = h(DiagnosticsPanel, { diagnostics, running: diagnosticsRunning, onRun: runDiagnostics });
  }

  if (!adminToken) {
    return h(LoginScreen, { forms, updateForm, login, busy: loginBusy, error: loginError, toastText });
  }

  return h("div", { className: "app-shell" },
    h(Sidebar, { activePage, setActivePage, open: sidebarOpen, onClose: () => setSidebarOpen(false) }),
    h("div", { className: "page" },
      h("header", { className: "topbar" },
        h("button", { className: "mobile-menu", type: "button", title: "Открыть меню", onClick: () => setSidebarOpen(true) }, h(Menu, { size: 20 })),
        h("div", { className: "topbar-title" }, h("p", { className: "eyebrow" }, "Production control"), h("h1", null, pageTitle)),
        h("div", { className: "global-search" }, h(Search, { size: 17 }), h("input", { placeholder: "Поиск в разделе", value: search, onChange: (event) => setSearch(event.target.value) })),
        h("div", { className: "session" },
          h("span", { className: "online-dot" }), h("span", null, "Admin online"),
          h("button", { className: "icon-button", title: "Выйти", type: "button", onClick: () => setToken("") }, h(LogOut, { size: 17 })),
        ),
      ),
      h(AnimatePresence, { mode: "wait" }, h(motion.main, {
        className: "layout", key: activePage,
        initial: { opacity: 0, y: 10 }, animate: { opacity: 1, y: 0 }, exit: { opacity: 0, y: -6 },
        transition: { duration: 0.22, ease: "easeOut" },
      }, pageContent)),
    ),
    h("div", { className: `toast${toastText ? " show" : ""}`, role: "status" }, toastText),
  );
}

function Sidebar({ activePage, setActivePage, open, onClose }) {
  const links = [
    ["overview", "Сводка", Gauge],
    ["billing", "Оплата", BadgeDollarSign],
    ["users", "Пользователи", Users],
    ["create", "Создать", Plus],
    ["access", "Доступ", ShieldCheck],
    ["connection", "Конфиги", FileKey],
    ["fieldTest", "Полевой тест", Network],
    ["xray", "Xray", Server],
    ["diagnostics", "Автопроверка", Activity],
    ["audit", "Аудит", ClipboardCopy],
  ];
  return h(React.Fragment, null,
    open ? h("button", { className: "sidebar-backdrop", type: "button", onClick: onClose, "aria-label": "Закрыть меню" }) : null,
    h("aside", { className: `sidebar${open ? " open" : ""}` },
    h("div", { className: "brand" }, h("span", { className: "brand-mark" }, "N"), h("div", null, h("strong", null, "Nebula"), h("span", null, "VPN Admin"))),
    h("button", { className: "sidebar-close", type: "button", onClick: onClose, title: "Закрыть меню" }, h(X, { size: 18 })),
    h("nav", { className: "nav" }, links.map(([page, label, Icon]) => h("button", {
      key: page,
      type: "button",
      className: activePage === page ? "active" : "",
      onClick: () => { setActivePage(page); onClose(); },
    }, h(Icon, { size: 17 }), h("span", null, label), h(ChevronRight, { className: "nav-arrow", size: 15 })))),
    h("div", { className: "sidebar-status" }, h("span", { className: "online-dot" }), h("div", null, h("strong", null, "Core services"), h("span", null, "Monitoring enabled"))),
  ));
}

function Panel({ id, eyebrow, title, note, compact, children }) {
  return h("section", { className: `panel${id === "authPanel" ? " auth-panel" : ""}`, id },
    h("div", { className: `section-head${compact ? " compact" : ""}` },
      h("div", null, h("p", { className: "eyebrow" }, eyebrow), h("h2", null, title), note ? h("p", { className: "section-note" }, note) : null),
    ),
    children,
  );
}

function LoginScreen({ forms, updateForm, login, busy, error, toastText }) {
  return h("main", { className: "login-screen" },
    h(motion.section, {
      className: "login-card",
      initial: { opacity: 0, y: 18, scale: 0.985 },
      animate: { opacity: 1, y: 0, scale: 1 },
      transition: { duration: 0.35, ease: "easeOut" },
    },
    h("div", { className: "login-brand" }, h("span", { className: "brand-mark" }, "N"), h("div", null, h("strong", null, "Nebula Control"), h("span", null, "Secure administration"))),
    h("div", { className: "login-copy" }, h("p", { className: "eyebrow" }, "Protected workspace"), h("h1", null, "Вход администратора"), h("p", null, "Управление пользователями, Xray, оплатами и состоянием инфраструктуры.")),
    h("form", { className: "login-form", onSubmit: login },
      h(Input, { label: "Email", type: "email", value: forms.email, onChange: (v) => updateForm("email", v), autocomplete: "username" }),
      h(Input, { label: "Пароль", type: "password", value: forms.password, onChange: (v) => updateForm("password", v), autocomplete: "current-password" }),
      h("button", { type: "submit", disabled: busy, className: "login-button" }, busy ? h(RefreshCw, { className: "spin", size: 18 }) : h(KeyRound, { size: 18 }), busy ? "Проверяем доступ" : "Войти в панель"),
    ),
    error ? h("div", { className: "login-error", role: "alert" }, h(X, { size: 16 }), h("span", null, error)) : null,
    h("div", { className: "login-security" }, h(ShieldCheck, { size: 18 }), h("span", null, "Вход разрешён только пользователю с ролью admin")),
    ),
    h("div", { className: `toast${toastText ? " show" : ""}`, role: "status" }, toastText),
  );
}

function Input({ label, type = "text", value, onChange, autocomplete, minLength, required = true }) {
  return h("label", null, label, h("input", {
    type,
    value,
    autoComplete: autocomplete || "off",
    minLength,
    required,
    onChange: (event) => onChange(event.target.value),
  }));
}

function Select({ label, value, onChange, options }) {
  return h("label", null, label, h("select", { value, onChange: (event) => onChange(event.target.value) },
    options.map((option) => h("option", { key: option, value: option }, option)),
  ));
}

function Overview({ dashboard, usageHistory, onRefresh }) {
  const metrics = [
    ["Активные", dashboard.active ?? 0],
    ["Всего доступов", dashboard.entitlements ?? 0],
    ["Устройства", `${dashboard.active_devices ?? 0}/${dashboard.device_limit ?? 0}`],
    ["Трафик", formatBytes(dashboard.traffic)],
    ["Stats offline", dashboard.stats_unavailable ?? 0],
  ];
  return h("section", { className: "panel", id: "overview" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "Сводка"), h("h2", null, "Нагрузка и доступы"), h("p", { className: "section-note" }, "Ключевые показатели VPN-сервиса и доступность статистики Xray.")),
      h("button", { type: "button", onClick: onRefresh }, "Обновить"),
    ),
    h("div", { className: "metrics" }, metrics.map(([label, value]) => h("div", { className: "metric", key: label }, h("span", null, label), h("strong", null, value)))),
    h("div", { className: "charts" },
      h(ChartCard, { title: "Статусы", label: `${dashboard.active ?? 0} active` }, h(DonutChart, { values: [dashboard.active, dashboard.paused, dashboard.cancelled, dashboard.expired], colors: ["#32d583", "#fdb022", "#f04438", "#98a2b3"] })),
      h(ChartCard, { title: "Устройства", label: `${dashboard.active_devices ?? 0} / ${dashboard.device_limit ?? 0}` }, h(DonutChart, { values: [dashboard.active_devices, Math.max(0, Number(dashboard.device_limit || 0) - Number(dashboard.active_devices || 0))], colors: ["#0a84ff", "#d0d5dd"] })),
      h(ChartCard, { title: "Трафик", label: formatBytes(dashboard.traffic), wide: true }, h(BarChart, { bars: [{ label: "Upload", value: dashboard.upload, color: "#0a84ff" }, { label: "Download", value: dashboard.download, color: "#30d158" }, { label: "Total", value: dashboard.traffic, color: "#5856d6" }] })),
      h(ChartCard, { title: "Трафик по дням", label: "Последние 7 дней", wide: true }, h(BarChart, { bars: (usageHistory || []).map((item) => ({ label: new Date(item.date).toLocaleDateString("ru-RU", { day: "2-digit", month: "2-digit" }), value: Number(item.upload || 0) + Number(item.download || 0), color: "#0a84ff" })) })),
    ),
  );
}

function XrayPanel({ xrayOutput, xray, xrayState, busy, onAutoStart }) {
  const buttons = [
    ["Status", "GET", "/xray/status", ""],
    ["Health", "GET", "/xray/health", ""],
    ["Version", "GET", "/xray/version", ""],
    ["Validate", "GET", "/xray/validate", ""],
    ["Start", "POST", "/xray/start", ""],
    ["Stop", "POST", "/xray/stop", "danger"],
    ["Restart", "POST", "/xray/restart", "warn"],
    ["Reload", "POST", "/xray/reload", ""],
    ["Deploy + Reload", "POST", "/xray/deploy-reload", "warn"],
  ];
  return h("section", { className: "panel", id: "xray" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "Xray"), h("h2", null, "Управление узлом"), h("p", { className: "section-note" }, "Автозапуск синхронизирует пользователей, проверяет конфиг, запускает процесс и подтверждает результат.")),
      h("button", { type: "button", className: "xray-auto icon-text", disabled: busy, onClick: onAutoStart }, busy ? h(RefreshCw, { className: "spin", size: 17 }) : h(Play, { size: 17 }), busy ? "Запускаю и проверяю" : "Запустить автоматически"),
    ),
    h("div", { className: `xray-state ${xrayState?.process || xrayState?.running ? "running" : "stopped"}` },
      h("span", { className: "state-light" }),
      h("div", null, h("strong", null, xrayState?.process || xrayState?.running ? "Xray работает" : "Xray остановлен"), h("span", null, xrayState?.pid ? `PID ${xrayState.pid}${xrayState.version ? ` · ${xrayState.version.split("\n")[0]}` : ""}` : "Нажмите автозапуск, чтобы выполнить все шаги")),
    ),
    h("details", { className: "advanced-actions" }, h("summary", null, "Ручное управление"),
      h("div", { className: "actions" }, buttons.map(([label, method, path, className]) => h("button", { key: label, type: "button", className, onClick: () => xray(method, path) }, label))),
    ),
    h("pre", { className: "output" }, xrayOutput),
  );
}

function AccessPanel({ forms, updateForm, grant }) {
  return h("section", { className: "panel", id: "access" },
    h("div", { className: "section-head" }, h("div", null, h("p", { className: "eyebrow" }, "Доступ"), h("h2", null, "Выдать или обновить VPN"), h("p", { className: "section-note" }, "Ручное управление тарифом, сроком действия и лимитом устройств."))),
    h("form", { className: "grant-grid", onSubmit: grant },
      h(Input, { label: "User ID", value: forms.grantUserId, onChange: (v) => updateForm("grantUserId", v) }),
      h(Select, { label: "Тариф", value: forms.grantPlan, onChange: (v) => updateForm("grantPlan", v), options: ["starter", "pro", "business"] }),
      h(Select, { label: "Статус", value: forms.grantStatus, onChange: (v) => updateForm("grantStatus", v), options: ["active", "paused", "cancelled"] }),
      h(Input, { label: "Устройств", type: "number", value: forms.grantMaxDevices, onChange: (v) => updateForm("grantMaxDevices", v) }),
      h("label", null, "Истекает", h("input", { type: "datetime-local", value: forms.grantExpiresAt, onChange: (event) => updateForm("grantExpiresAt", event.target.value) })),
      h("button", { type: "submit" }, "Сохранить доступ"),
    ),
  );
}

function BillingPanel({
  plans,
  subscriptions,
  invoices,
  forms,
  updateForm,
  onRefresh,
  createSubscription,
  createInvoice,
  verifyPayment,
  paymentResult,
  providerStatus,
}) {
  return h("section", { className: "page-stack", id: "billing" },
    h("section", { className: "panel" },
      h("div", { className: "section-head" },
        h("div", null,
          h("p", { className: "eyebrow" }, "Billing"),
          h("h2", null, "Тарифы и оплаченный доступ"),
          h("p", { className: "section-note" }, "Создание подписки здесь сразу синхронизирует VPN entitlement пользователя."),
        ),
        h("button", { type: "button", onClick: onRefresh }, "Обновить billing"),
      ),
      h("div", { className: "plan-grid" }, plans.map((plan) => h("div", { className: "plan-card", key: plan.code },
        h("span", null, plan.code),
        h("strong", null, formatMoney(plan.price_cents, plan.currency)),
        h("p", null, plan.description || plan.name),
        h("div", { className: "muted" }, `${plan.max_devices} устройств · ${plan.interval}`),
      ))),
    ),
    h("section", { className: "panel" },
      h("div", { className: "section-head compact" },
        h("div", null, h("p", { className: "eyebrow" }, "YooKassa verification"), h("h2", null, "Проверка оплаты"), h("p", { className: "section-note" }, "Статус запрашивается напрямую у платёжного провайдера.")),
      ),
      h("div", { className: `provider-state ${providerStatus?.configured ? "ready" : "missing"}` },
        h(providerStatus?.configured ? ShieldCheck : X, { size: 20 }),
        h("div", null, h("strong", null, providerStatus?.configured ? "YooKassa подключена" : "YooKassa не настроена"), h("span", null, providerStatus?.configured ? "Ключи найдены, можно проверять платежи" : "Заполните YOOKASSA_SHOP_ID и YOOKASSA_SECRET_KEY, затем перезапустите API")),
      ),
      h("form", { className: "payment-check", onSubmit: verifyPayment },
        h(Input, { label: "Payment ID (необязательно)", value: forms.paymentID, onChange: (v) => updateForm("paymentID", v), required: false }),
        h("button", { type: "submit", className: "icon-text", disabled: !providerStatus?.configured }, h(CreditCard, { size: 17 }), forms.paymentID ? "Проверить платёж" : "Проверить последний платёж"),
      ),
      paymentResult ? h("div", { className: `payment-result ${paymentResult.paid ? "passed" : "pending"}` },
        h(paymentResult.paid ? ShieldCheck : Activity, { size: 22 }),
        h("div", null, h("strong", null, paymentResult.paid ? "Оплата подтверждена" : `Статус: ${paymentResult.status}`), h("span", null, `${paymentResult.amount} ${paymentResult.currency} · ${paymentResult.id}`)),
      ) : null,
    ),
    h("section", { className: "panel" },
      h("div", { className: "section-head compact" },
        h("div", null,
          h("p", { className: "eyebrow" }, "Manual subscription"),
          h("h2", null, "Создать подписку"),
        ),
      ),
      h("form", { className: "billing-grid", onSubmit: createSubscription },
        h(Input, { label: "User ID", value: forms.billingUserId, onChange: (v) => updateForm("billingUserId", v) }),
        h(Select, { label: "Тариф", value: forms.billingPlanCode, onChange: (v) => updateForm("billingPlanCode", v), options: plans.length ? plans.map((plan) => plan.code) : ["starter", "pro", "business"] }),
        h(Select, { label: "Статус", value: forms.billingStatus, onChange: (v) => updateForm("billingStatus", v), options: ["trialing", "active", "past_due", "paused", "cancelled"] }),
        h(Input, { label: "Provider", value: forms.billingProvider, onChange: (v) => updateForm("billingProvider", v) }),
        h(Input, { label: "Provider subscription ID", value: forms.billingProviderID, onChange: (v) => updateForm("billingProviderID", v), required: false }),
        h("label", { className: "check-label" },
          h("input", {
            type: "checkbox",
            checked: forms.billingCreatePaidInvoice,
            onChange: (event) => updateForm("billingCreatePaidInvoice", event.target.checked),
          }),
          h("span", null, "Создать paid invoice"),
        ),
        h("button", { type: "submit" }, "Создать подписку"),
      ),
    ),
    h("section", { className: "panel" },
      h("div", { className: "section-head compact" },
        h("div", null,
          h("p", { className: "eyebrow" }, "Invoice"),
          h("h2", null, "Создать инвойс"),
        ),
      ),
      h("form", { className: "billing-grid", onSubmit: createInvoice },
        h(Input, { label: "User ID", value: forms.invoiceUserId, onChange: (v) => updateForm("invoiceUserId", v) }),
        h(Input, { label: "Subscription ID", value: forms.invoiceSubscriptionId, onChange: (v) => updateForm("invoiceSubscriptionId", v), required: false }),
        h(Select, { label: "Статус", value: forms.invoiceStatus, onChange: (v) => updateForm("invoiceStatus", v), options: ["draft", "open", "paid", "void", "failed"] }),
        h(Input, { label: "Amount cents", type: "number", value: forms.invoiceAmountCents, onChange: (v) => updateForm("invoiceAmountCents", v) }),
        h(Input, { label: "Currency", value: forms.invoiceCurrency, onChange: (v) => updateForm("invoiceCurrency", v) }),
        h(Input, { label: "Provider", value: forms.invoiceProvider, onChange: (v) => updateForm("invoiceProvider", v) }),
        h(Input, { label: "Provider invoice ID", value: forms.invoiceProviderID, onChange: (v) => updateForm("invoiceProviderID", v), required: false }),
        h("button", { type: "submit" }, "Создать инвойс"),
      ),
    ),
    h(BillingSubscriptionsTable, { subscriptions }),
    h(BillingInvoicesTable, { invoices }),
  );
}

function DiagnosticsPanel({ diagnostics, running, onRun }) {
  const passed = diagnostics.filter((item) => item.status === "passed").length;
  const failed = diagnostics.filter((item) => item.status === "failed").length;
  const complete = diagnostics.length > 0 && !running;
  function downloadReport() {
    const report = { checked_at: new Date().toISOString(), scope: "service-health", checks: diagnostics };
    const url = URL.createObjectURL(new Blob([JSON.stringify(report, null, 2)], { type: "application/json" }));
    const link = document.createElement("a");
    link.href = url;
    link.download = "nebula-health-report.json";
    link.click();
    setTimeout(() => URL.revokeObjectURL(url), 1000);
  }
  return h("section", { className: "panel diagnostics-panel" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "One-click health check"), h("h2", null, "Автоматическая проверка системы"), h("p", { className: "section-note" }, "API, база, права администратора, VPN-доступы, статистика, billing и Xray проверяются одним безопасным сценарием.")),
      h("button", { type: "button", className: "icon-text", disabled: running, onClick: () => onRun().catch(() => {}) }, running ? h(RefreshCw, { className: "spin", size: 17 }) : h(Zap, { size: 17 }), running ? "Проверяем" : "Запустить всё"),
      h("button", { type: "button", className: "ghost-dark icon-text", disabled: !complete, onClick: downloadReport }, h(Download, { size: 17 }), "Скачать отчёт"),
    ),
    h("div", { className: "diagnostic-summary" },
      h("div", null, h(CircleGauge, { size: 22 }), h("span", null, "Проверено"), h("strong", null, `${passed + failed}/${diagnostics.length || 11}`)),
      h("div", null, h(ShieldCheck, { size: 22 }), h("span", null, "Исправно"), h("strong", null, passed)),
      h("div", null, h(Activity, { size: 22 }), h("span", null, "Ошибки"), h("strong", null, failed)),
    ),
    diagnostics.length ? h("div", { className: "check-list" }, diagnostics.map((item, index) => h(motion.div, {
      className: `check-row ${item.status}`, key: item.name,
      initial: { opacity: 0, x: -8 }, animate: { opacity: 1, x: 0 }, transition: { delay: index * 0.025 },
    },
    h("span", { className: "check-indicator" }, item.status === "running" ? h(RefreshCw, { className: "spin", size: 15 }) : item.status === "passed" ? h(ShieldCheck, { size: 15 }) : item.status === "failed" ? h(X, { size: 15 }) : null),
    h("div", null, h("strong", null, item.name), item.error ? h("span", null, item.error) : null),
    h("span", { className: "check-time" }, item.duration ? `${item.duration} ms` : item.status),
    ))) : h("div", { className: "empty-check" }, h(Gauge, { size: 34 }), h("strong", null, "Готово к проверке"), h("span", null, "Нажмите одну кнопку, остальное панель сделает автоматически.")),
    complete ? h("div", { className: `check-verdict ${failed ? "failed" : "passed"}` }, failed ? `${failed} систем требуют внимания` : "Все системы отвечают штатно") : null,
  );
}

function BillingSubscriptionsTable({ subscriptions }) {
  return h("section", { className: "panel" },
    h("div", { className: "section-head compact" },
      h("div", null, h("p", { className: "eyebrow" }, "Subscriptions"), h("h2", null, "Активные подписки")),
    ),
    h("div", { className: "table-wrap" },
      h("table", null,
        h("thead", null, h("tr", null, ["User", "Plan", "Status", "Provider", "Period", "Created"].map((head) => h("th", { key: head }, head)))),
        h("tbody", null, subscriptions.length ? subscriptions.map((item) => h("tr", { key: item.id },
          h("td", null, item.user_id, h("div", { className: "muted" }, item.id)),
          h("td", null, item.plan_code),
          h("td", null, h("span", { className: `status ${item.status}` }, item.status)),
          h("td", null, item.provider, h("div", { className: "muted" }, item.provider_subscription_id || "-")),
          h("td", null, `${formatDate(item.current_period_start)} → ${formatDate(item.current_period_end)}`),
          h("td", null, formatDate(item.created_at)),
        )) : h("tr", null, h("td", { colSpan: 6, className: "muted" }, "Подписки не найдены"))),
      ),
    ),
  );
}

function BillingInvoicesTable({ invoices }) {
  return h("section", { className: "panel" },
    h("div", { className: "section-head compact" },
      h("div", null, h("p", { className: "eyebrow" }, "Invoices"), h("h2", null, "Последние инвойсы")),
    ),
    h("div", { className: "table-wrap" },
      h("table", null,
        h("thead", null, h("tr", null, ["User", "Status", "Amount", "Provider", "Paid", "Created"].map((head) => h("th", { key: head }, head)))),
        h("tbody", null, invoices.length ? invoices.map((item) => h("tr", { key: item.id },
          h("td", null, item.user_id, h("div", { className: "muted" }, item.subscription_id || "-")),
          h("td", null, h("span", { className: `status ${item.status}` }, item.status)),
          h("td", null, formatMoney(item.amount_cents, item.currency)),
          h("td", null, item.provider, h("div", { className: "muted" }, item.provider_invoice_id || "-")),
          h("td", null, formatDate(item.paid_at)),
          h("td", null, formatDate(item.created_at)),
        )) : h("tr", null, h("td", { colSpan: 6, className: "muted" }, "Инвойсы не найдены"))),
      ),
    ),
  );
}

function ConnectionPanel({ forms, updateForm, getConnection, connection, connectionOutput, activeDevices, onCopy }) {
  const entitlement = connection?.entitlement || {};
  const account = connection?.account || {};
  const cards = [
    ["Plan", entitlement.plan || "-"],
    ["Status", entitlement.status || "-"],
    ["Devices", `${activeDevices}/${entitlement.max_devices || 0}`],
    ["Traffic", formatBytes(connection?.stats?.traffic || 0)],
    ["Subscription", connection?.public_subscription_url || "-"],
    ["UUID", account.uuid || "-"],
  ];
  return h("section", { className: "panel", id: "connection-kit" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "Connection kit"), h("h2", null, "Все данные подключения"), h("p", { className: "section-note" }, "Subscription links, configs, устройства, public key, short id, токены и live stats по выбранному пользователю.")),
      h("button", { className: "ghost-dark", type: "button", onClick: onCopy }, "Копировать JSON"),
    ),
    h("form", { className: "connection-grid", onSubmit: getConnection },
      h(Input, { label: "User ID", value: forms.connectionUserId, onChange: (v) => updateForm("connectionUserId", v) }),
      h("button", { type: "submit" }, "Получить данные"),
    ),
    h("div", { className: "connection-summary" }, cards.map(([label, value]) => h("div", { className: "mini-card", key: label }, h("span", null, label), h("strong", null, value)))),
    h("div", { className: "token-grid" },
      h(SecretBox, { label: "Subscription token", value: account.subscription_token }),
      h(SecretBox, { label: "Public subscription URL", value: connection?.public_subscription_url }),
      h(SecretBox, { label: "Base64 subscription URL", value: connection?.public_subscription_base64_url }),
    ),
    h("pre", { className: "output" }, connectionOutput),
  );
}

function FieldTestPanel({ forms, updateForm, userToken, setUserToken, testLogin, provision, subscription, provisionOutput }) {
  return h("section", { className: "panel", id: "field-test" },
    h("div", { className: "section-head" }, h("div", null, h("p", { className: "eyebrow" }, "Полевой тест"), h("h2", null, "Provision и второе устройство"), h("p", { className: "section-note" }, "Быстрая проверка пользовательского токена, выдачи config и subscription."))),
    h("form", { className: "test-grid", onSubmit: testLogin },
      h(Input, { label: "Email пользователя", type: "email", value: forms.testEmail, onChange: (v) => updateForm("testEmail", v) }),
      h(Input, { label: "Пароль", type: "password", value: forms.testPassword, onChange: (v) => updateForm("testPassword", v) }),
      h("button", { type: "submit" }, "Получить user token"),
    ),
    h(SecretBox, { label: "User JWT token", value: userToken }),
    h("form", { className: "test-grid", onSubmit: provision },
      h("label", null, "User token", h("input", { value: userToken, required: true, onChange: (event) => setUserToken(event.target.value) })),
      h(Input, { label: "Имя устройства", value: forms.testDeviceName, onChange: (v) => updateForm("testDeviceName", v) }),
      h(Select, { label: "Платформа", value: forms.testPlatform, onChange: (v) => updateForm("testPlatform", v), options: ["ios", "android", "windows", "macos"] }),
      h(Select, { label: "Protocol", value: forms.testProtocol, onChange: (v) => updateForm("testProtocol", v), options: ["vless", "reality", "vmess", "trojan", "shadowsocks"] }),
      h("button", { type: "submit" }, "Provision device"),
      h("button", { className: "ghost-dark", type: "button", onClick: subscription }, "Get subscription"),
    ),
    h("pre", { className: "output" }, provisionOutput),
  );
}

function UsersPanel({ filtered, search, setSearch, onGrantFill, onConnection, onConfigs, onBilling, updateStatus }) {
  return h("section", { className: "panel", id: "users" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "Пользователи"), h("h2", null, "VPN entitlements"), h("p", { className: "section-note" }, "Коммерческие доступы, активные устройства, трафик и быстрые действия.")),
      h("input", { className: "search", placeholder: "Поиск по email, user id, тарифу", value: search, onChange: (event) => setSearch(event.target.value) }),
    ),
    h("div", { className: "table-wrap" },
      h("table", null,
        h("thead", null, h("tr", null, ["Email", "Plan", "Status", "Devices", "Traffic", "Expires", "Actions"].map((head) => h("th", { key: head }, head)))),
        h("tbody", null, filtered.length ? filtered.map((item) => h("tr", { key: item.user_id },
          h("td", null, h("strong", null, item.email), h("div", { className: "muted" }, item.user_id)),
          h("td", null, item.plan),
          h("td", null, h("span", { className: `status ${item.status}` }, item.status)),
          h("td", null, `${item.active_devices}/${item.max_devices}`),
          h("td", null, item.stats_error ? h("span", { className: "muted" }, item.stats_error) : formatBytes(item.traffic)),
          h("td", null, formatDate(item.expires_at)),
          h("td", null, h("div", { className: "actions" },
            h("button", { className: "small ghost-dark", type: "button", onClick: () => onGrantFill(item.user_id) }, "Grant form"),
            h("button", { className: "small ghost-dark", type: "button", onClick: () => onConnection(item.user_id) }, "Connection"),
            h("button", { className: "small ghost-dark", type: "button", onClick: () => onConfigs(item.user_id) }, "Configs"),
            h("button", { className: "small ghost-dark", type: "button", onClick: () => onBilling(item.user_id) }, "Billing"),
            h("button", { className: "small", type: "button", onClick: () => updateStatus("resume", item.user_id) }, "Resume"),
            h("button", { className: "small warn", type: "button", onClick: () => updateStatus("pause", item.user_id) }, "Pause"),
            h("button", { className: "small danger", type: "button", onClick: () => updateStatus("cancel", item.user_id) }, "Cancel"),
          )),
        )) : h("tr", null, h("td", { colSpan: 7, className: "muted" }, "VPN-доступы не найдены"))),
      ),
    ),
  );
}

function AuditPanel({ logs, onRefresh }) {
  return h("section", { className: "panel", id: "audit" },
    h("div", { className: "section-head" },
      h("div", null, h("p", { className: "eyebrow" }, "Audit"), h("h2", null, "Последние действия"), h("p", { className: "section-note" }, "История админских операций для доступа и диагностики.")),
      h("button", { type: "button", onClick: onRefresh }, "Обновить audit"),
    ),
    h("div", { className: "table-wrap" },
      h("table", null,
        h("thead", null, h("tr", null, ["Action", "Actor", "Target", "Metadata", "Created"].map((head) => h("th", { key: head }, head)))),
        h("tbody", null, logs.length ? logs.map((item) => h("tr", { key: item.id },
          h("td", null, h("strong", null, item.action)),
          h("td", { className: "muted" }, item.actor_user_id || "-"),
          h("td", null, item.target_type, h("div", { className: "muted" }, item.target_id || "-")),
          h("td", null, h("code", null, JSON.stringify(item.metadata || {}))),
          h("td", null, formatDate(item.created_at)),
        )) : h("tr", null, h("td", { colSpan: 5, className: "muted" }, "Audit events не найдены"))),
      ),
    ),
  );
}

createRoot(document.getElementById("root")).render(h(App));
