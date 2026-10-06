import React, { useCallback, useEffect, useMemo, useState } from "react";
import { createRoot } from "react-dom/client";
import { motion, AnimatePresence } from "framer-motion";
import { Activity, AlertTriangle, Check, Gauge, MemoryStick, RefreshCw, Server, ShieldCheck } from "lucide-react";
import "./telegram.css";

const tg = window.Telegram?.WebApp;
tg?.ready();
tg?.expand();
tg?.setHeaderColor?.("#111714");
tg?.setBackgroundColor?.("#0d120f");

async function api(path, options = {}) {
  const response = await fetch(`/api/v1/telegram${path}`, {
    ...options,
    headers: { "Content-Type": "application/json", "X-Telegram-Init-Data": tg?.initData || "", ...(options.headers || {}) },
  });
  if (!response.ok) throw new Error((await response.text()).trim() || `HTTP ${response.status}`);
  return response.status === 204 ? null : response.json();
}

const modeLabels = { active: "Работает", maintenance: "Обслуживание", drain: "Вывод", disabled: "Отключён", inactive: "Неактивен" };
const healthLabels = { online: "Онлайн", degraded: "Нагрузка", offline: "Нет связи" };

function Metric({ icon: Icon, label, value }) {
  return <div className="tg-metric"><Icon size={16}/><span>{label}</span><strong>{value}</strong></div>;
}

function NodeCard({ node, busy, onStatus }) {
  const metrics = node.metrics;
  return <motion.article layout initial={{opacity:0,y:8}} animate={{opacity:1,y:0}} className="tg-node">
    <header><div className={`tg-health ${node.health}`}/><div><h3>{node.name}</h3><p>{node.city || node.country} · {node.host}:{node.port}</p></div><span className={`tg-state ${node.health}`}>{healthLabels[node.health]}</span></header>
    <div className="tg-metrics">
      <Metric icon={Gauge} label="CPU" value={metrics ? `${metrics.cpu_percent.toFixed(0)}%` : "—"}/>
      <Metric icon={MemoryStick} label="RAM" value={metrics ? `${metrics.memory_percent.toFixed(0)}%` : "—"}/>
      <Metric icon={Activity} label="Сессии" value={metrics?.active_sessions ?? "—"}/>
    </div>
    <div className="tg-modes">{["active","maintenance","drain","disabled"].map(mode=><button key={mode} disabled={busy||node.status===mode} className={node.status===mode?"selected":""} onClick={()=>onStatus(node.id,mode)}>{modeLabels[mode]}</button>)}</div>
  </motion.article>;
}

function App() {
  const [nodes,setNodes]=useState([]),[incidents,setIncidents]=useState([]),[loading,setLoading]=useState(true),[busy,setBusy]=useState(""),[error,setError]=useState("");
  const load=useCallback(async()=>{setError("");try{const [n,i]=await Promise.all([api("/operations"),api("/incidents")]);setNodes(n);setIncidents(i.filter(x=>x.status!=="resolved"));}catch(e){setError(e.message)}finally{setLoading(false)}},[]);
  useEffect(()=>{load();const timer=setInterval(load,30000);return()=>clearInterval(timer)},[load]);
  const summary=useMemo(()=>({online:nodes.filter(n=>n.health==="online").length,issues:nodes.filter(n=>n.health!=="online").length}),[nodes]);
  async function setStatus(id,status){setBusy(id);try{await api(`/nodes/${id}/status`,{method:"PUT",body:JSON.stringify({status})});tg?.HapticFeedback?.notificationOccurred("success");await load()}catch(e){setError(e.message)}finally{setBusy("")}}
  async function acknowledge(id){setBusy(id);try{await api(`/incidents/${id}/acknowledge`,{method:"POST"});await load()}catch(e){setError(e.message)}finally{setBusy("")}}
  async function scan(){setBusy("scan");try{await api("/incidents/scan",{method:"POST"});await load()}catch(e){setError(e.message)}finally{setBusy("")}}
  return <main className="tg-app">
    <header className="tg-top"><div className="tg-brand"><span><Server size={21}/></span><div><b>Nebula Control</b><small>VPN infrastructure</small></div></div><button className="tg-icon" onClick={load} aria-label="Обновить"><RefreshCw size={19} className={loading?"spin":""}/></button></header>
    <section className="tg-summary"><div><ShieldCheck size={20}/><span>Онлайн</span><strong>{summary.online}</strong></div><div className={summary.issues?"danger":""}><AlertTriangle size={20}/><span>Проблемы</span><strong>{summary.issues}</strong></div></section>
    <AnimatePresence>{error&&<motion.div className="tg-error" initial={{opacity:0}} animate={{opacity:1}} exit={{opacity:0}}>{error}</motion.div>}</AnimatePresence>
    <section className="tg-section"><div className="tg-heading"><div><small>ИНФРАСТРУКТУРА</small><h2>Серверы</h2></div><span>{nodes.length}</span></div>{loading&&!nodes.length?<div className="tg-loading">Загрузка состояния…</div>:nodes.map(n=><NodeCard key={n.id} node={n} busy={busy===n.id} onStatus={setStatus}/>)}</section>
    <section className="tg-section"><div className="tg-heading"><div><small>МОНИТОРИНГ</small><h2>Инциденты</h2></div><button className="tg-scan" disabled={busy==="scan"} onClick={scan}><RefreshCw size={15}/> Проверить</button></div>{!incidents.length?<div className="tg-empty"><Check size={22}/> Активных ошибок нет</div>:incidents.map(x=><article className="tg-incident" key={x.id}><AlertTriangle size={19}/><div><b>{x.node_name}: {healthLabels[x.kind]||x.kind}</b><small>{new Date(x.opened_at).toLocaleString("ru-RU")}</small></div>{x.status==="open"&&<button disabled={busy===x.id} onClick={()=>acknowledge(x.id)}>Принять</button>}</article>)}</section>
  </main>;
}

createRoot(document.getElementById("telegram-root")).render(<App/>);
