<script setup>
import { ref, computed, onUnmounted } from "vue";
import {
  db,
  ui,
  me,
  fields,
  duplicates,
  save,
  api,
  perform,
  refresh,
  download,
  go,
  open,
  get,
  labels,
  panel,
  toast,
} from "./store";
import Papa from "papaparse";
const dateLabel = (v) => new Date(v).toLocaleString();
const kind = ref(ui.focus || "contact"),
  raw = ref([]),
  headers = ref([]),
  mapping = ref([]),
  preview = ref(null),
  pair = ref(null),
  use = ref([]),
  reverse = ref(false);
const cols = computed(() => [
  "external",
  "name",
  ...(kind.value === "contact"
    ? ["email", "phone", "role", "lifecycle", "source", "companyExternal"]
    : ["domain", "industry", "size"]),
  ...fields(kind.value).map((f) => "custom." + f.id),
]);
const x = computed(() => (reverse.value ? pair.value.y : pair.value.x)),
  y = computed(() => (reverse.value ? pair.value.x : pair.value.y));
function val(o, k) {
  return k === "primary"
    ? get(o.body.primary)?.body.name
    : k.startsWith("custom.")
      ? o.body.custom[k.slice(7)]
      : o.body[k];
}
function label(k) {
  return fields(kind.value).find((v) => "custom." + v.id === k)?.name || k;
}
function sample() {
  download(
    kind.value + "-example.csv",
    kind.value === "company"
      ? "external,name,domain,industry,size\ncompany-1,Sample Studio,sample.example,Design,12\n"
      : "external,name,email,phone,role,lifecycle,source,companyExternal\nperson-1,Jamie Hill,jamie@example.test,,Owner,Lead,Website,\n",
  );
}
function parse(e) {
  const file = e.target.files[0];
  if (!file) return;
  preview.value = null;
  raw.value = [];
  ui.error = "";
  if (file.size > 5000000) {
    ui.error = "Choose a file under 5 MB.";
    return;
  }
  Papa.parse(file, {
    skipEmptyLines: "greedy",
    complete: (res) => {
      if (res.errors.length || res.data.length < 2) {
        ui.error =
          res.errors[0]?.message ||
          "Include a header and at least one data row.";
        return;
      }
      headers.value = res.data.shift();
      raw.value = res.data;
      mapping.value = headers.value.map(
        (h) =>
          cols.value.find((key) =>
            [key, label(key)].some(
              (k) => k.toLowerCase() === h.toLowerCase().trim(),
            ),
          ) || "",
      );
    },
  });
}
function payload() {
  return {
    kind: kind.value,
    rows: raw.value.map((row) =>
      Object.fromEntries(
        mapping.value.flatMap((key, i) => (key ? [[key, row[i] || ""]] : [])),
      ),
    ),
  };
}
async function check() {
  if (
    new Set(mapping.value.filter(Boolean)).size !==
    mapping.value.filter(Boolean).length
  ) {
    ui.error = "Map each property at most once.";
    return;
  }
  preview.value = await perform(() => api("preview", payload()));
}
let timer;
async function run() {
  const result = await save("import", payload(), "Import queued");
  if (result) {
    preview.value = null;
    raw.value = [];
    timer = setInterval(async () => {
      await refresh();
      if (!db.value?.jobs.some((j) => j.status === "ready"))
        clearInterval(timer);
    }, 1200);
  }
}
onUnmounted(() => clearInterval(timer));
async function merge() {
  if (!confirm("Merge both records? This cannot be undone.")) return;
  const result = await save(
    "merge",
    {
      keep: x.value.id,
      drop: y.value.id,
      a: x.value.version,
      b: y.value.version,
      use: use.value,
    },
    "Records merged",
  );
  if (result) open(get(result.id));
}
</script>
<template>
  <div class="stack" v-if="ui.page === 'imports'">
    <h1>Import history</h1>
    <div v-if="me.role !== 'rep'" class="sheet stack">
      <h2>Import a CSV</h2>
      <p class="sub">
        Use UTF-8 with a header row and up to 2,000 records. Each row needs a
        stable external ID. Matching IDs update existing records. Import
        companies before linking contacts.
      </p>
      <div class="row wrap">
        <select
          aria-label="Record type"
          v-model="kind"
          @change="
            raw = [];
            preview = null;
          "
        >
          <option value="contact">Contacts</option>
          <option value="company">Companies</option></select
        ><input
          type="file"
          :key="kind"
          aria-label="CSV file"
          accept=".csv,text/csv"
          @change="parse"
        /><button @click="sample"><I name="Download" />Example CSV</button>
      </div>
      <div class="form" v-if="raw.length">
        <label v-for="(h, i) in headers"
          >{{ h
          }}<select v-model="mapping[i]" @change="preview = null">
            <option value="">Ignore</option>
            <option v-for="col in cols" :value="col">{{ label(col) }}</option>
          </select></label
        >
      </div>
      <button v-if="raw.length" @click="check" :disabled="!!ui.pending">
        Preview {{ raw.length }} rows
      </button>
      <div v-if="preview" class="stack">
        <b
          >{{ preview.created }} new · {{ preview.updated }} updates ·
          {{ preview.skipped }} unchanged ·
          {{ preview.errors.length }} errors</b
        >
        <p class="warn" v-for="err in preview.errors.slice(0, 8)">
          Row {{ err.line }} · {{ err.error }}
        </p>
        <button
          class="primary"
          @click="run"
          :disabled="!!ui.pending || (!preview.created && !preview.updated)"
        >
          Import valid rows
        </button>
      </div>
    </div>
    <div class="sheet row wrap" v-for="j in db.jobs">
      <strong>{{ dateLabel(j.created) }} · {{ j.status }}</strong
      ><span
        >{{ j.progress }} processed · {{ j.result.created || 0 }} created ·
        {{ j.result.updated || 0 }} updated ·
        {{ j.result.skipped || 0 }} unchanged</span
      ><button
        v-if="j.result.errors?.length"
        @click="
          download(
            'errors.csv',
            Papa.unparse(j.result.errors, { escapeFormulae: true }),
          )
        "
      >
        Download {{ j.result.errors.length }} errors</button
      ><button
        v-if="j.status === 'failed'"
        @click="save('retry', { id: j.id }, 'Import queued')"
      >
        Retry
      </button>
    </div>
  </div>
  <div class="stack" v-else>
    <h1>Duplicates</h1>
    <div v-if="!duplicates.length" class="empty sheet">
      <I name="CheckCheck" :size="35" />
      <h2>No matching records</h2>
      <p>
        Matching email addresses, phone numbers and company domains will appear
        here.
      </p>
    </div>
    <div class="sheet row wrap" v-for="p in duplicates" :key="p.x.id + p.y.id">
      <div class="grow">
        <div class="row wrap">
          <button class="link" @click="open(p.x)">{{ p.x.body.name }}</button><I
            name="Link2"
          /><button class="link" @click="open(p.y)">
            {{ p.y.body.name }}
          </button>
        </div>
        <small>Match · {{ p.reason }}</small>
      </div>
      <template v-if="me.role !== 'rep'"
        ><button
          @click="
            save('dismiss', { keep: p.x.id, drop: p.y.id }, 'Match dismissed')
          "
        >
          Dismiss</button
        ><button
          class="primary"
          @click="
            pair = p;
            kind = p.x.kind;
            reverse = false;
            use = [];
            panel('merge');
          "
        >
          Review
        </button></template
      >
    </div>
    <Dialog
      wide
      v-if="ui.panel === 'merge'"
      title="Review duplicate"
      @close="panel('')"
      ><div class="stack">
        <p>
          Keep <strong>{{ x.body.name }}</strong> and its owner. Transfer
          associations and activities. Select any fields to use from the other
          record.
        </p>
        <button
          @click="
            reverse = !reverse;
            use = [];
          "
        >
          Swap records
        </button>
        <div class="tablewrap">
          <table>
            <thead>
              <tr>
                <th>Field</th>
                <th>Keep</th>
                <th>Use other value</th>
              </tr>
            </thead>
            <tbody>
              <tr
                v-for="key in [
                  ...cols.filter(
                    (k) => !['external', 'companyExternal'].includes(k),
                  ),
                  ...(kind === 'contact' ? ['primary'] : []),
                ]"
              >
                <td>{{ label(key) }}</td>
                <td>{{ val(x, key) || "—" }}</td>
                <td>
                  <label class="row"
                    ><input type="checkbox" v-model="use" :value="key" />{{
                      val(y, key) || "—"
                    }}</label
                  >
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <p v-if="ui.error" class="error">{{ ui.error }}</p>
        <button class="primary" @click="merge">Merge records</button>
      </div></Dialog
    >
  </div>
</template>
