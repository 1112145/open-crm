import { tr, locale, language } from "./i18n.js";
import { reactive, computed, shallowRef, ref } from "vue";
export const db = shallowRef(null),
  me = computed(() => db.value?.me || {}),
  config = computed(() => me.value.config || {}),
  members = computed(() => db.value?.members || []);
export const ui = reactive({
  page: "deal",
  id: "",
  panel: "",
  editing: null,
  search: "",
  message: "",
  error: "",
  pending: 0,
  side: false,
  pipe: "",
  bubble: "",
  focus: null,
  activeFilter: null,
});
export const labels = {
  contact: "Contacts",
  company: "Companies",
  deal: "Deals",
  task: "Tasks",
  activity: "Activities",
  dashboard: "Dashboard",
  settings: "Settings",
  audit: "Audit log",
  imports: "Import history",
  duplicates: "Duplicates",
};
export const singular = {
  contact: "contact",
  company: "company",
  deal: "deal",
  task: "task",
  activity: "activity",
};
export const clone = (x) => JSON.parse(JSON.stringify(x));
export const rows = computed(() => db.value?.rows || []);
export const active = computed(() => rows.value.filter((r) => !r.archived));
export const index = computed(() => new Map(rows.value.map((r) => [r.id, r])));
export const get = (id) => index.value.get(id);
export const member = (id) =>
  members.value.find((m) => m.id === id) || { name: tr("Former teammate") };
export const selected = computed(() => get(ui.id));
export const list = (kind) => active.value.filter((r) => r.kind === kind);
export const related = (r, kind) =>
  active.value.filter(
    (o) =>
      (!kind || o.kind === kind) &&
      (o.body.links?.[r.id] !== undefined ||
        r.body.links?.[o.id] !== undefined),
  );
export const attached = (r, kind) =>
  Object.keys(r.body.links || {})
    .map(get)
    .filter((o) => o && !o.archived && (!kind || o.kind === kind));
export const pipe = computed(
  () =>
    config.value.pipelines?.find((p) => p.id === ui.pipe) ||
    config.value.pipelines?.[0],
);
export const stage = (b) =>
  config.value.pipelines
    ?.find((p) => p.id === b.pipeline)
    ?.stages.find((s) => s.id === b.stage);
export const fold = (s) =>
  String(s ?? "")
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/\u0111/g, "d")
    .trim();
export const search = (r, s) =>
  !s ||
  fold(
    [
      r.body.name,
      r.body.email,
      r.body.domain,
      r.body.phone,
      r.body.external,
      r.body.digits,
      ...attached(r).map((x) => x.body.name),
    ].join(" "),
  ).includes(fold(s));
export const unit = computed(() =>
  ["VND", "JPY"].includes(config.value.currency) ? 1 : 100,
);
export function money(value) {
  return new Intl.NumberFormat(locale.value, {
    style: "currency",
    currency: config.value.currency || "USD",
    minimumFractionDigits: 0,
    maximumFractionDigits: unit.value === 1 ? 0 : 2,
  }).format((value || 0) / unit.value);
}
export const day = (s = new Date()) =>
  new Intl.DateTimeFormat("sv-SE", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
    timeZone: config.value.zone,
  }).format(new Date(s));
export const date = (s, time = false) =>
  s
    ? new Intl.DateTimeFormat(locale.value, {
        month: "short",
        day: "numeric",
        ...(time ? { hour: "numeric", minute: "2-digit" } : {}),
        timeZone: s.length === 10 ? "UTC" : config.value.zone,
      }).format(new Date(s))
    : "—";
export function localTime(s) {
  const d = new Date(s);
  return new Date(+d - d.getTimezoneOffset() * 60000)
    .toISOString()
    .slice(0, 16);
}
export const taskMap = computed(() => {
  const m = new Map();
  for (let r of list("task")
    .filter((t) => t.body.status === "Open")
    .sort((x, y) => x.body.due.localeCompare(y.body.due))) {
    for (let id of Object.keys(r.body.links || {}))
      if (!m.has(id)) m.set(id, r);
  }
  return m;
});
export const overdue = (r) =>
  r.body.status === "Open" && new Date(r.body.due) < new Date();
export const fields = (kind) =>
  (config.value.fields || []).filter((f) => f.kind === kind && !f.archived);
export const taskIcon = {
  Call: "Phone",
  Email: "Mail",
  Meeting: "Video",
  "To-do": "SquareCheckBig",
  Note: "FileText",
};
let timer;
export function toast(text) {
  ui.message = text;
  clearTimeout(timer);
  timer = setTimeout(() => (ui.message = ""), 3200);
}
export function route() {
  const [page, id] = location.hash.slice(1).split("/");
  ui.page = Object.hasOwn(labels, page) ? page : "deal";
  ui.id = id || "";
  ui.side = false;
  ui.panel = "";
  ui.editing = null;
  ui.error = "";
}
export function go(page, id = "") {
  const hash = "#" + page + (id ? "/" + id : "");
  if (location.hash === hash) route();
  else location.hash = hash;
}
export function open(r) {
  if (r) go(ui.page, r.merged || r.id);
}
export function panel(name) {
  ui.error = "";
  ui.panel = name;
  ui.side = false;
}
export function edit(r) {
  ui.editing = clone(r);
  panel("edit");
}
export function create(kind, values = {}, parent = null) {
  const body = {
    name: "",
    custom: {},
    links: {},
    ...({
      contact: { lifecycle: "Lead" },
      task: {
        status: "Open",
        type: "To-do",
        priority: "Normal",
        due: new Date(Date.now() + 3600000).toISOString(),
        remind: 0,
      },
      activity: { type: "Note", at: new Date().toISOString() },
      deal: {
        amount: 0,
        pipeline: pipe.value.id,
        stage: pipe.value.stages[0].id,
      },
    }[kind] || {}),
    ...values,
  };
  if (parent) {
    if (kind === "activity" || kind === "task")
      Object.assign(body.links, parent.body.links);
    body.links[parent.id] = labels[parent.kind];
    if (kind === "contact" && parent.kind === "company")
      body.primary = parent.id;
  }
  edit({ kind, owner: me.value.id, body });
}
let generation = 0;
export async function api(action, payload = {}) {
  const r = await fetch("/api/" + action, {
    method: "POST",
    headers: {
      "Accept-Language": language.value,
      "Content-Type": "application/json",
      "X-Open-CRM": "1",
    },
    body: JSON.stringify(payload),
  });
  if (r.status === 401 && action !== "login") {
    db.value = null;
    generation++;
  }
  const data = await r.json();
  if (!r.ok) throw new Error(data.error || "Request failed.");
  return data;
}
export async function refresh() {
  const id = ++generation,
    old = db.value;
  const data = await api("state", {
    stamp: old?.me.data_stamp,
    user: old?.me.id,
  });
  if (!data.rows) data.rows = old.rows;
  if (id === generation) db.value = data;
}
export async function perform(fn) {
  ui.error = "";
  ui.pending++;
  try {
    return await fn();
  } catch (e) {
    ui.error = e.message || "Please try again.";
    return null;
  } finally {
    ui.pending--;
  }
}
export async function save(
  action,
  data,
  message = "Changes saved",
  close = true,
) {
  const previousPanel = ui.panel,
    previousEditor = ui.editing;
  return perform(async () => {
    const result = await api(action, data);
    await refresh();
    if (close && previousPanel === ui.panel && previousEditor === ui.editing)
      panel("");
    if (message) toast(result.message || message);
    return result;
  });
}
export function download(name, text) {
  const a = document.createElement("a");
  a.href = URL.createObjectURL(
    new Blob(["\ufeff" + text], { type: "text/csv;charset=utf-8" }),
  );
  a.download = name;
  a.click();
  setTimeout(() => URL.revokeObjectURL(a.href), 5000);
}
export function duplicateKeys(r) {
  const b = r.body;
  return r.kind === "contact"
    ? [b.email?.toLowerCase(), b.digits || b.phone?.replace(/\D/g, "")].filter(
        Boolean,
      )
    : r.kind === "company"
      ? [
          b.domain
            ?.toLowerCase()
            .replace(/^https?:\/\/|^www\./g, "")
            .split("/")[0],
        ].filter(Boolean)
      : [];
}
export const duplicates = computed(() => {
  const seen = new Map(),
    pairs = new Map(),
    ignored = new Set(db.value?.dismissed);
  for (let r of active.value) {
    for (let k of duplicateKeys(r)) {
      let key = r.kind + k;
      if (seen.has(key)) {
        let x = seen.get(key),
          p = [r.id, x.id].sort().join(":");
        if (!ignored.has(p)) pairs.set(p, { x, y: r, reason: k });
      } else seen.set(key, r);
    }
  }
  return [...pairs.values()];
});

// Prefer a direct name match over a mention on a related record.
export function rankedSearch(records, query, limit = 20) {
  const q = fold(query),
    exact = [],
    names = [],
    indirect = [];
  for (const r of records) {
    if (r.kind === "activity") continue;
    const name = fold(r.body.name);
    if (name === q) exact.push(r);
    else if (name.includes(q)) names.push(r);
    else if (indirect.length < limit && search(r, q)) indirect.push(r);
    if (exact.length === limit || (!q && names.length >= limit)) break;
  }
  return [...exact, ...names, ...indirect].slice(0, limit);
}
