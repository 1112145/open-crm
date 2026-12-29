// Run against a disposable workspace created with BENCHMARK_FIXTURES=true.
import { performance } from "node:perf_hooks";
const { BASE_URL, ADMIN_EMAIL, ADMIN_PASSWORD, WORKSPACE } = process.env;
let cookie = "";
async function post(action, input) {
  const res = await fetch(BASE_URL + "/api/" + action, {
    method: "POST",
    headers: { "Content-Type": "application/json", "X-Open-CRM": "1", cookie },
    body: JSON.stringify(input),
  });
  if (!res.ok) throw Error(action + " returned " + res.status);
  if (action === "login") cookie = res.headers.get("set-cookie").split(";")[0];
  return (await res.arrayBuffer()).byteLength;
}
await post("login", {
  email: ADMIN_EMAIL,
  password: ADMIN_PASSWORD,
  workspace: WORKSPACE,
});
for (const [task, action, data] of [
  ["search", "search", { q: "person 99" }],
  ["contact page", "search", { kind: "contact" }],
  ["deal page", "search", { kind: "deal" }],
  ["full snapshot", "state", {}],
]) {
  const times = [];
  const bytes = await post(action, data);
  await Promise.all(
    Array.from({ length: 10 }, async () => {
      for (let i = 0; i < (action === "state" ? 3 : 10); i++) {
        const t = performance.now();
        await post(action, data);
        times.push(performance.now() - t);
      }
    }),
  );
  times.sort((a, b) => a - b);
  console.log(
    task,
    bytes,
    "bytes",
    times.length,
    "samples, p95",
    Math.round(times[Math.ceil(0.95 * times.length) - 1]),
    "ms",
  );
}
