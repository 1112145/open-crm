<script setup>
import { tr, message, locale } from "./i18n";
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
const dateLabel = (v) => new Date(v).toLocaleString(locale.value);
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
      : k === "lifecycle"
        ? tr(o.body[k])
        : o.body[k];
}
function label(k) {
  return fields(kind.value).find((v) => "custom." + v.id === k)?.name || tr(k);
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
  if (!confirm(tr("Merge both records? This cannot be undone."))) return;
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
    <h1>{{ tr("Import history") }}</h1>
    <div v-if="me.role !== 'rep'" class="sheet stack">
      <h2>{{ tr("Import a CSV") }}</h2>
      <p class="sub">
        {{
          tr(
            "Use UTF-8 with a header row and up to 2,000 records. Each row needs a stable external ID. Matching IDs update existing records. Import companies before linking contacts.",
          )
        }}
      </p>
      <div class="row wrap">
        <select
          :aria-label="tr('Record type')"
          v-model="kind"
          @change="
            raw = [];
            preview = null;
          "
        >
          <option value="contact">{{ tr("Contacts") }}</option>
          <option value="company">{{ tr("Companies") }}</option></select
        ><input
          type="file"
          :key="kind"
          :aria-label="tr('CSV file')"
          accept=".csv,text/csv"
          @change="parse"
        /><button @click="sample">
          <I name="Download" />{{ tr("Example CSV") }}
        </button>
      </div>
      <div class="form" v-if="raw.length">
        <label v-for="(h, i) in headers"
          >{{ h
          }}<select v-model="mapping[i]" @change="preview = null">
            <option value="">{{ tr("Ignore") }}</option>
            <option v-for="col in cols" :value="col">{{ label(col) }}</option>
          </select></label
        >
      </div>
      <button v-if="raw.length" @click="check" :disabled="!!ui.pending">
        {{ tr("Preview {count} rows", { count: raw.length }) }}
      </button>
      <div v-if="preview" class="stack">
        <b>{{
          tr(
            "{created} new · {updated} updates · {skipped} unchanged · {errors} errors",
            { ...preview, errors: preview.errors.length },
          )
        }}</b>
        <p class="warn" v-for="err in preview.errors.slice(0, 8)">
          {{ tr("Row {line}", { line: err.line }) }} · {{ message(err.error) }}
        </p>
        <button
          class="primary"
          @click="run"
          :disabled="!!ui.pending || (!preview.created && !preview.updated)"
        >
          {{ tr("Import valid rows") }}
        </button>
      </div>
    </div>
    <div class="sheet row wrap" v-for="j in db.jobs">
      <strong>{{ dateLabel(j.created) }} · {{ tr(j.status) }}</strong
      ><span>{{
        tr(
          "{count} processed · {created} created · {updated} updated · {skipped} unchanged",
          {
            count: j.progress,
            created: j.result.created || 0,
            updated: j.result.updated || 0,
            skipped: j.result.skipped || 0,
          },
        )
      }}</span
      ><button
        v-if="j.result.errors?.length"
        @click="
          download(
            'errors.csv',
            Papa.unparse(j.result.errors, { escapeFormulae: true }),
          )
        "
      >
        {{
          tr("Download {count} errors", { count: j.result.errors.length })
        }}</button
      ><button
        v-if="j.status === 'failed'"
        @click="save('retry', { id: j.id }, 'Import queued')"
      >
        {{ tr("Retry") }}
      </button>
    </div>
  </div>
  <div class="stack" v-else>
    <h1>{{ tr("Duplicates") }}</h1>
    <div v-if="!duplicates.length" class="empty sheet">
      <I name="CheckCheck" :size="35" />
      <h2>{{ tr("No matching records") }}</h2>
      <p>
        {{
          tr(
            "Matching email addresses, phone numbers and company domains will appear here.",
          )
        }}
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
        <small>{{ tr("Match") }} · {{ p.reason }}</small>
      </div>
      <template v-if="me.role !== 'rep'"
        ><button
          @click="
            save('dismiss', { keep: p.x.id, drop: p.y.id }, 'Match dismissed')
          "
        >
          {{ tr("Dismiss") }}</button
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
          {{ tr("Review") }}
        </button></template
      >
    </div>
    <Dialog
      wide
      v-if="ui.panel === 'merge'"
      :title="tr('Review duplicate')"
      @close="panel('')"
      ><div class="stack">
        <p>
          {{
            tr(
              "Keep {name} and its owner. Transfer associations and activities. Select any fields to use from the other record.",
              { name: x.body.name },
            )
          }}
        </p>
        <button
          @click="
            reverse = !reverse;
            use = [];
          "
        >
          {{ tr("Swap records") }}
        </button>
        <div class="tablewrap">
          <table>
            <thead>
              <tr>
                <th>{{ tr("Field") }}</th>
                <th>{{ tr("Keep") }}</th>
                <th>{{ tr("Use other value") }}</th>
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
        <p v-if="ui.error" class="error">{{ message(ui.error) }}</p>
        <button class="primary" @click="merge">
          {{ tr("Merge records") }}
        </button>
      </div></Dialog
    >
  </div>
</template>
