<script setup>
import {
  tr,
  message,
  pipelineLabel,
  locale,
  isDefaultLabel,
  filterLabels,
} from "./i18n";
import { ref, computed, watch, nextTick } from "vue";
import {
  db,
  ui,
  labels,
  singular,
  me,
  members,
  member,
  config,
  pipe,
  rows,
  active,
  fields,
  taskMap,
  day,
  date,
  money,
  unit,
  stage,
  search,
  get,
  attached,
  related,
  edit,
  create,
  go,
  open,
  save,
  api,
  perform,
  toast,
  panel,
  clone,
  overdue,
  download,
  taskIcon,
  fold,
} from "./store";
import Papa from "papaparse";
const k = ui.page,
  deals = k === "deal",
  tasks = k === "task",
  admin = computed(() => me.value.role !== "rep");
const defaults = {
  company: ["domain", "industry", "size", "owner", "updated"],
  contact: ["email", "company", "lifecycle", "phone", "owner"],
  task: ["status", "type", "priority", "due", "owner", "related"],
  deal: ["company", "amount", "stage", "close", "owner", "task"],
};
const caption = {
  name: "Name",
  company: "Company",
  updated: "Last updated",
  lifecycle: "Lifecycle",
  owner: "Owner",
  task: "Next task",
  next: "Next step",
  reason: "Loss reason",
  external: "External ID",
  role: "Job title",
  close: "Close date",
  related: "Related to",
  due: "Due date",
};
const options = computed(() => [
  ...new Set([
    ...defaults[k],
    "updated",
    ...{
      contact: ["source", "role", "external"],
      company: ["external"],
      deal: ["next", "reason"],
      task: [],
    }[k],
    ...fields(k).map((f) => f.id),
  ]),
]);
const label = (id) =>
  fields(k).find((f) => f.id === id)?.name ||
  tr(caption[id] || id.charAt(0).toUpperCase() + id.slice(1));
const initial = () => ({
  q: "",
  owner: "",
  cols: [...defaults[k]],
  sort: tasks ? "due" : "updated",
  desc: !tasks,
  group: "all",
  rules: [],
  archive: false,
  team: "",
  from: "",
  to: "",
  queue: "Open",
  name: "",
  shared: false,
});
const f = ref(initial()),
  pick = ref(""),
  mode = ref(deals ? localStorage.getItem("dealMode") || "board" : "list"),
  drop = ref(""),
  drag = ref(null),
  limit = ref(50),
  checked = ref([]),
  to = ref(""),
  take = ref(20),
  scope = ref(null);
ui.pipe = pipe.value?.id;
const views = computed(() => db.value.views.filter((v) => v.spec.kind === k));
const company = (r) => get(r.body.primary) || attached(r, "company")[0];
function prop(r, key) {
  const b = r.body;
  switch (key) {
    case "owner":
      return member(r.owner).name;
    case "company":
      return company(r)?.body.name;
    case "stage":
      return stage(b)?.name;
    case "updated":
      return r.updated;
    case "related":
      return attached(r)
        .map((x) => x.body.name)
        .join(", ");
    case "task":
      return taskMap.value.get(r.id)?.body.name;
    case "amount":
      return b.amount / unit.value;
  }
  return b.custom?.[key] ?? b[key] ?? "";
}
function isTranslatedField(key) {
  return (
    ["status", "lifecycle", "priority", "type"].includes(key) ||
    fields(k).some((f) => f.id === key && f.type === "boolean")
  );
}
function show(r, key) {
  if (key === "amount") return money(r.body.amount);
  if (["close", "due", "updated"].includes(key))
    return date(prop(r, key), key === "due");
  if (key === "stage") return pipelineLabel(stage(r.body)) || "—";
  const value = prop(r, key);
  return (isTranslatedField(key) ? tr(value) : value) || "—";
}
function compare(r, rule) {
  if (rule.key !== "name" && !options.value.includes(rule.key)) return false;
  const raw = prop(r, rule.key),
    v = fold(raw),
    p = fold(rule.value);
  if (rule.op === "contains" || rule.op === "is") {
    const labels =
      isTranslatedField(rule.key) ||
      (rule.key === "stage" && isDefaultLabel(stage(r.body)))
        ? filterLabels(raw)
        : [raw];
    return labels.some((label) =>
      rule.op === "is" ? fold(label) === p : fold(label).includes(p),
    );
  }
  if (rule.op === "empty") return !v;
  return rule.op === "above" ? Number(v) > Number(p) : Number(v) < Number(p);
}
const filtered = computed(() => {
  let x = f.value,
    today = day();
  const allowed = scope.value ? new Set(scope.value) : null;
  return rows.value
    .filter((r) => {
      if (
        r.kind !== k ||
        r.archived !== x.archive ||
        r.merged ||
        (allowed && !allowed.has(r.id))
      )
        return false;
      if (deals && r.body.pipeline !== pipe.value.id && !allowed) return false;
      if (
        (x.owner && r.owner !== x.owner) ||
        (x.team && x.team !== member(r.owner).team) ||
        !search(r, x.q)
      )
        return false;
      if (tasks && !allowed) {
        const s = x.queue,
          d = day(r.body.due);
        if (
          s === "Overdue"
            ? !overdue(r)
            : s === "Today"
              ? r.body.status !== "Open" || d !== today
              : s === "Upcoming"
                ? r.body.status !== "Open" || d <= today
                : s !== "All" && r.body.status !== s
        )
          return false;
      }
      const dt = deals ? r.body.close : day(tasks ? r.body.due : r.updated);
      if ((x.from && (!dt || dt < x.from)) || (x.to && (!dt || dt > x.to)))
        return false;
      return (
        !x.rules.length ||
        x.rules[x.group === "all" ? "every" : "some"]((t) => compare(r, t))
      );
    })
    .sort((a, b) => {
      const u = prop(a, x.sort),
        v = prop(b, x.sort);
      return (
        (x.desc ? -1 : 1) *
        (typeof u === "number"
          ? u - v
          : String(u ?? "").localeCompare(v ?? "", locale.value))
      );
    });
});
const sum = (rs) => rs.reduce((s, r) => s + r.body.amount, 0);
const columns = computed(() =>
  pipe.value.stages.map((s, i) => ({
    ...s,
    color:
      s.status === "won"
        ? "#19aa82"
        : s.status === "lost"
          ? "#dd6274"
          : ["#518bf4", "#9970ea", "#f4a736", "#20abbc", "#6381e5"][i % 5],
    rows: filtered.value.filter((r) => r.body.stage === s.id),
  })),
);
const shown = computed(() => filtered.value.slice(0, limit.value));
const onBoard = computed(
  () => mode.value === "board" && !f.value.archive && !scope.value,
);
const allSelected = computed(
  () =>
    shown.value.length &&
    shown.value.every((r) => checked.value.includes(r.id)),
);
function reset() {
  pick.value = "";
  f.value = initial();
  scope.value = null;
}
function applyView() {
  let spec = views.value.find((v) => v.id === pick.value)?.spec;
  f.value = spec ? { ...initial(), ...clone(spec) } : initial();
  scope.value = null;
}
function sort(key) {
  f.value.desc = f.value.sort === key ? !f.value.desc : false;
  f.value.sort = key;
}
function switchMode(m) {
  mode.value = m;
  localStorage.setItem("dealMode", m);
}
function setPipe() {
  ui.pipe = pipe.value.id;
  scope.value = null;
}
function change(r, id) {
  drag.value = null;
  drop.value = "";
  const s = pipe.value.stages.find((s) => s.id === id);
  if (!s || r.body.stage === id) return;
  const x = clone(r);
  x.body.stage = id;
  if (s.status === "lost" || s.required?.length) {
    edit(x);
    return;
  }
  save(
    "save",
    x,
    tr("Deal moved to {stage}", { stage: pipelineLabel(s) }),
  ).then((result) => {
    if (!result)
      perform(async () => {
        db.value = await api("state");
      });
  });
}
function jump(r) {
  open(r);
}
async function exportData() {
  await perform(async () => {
    const res = await api("export", { ids: filtered.value.map((r) => r.id) });
    const available = new Set(res.rows.map((r) => r.id));
    const cols = ["name", ...f.value.cols];
    const lines = filtered.value
      .filter((r) => available.has(r.id))
      .map((r) => cols.map((c) => prop(r, c)));
    download(
      k + "s.csv",
      Papa.unparse([cols, ...lines], { escapeFormulae: true }),
    );
    toast(tr("Exported {count} records", { count: lines.length }));
  });
}
function done(r) {
  let x = clone(r);
  x.body.status = x.body.status === "Done" ? "Open" : "Done";
  save("save", x, "Task updated");
}
watch(
  [f, () => ui.pipe],
  () => {
    limit.value = 50;
    checked.value = [];
  },
  { deep: true },
);
if (ui.activeFilter?.kind === k) {
  scope.value = ui.activeFilter.ids;
  ui.activeFilter = null;
}
</script>
<template>
  <div class="records">
    <div class="pagehead">
      <div class="row">
        <h1>{{ tr(labels[k]) }}</h1>
        <span class="count">{{ filtered.length }}</span>
      </div>
      <div class="row actions">
        <button
          v-if="['contact', 'company'].includes(k) && admin"
          @click="
            ui.focus = k;
            go('imports');
          "
        >
          <I name="Upload" />{{ tr("Import") }}
        </button>
        <button
          v-if="k !== 'task' && admin && !f.archive"
          :title="tr('Export filtered records')"
          :aria-label="tr('Export filtered records')"
          @click="exportData"
        >
          <I name="Download" /><span class="desktop">{{ tr("Export") }}</span>
        </button>
        <button class="primary" @click="create(k)">
          <I name="Plus" />{{ tr("Add {kind}", { kind: tr(singular[k]) }) }}
        </button>
      </div>
    </div>
    <div class="toolbar">
      <div class="segment" v-if="deals && !scope && !f.archive">
        <button
          :aria-label="tr('Board')"
          :class="{ on: onBoard }"
          @click="switchMode('board')"
        >
          <I name="Columns3" /><span>{{ tr("Board") }}</span></button
        ><button
          :aria-label="tr('List')"
          :class="{ on: !onBoard }"
          @click="switchMode('list')"
        >
          <I name="Table2" /><span>{{ tr("List") }}</span>
        </button>
      </div>
      <select
        class="strong"
        v-if="deals && !scope"
        :aria-label="tr('Pipeline')"
        v-model="ui.pipe"
        @change="setPipe"
      >
        <option v-for="p in config.pipelines" :value="p.id">
          {{ pipelineLabel(p) }}
        </option>
      </select>
      <select
        v-if="tasks && !scope"
        v-model="f.queue"
        :aria-label="tr('Task queue')"
      >
        <option
          v-for="s in [
            'Open',
            'Overdue',
            'Today',
            'Upcoming',
            'Done',
            'Cancelled',
            'All',
          ]"
          :value="s"
        >
          {{ tr(s) }}
        </option>
      </select>
      <select
        v-if="!deals || views.length"
        :aria-label="tr('Saved views')"
        v-model="pick"
        @change="applyView"
      >
        <option value="">
          {{ tr("All {kind}", { kind: tr(labels[k]).toLowerCase() }) }}
        </option>
        <option v-for="v in views" :value="v.id">{{ v.spec.name }}</option>
      </select>
      <div class="grow"></div>
      <div class="inputicon">
        <I name="Search" :size="16" /><input
          type="search"
          v-model="f.q"
          :placeholder="
            tr('Search {kind}', { kind: tr(labels[k]).toLowerCase() })
          "
          :aria-label="
            tr('Search {kind}', { kind: tr(labels[k]).toLowerCase() })
          "
        />
      </div>
      <select :aria-label="tr('Owner')" v-model="f.owner">
        <option value="">{{ tr("All owners") }}</option>
        <option v-for="m in members" :value="m.id">{{ m.name }}</option>
      </select>
      <button
        :class="{
          tint: f.rules.length || f.archive || f.team || f.from || f.to,
        }"
        @click="panel('filter')"
      >
        <I name="ListFilter" />{{ tr("Filters")
        }}<span v-if="f.rules.length">{{ f.rules.length }}</span>
      </button>
    </div>
    <div
      class="row strip"
      v-if="
        scope ||
        f.archive ||
        f.rules.length ||
        f.from ||
        f.to ||
        f.team ||
        checked.length
      "
    >
      <strong v-if="scope">{{ tr("Dashboard selection") }}</strong><span
        v-if="f.archive"
        >{{ tr("Archived records") }}</span
      ><span v-if="f.from || f.to">{{ f.from }} – {{ f.to }}</span
      >{{ f.team
      }}<span v-for="rule in f.rules"
        >{{ label(rule.key) }} {{ tr(rule.op) }} {{ rule.value }}</span
      >
      <template v-if="checked.length"
        ><strong>{{ tr("{count} selected", { count: checked.length }) }}</strong
        ><button
          @click="
            to = '';
            panel('assign');
          "
        >
          {{ tr("Assign owner") }}
        </button></template
      ><button class="quiet" @click="reset">{{ tr("Clear") }}</button>
    </div>
    <div class="board" v-if="onBoard">
      <section
        v-for="col in columns"
        :key="col.id"
        class="lane"
        :class="{ dropping: drop === col.id }"
        @dragover.prevent="drop = col.id"
        @drop.prevent="drag && change(drag, col.id)"
        :style="{ '--tone': col.color }"
      >
        <div class="lanehead">
          <div class="row">
            <i class="dot"></i
            ><strong class="grow truncate">{{ pipelineLabel(col) }}</strong
            ><span class="badge">{{ col.rows.length }}</span
            ><button
              class="icon"
              :aria-label="
                tr('Add deal to {stage}', { stage: pipelineLabel(col) })
              "
              @click="create('deal', { stage: col.id })"
            >
              <I name="Plus" :size="16" />
            </button>
          </div>
          <b>{{ money(sum(col.rows)) }}</b>
        </div>
        <article
          class="card"
          v-for="r in col.rows.slice(0, take)"
          :key="r.id"
          @click="jump(r)"
          draggable="true"
          @dragstart="
            (e) => {
              drag = r;
              e.dataTransfer.setData('text/plain', r.id);
            }
          "
          @dragend="
            drag = null;
            drop = '';
          "
        >
          <div class="row cardtop">
            <Avatar
              :name="company(r)?.body.name || r.body.name"
              company
              :size="23"
            /><span class="truncate grow">{{
              company(r)?.body.name || tr("Independent")
            }}</span
            ><button
              class="icon"
              :aria-label="tr('Edit deal')"
              @click.stop="edit(r)"
            >
              <I name="Ellipsis" />
            </button>
          </div>
          <button class="cardname" @click.stop="jump(r)">
            {{ r.body.name }}
          </button>
          <div class="price">{{ money(r.body.amount) }}</div>
          <div class="row cardmeta">
            <Avatar :name="member(r.owner).name" :size="23" /><span
              class="grow"
            ></span
            ><span class="tiny"
              ><I name="CalendarDays" :size="14" />{{
                date(r.body.close)
              }}</span
            >
            <div class="move" @click.stop>
              <I name="ChevronsUpDown" :size="14" /><select
                :aria-label="tr('Move {name}', { name: r.body.name })"
                :value="r.body.stage"
                @change="
                  (e) => {
                    change(r, e.target.value);
                    e.target.value = r.body.stage;
                  }
                "
              >
                <option v-for="s in columns" :value="s.id">
                  {{ pipelineLabel(s) }}
                </option>
              </select>
            </div>
          </div>
          <div
            v-if="col.status === 'open'"
            class="next"
            :class="{ late: taskMap.get(r.id) && overdue(taskMap.get(r.id)) }"
          >
            <template v-if="taskMap.get(r.id)"
              ><I
                :name="taskIcon[taskMap.get(r.id).body.type]"
                :size="14"
              /><span class="truncate">{{
                taskMap.get(r.id).body.name
              }}</span></template
            ><template v-else
              ><I name="Clock3" :size="14" />{{ tr("No next task") }}</template
            >
          </div>
        </article>
        <button v-if="col.rows.length > take" @click="take += 20" class="quiet">
          {{ tr("Load more") }}
        </button>
        <button class="laneadd" @click="create('deal', { stage: col.id })">
          <I name="Plus" :size="15" />{{ tr("Add deal") }}
        </button>
      </section>
    </div>
    <template v-else>
      <div v-if="!filtered.length" class="empty sheet">
        <I name="FolderOpen" :size="32" />
        <h3>
          {{ tr("No {kind} here yet", { kind: tr(labels[k]).toLowerCase() }) }}
        </h3>
        <button @click="reset">{{ tr("Reset filters") }}</button><button
          class="primary"
          @click="create(k)"
        >
          {{ tr("Add {kind}", { kind: tr(k) }) }}
        </button>
      </div>
      <div v-else class="tablewrap">
        <table>
          <thead>
            <tr>
              <th v-if="admin && !tasks && !f.archive">
                <input
                  type="checkbox"
                  :aria-label="tr('Select visible')"
                  :checked="!!allSelected"
                  @change="checked = allSelected ? [] : shown.map((x) => x.id)"
                />
              </th>
              <th v-for="key in ['name', ...f.cols]">
                <button class="sort" @click="sort(key)">
                  {{ label(key) }}
                  <I
                    :size="13"
                    v-if="f.sort === key"
                    :name="f.desc ? 'ArrowDown' : 'ArrowUp'"
                  />
                </button>
              </th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in shown" :key="r.id" @click="jump(r)">
              <td v-if="admin && !tasks && !f.archive" @click.stop>
                <input
                  type="checkbox"
                  v-model="checked"
                  :value="r.id"
                  :aria-label="tr('Select {name}', { name: r.body.name })"
                />
              </td>
              <td>
                <div class="row">
                  <input
                    type="checkbox"
                    v-if="tasks && !r.archived"
                    :checked="r.body.status === 'Done'"
                    :aria-label="tr('Complete task')"
                    @click.stop="done(r)"
                  /><Avatar
                    v-if="!tasks"
                    :name="r.body.name"
                    :company="k !== 'contact'"
                  /><button class="link" @click.stop="jump(r)">
                    {{ r.body.name }}
                  </button>
                </div>
              </td>
              <td v-for="key in f.cols">
                <span
                  :class="{
                    tiny: true,
                    late: key === 'due' && overdue(r),
                    pill: ['stage', 'status', 'lifecycle'].includes(key),
                  }"
                  ><Avatar
                    v-if="key === 'owner'"
                    :name="member(r.owner).name"
                    :size="23"
                  />{{ show(r, key) }}</span
                >
              </td>
              <td>
                <button
                  class="icon"
                  v-if="!r.archived"
                  @click.stop="edit(r)"
                  :aria-label="tr('Edit {name}', { name: r.body.name })"
                >
                  <I name="Edit3" :size="15" />
                </button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <button v-if="filtered.length > limit" @click="limit += 50">
        {{ tr("Show more") }}
      </button>
    </template>
    <Dialog
      v-if="ui.panel === 'assign'"
      :title="tr('Change owner')"
      @close="panel('')"
      ><div class="stack">
        <p>
          {{
            tr(
              "Reassign {count} selected records. You may lose access to these records.",
              { count: checked.length },
            )
          }}
        </p>
        <select :aria-label="tr('New owner')" v-model="to">
          <option disabled value="">{{ tr("Select owner") }}</option>
          <option v-for="m in members.filter((x) => x.active)" :value="m.id">
            {{ m.name }}
          </option>
        </select>
        <button
          :disabled="!to"
          class="primary"
          @click="
            save('bulk', { owner: to, ids: checked }).then((x) => {
              if (x) checked = [];
            })
          "
        >
          {{ tr("Confirm assignment") }}
        </button>
        <p class="error" v-if="ui.error">{{ message(ui.error) }}</p>
      </div></Dialog
    >
    <Dialog
      v-if="ui.panel === 'filter'"
      :title="tr('Filters and views')"
      @close="panel('')"
      wide
    >
      <div class="stack">
        <div class="row">
          <label class="grow"
            >{{ tr("Team")
            }}<select v-model="f.team">
              <option value="">{{ tr("All teams") }}</option>
              <option v-for="t in new Set(members.map((m) => m.team))">
                {{ t }}
              </option>
            </select></label
          >
          <label class="row"
            ><input type="checkbox" v-model="f.archive" />{{
              tr("Archived only")
            }}</label
          >
        </div>
        <div class="row">
          <label class="grow"
            >{{
              tr(deals ? "Closing from" : tasks ? "Due from" : "Updated from")
            }}<input type="date" v-model="f.from" /></label
          ><label class="grow"
            >{{ tr("Through") }}<input type="date" v-model="f.to"
          /></label>
        </div>
        <label
          >{{ tr("Match")
          }}<select v-model="f.group">
            <option value="all">{{ tr("All conditions") }}</option>
            <option value="any">{{ tr("Any condition") }}</option>
          </select></label
        >
        <div class="row" v-for="(rule, i) in f.rules">
          <select :aria-label="tr('Property')" v-model="rule.key">
            <option v-for="h in ['name', ...options]" :value="h">
              {{ label(h) }}
            </option></select
          ><select :aria-label="tr('Operator')" v-model="rule.op">
            <option
              v-for="op in ['contains', 'is', 'empty', 'above', 'below']"
              :value="op"
            >
              {{ tr(op) }}
            </option></select
          ><input
            v-if="rule.op !== 'empty'"
            :placeholder="tr('Value')"
            v-model="rule.value"
          /><button
            class="icon"
            :aria-label="tr('Remove condition')"
            @click="f.rules.splice(i, 1)"
          >
            <I name="X" />
          </button>
        </div>
        <button
          @click="f.rules.push({ key: 'name', op: 'contains', value: '' })"
        >
          <I name="Plus" />{{ tr("Add condition") }}
        </button>
        <strong>{{ tr("List columns") }}</strong>
        <div class="row wrap">
          <label class="row" v-for="key in options"
            ><input type="checkbox" v-model="f.cols" :value="key" />{{
              label(key)
            }}</label
          >
        </div>
        <div class="row">
          <label class="grow"
            >{{ tr("Save as a new view")
            }}<input v-model="f.name" :placeholder="tr('View name')" /></label
          ><label class="row"
            ><input type="checkbox" v-model="f.shared" />{{
              tr("Share with team")
            }}</label
          >
        </div>
        <div class="error" v-if="ui.error">{{ message(ui.error) }}</div>
        <footer>
          <button class="quiet" @click="reset">{{ tr("Reset") }}</button><button
            v-if="views.some((v) => v.id === pick && v.person === me.id)"
            @click="save('view', { id: pick }, 'Deleted view').then(reset)"
          >
            {{ tr("Delete view") }}</button
          ><button
            :disabled="!f.name"
            @click="
              save(
                'view',
                { spec: { ...f, kind: k }, shared: f.shared },
                'View saved',
              )
            "
          >
            {{ tr("Save view") }}</button
          ><button class="primary" @click="panel('')">
            {{ tr("Show {count}", { count: filtered.length }) }}
          </button>
        </footer>
      </div></Dialog
    >
  </div>
</template>
