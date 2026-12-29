<script setup>
import { tr, message, pipelineLabel, eventLabel } from "./i18n";
import { computed, ref, watch } from "vue";
import {
  ui,
  me,
  selected,
  labels,
  member,
  related,
  fields,
  edit,
  create,
  open,
  go,
  save,
  api,
  date,
  money,
  stage,
  taskIcon,
  overdue,
  clone,
  day,
  get,
} from "./store";
const r = selected;
const links = computed(() => (r.value ? related(r.value) : []));
const events = ref([]),
  type = ref(""),
  who = ref(""),
  since = ref(""),
  limit = ref(10),
  tab = ref("Activity");
const log = computed(() =>
  links.value
    .filter(
      (x) =>
        x.kind === "activity" &&
        (!type.value || x.body.type === type.value) &&
        (!who.value || x.owner === who.value) &&
        (!since.value || day(x.body.at) >= since.value),
    )
    .sort(
      (a, b) =>
        Number(!!b.body.pinned) - Number(!!a.body.pinned) ||
        b.body.at.localeCompare(a.body.at) ||
        b.id.localeCompare(a.id),
    ),
);
const info = computed(() => {
  if (!r.value) return {};
  const b = r.value.body;
  const standard = {
    Owner: member(r.value.owner).name,
    Company: get(b.primary)?.body.name,
    Email: b.email,
    Phone: b.phone,
    Title: b.role,
    Domain: b.domain,
    Industry: b.industry,
    Size: b.size,
    Source: b.source,
    Lifecycle: tr(b.lifecycle),
    Stage: pipelineLabel(stage(b)),
    Amount: r.value.kind === "deal" ? money(b.amount) : null,
    "Expected close": date(b.close) === "—" ? "" : date(b.close),
    Closed: b.closed && date(b.closed, true),
    "Loss reason": b.reason,
    Type: tr(b.type),
    Priority: tr(b.priority),
    Status: tr(b.status),
    Due: b.due && date(b.due, true),
    When: b.at && date(b.at, true),
    Outcome: b.outcome,
    "Next step": b.next,
    "External ID": b.external,
  };
  return [
    ...Object.entries(standard).map(([key, value]) => [tr(key), value]),
    ...fields(r.value.kind).map((f) => [
      f.name,
      f.type === "boolean" ? tr(b.custom?.[f.id]) : b.custom?.[f.id],
    ]),
  ];
});
watch(
  r,
  async (v) => {
    if (v)
      try {
        events.value = await api("history", { id: v.id });
      } catch (e) {
        ui.error = e.message;
      }
  },
  { immediate: true },
);
function relationship(value) {
  return [
    "company",
    "contact",
    "deal",
    "task",
    "activity",
    "Company",
    "Contact",
    "Deal",
    "Employee",
    "Buyer",
    ...Object.values(labels),
  ].includes(value)
    ? tr(value)
    : value;
}
function close() {
  go(ui.page);
}
async function archive() {
  if (
    !confirm(
      tr(
        r.value.archived
          ? "Restore this record?"
          : "Archive this record? You can restore it from Filters.",
      ),
    )
  )
    return;
  if (
    await save(
      "save",
      { ...r.value, archived: !r.value.archived },
      r.value.archived ? "Restored" : "Archived",
    )
  )
    close();
}
function toggle(x, key, value) {
  const data = clone(x);
  data.body[key] = value;
  save("save", data);
}
</script>
<template>
  <Dialog
    :title="
      r ? tr(labels[r.kind]) + ' / ' + tr('Details') : tr('Record unavailable')
    "
    drawer
    @close="close"
  >
    <p v-if="!r" class="empty">
      {{ tr("This record is unavailable in your workspace.") }}
    </p>
    <div v-else class="stack">
      <div class="row">
        <Avatar
          :name="r.body.name"
          :company="['company', 'deal'].includes(r.kind)"
          :size="38"
        />
        <h2 class="grow">{{ r.body.name }}</h2>
        <button v-if="!r.archived" @click="edit(r)">
          <I name="Edit3" />{{ tr("Edit") }}
        </button>
        <button v-if="!r.merged && r.kind !== 'activity'" @click="archive">
          <I :name="r.archived ? 'RotateCcw' : 'Archive'" />{{
            tr(r.archived ? "Restore" : "Archive")
          }}
        </button>
      </div>
      <button v-if="r.merged" @click="open(get(r.merged))">
        {{ tr("Open merged record") }}
      </button>
      <p v-if="ui.error" class="error">{{ message(ui.error) }}</p>
      <div class="facts">
        <template v-for="[key, v] in info"
          ><div v-if="v">
            <small>{{ key }}</small>
            <div>{{ v }}</div>
          </div></template
        >
      </div>
      <p v-if="r.body.text" class="pre">{{ r.body.text }}</p>
      <template
        v-if="!r.archived && ['contact', 'company', 'deal'].includes(r.kind)"
      >
        <div class="row wrap">
          <button
            v-for="t in ['Note', 'Call', 'Meeting']"
            @click="create('activity', { type: t }, r)"
          >
            <I :name="taskIcon[t]" />{{
              tr(
                t === "Note"
                  ? "Add note"
                  : t === "Call"
                    ? "Log call"
                    : "Log meeting",
              )
            }}
          </button>
          <button @click="create('task', {}, r)">
            <I name="SquareCheckBig" />{{ tr("Add task") }}
          </button>
          <button v-if="r.kind !== 'deal'" @click="create('deal', {}, r)">
            <I name="Plus" />{{ tr("Deal") }}
          </button>
          <button v-if="r.kind === 'company'" @click="create('contact', {}, r)">
            <I name="Plus" />{{ tr("Contact") }}
          </button>
        </div>
        <div
          v-for="t in links.filter(
            (x) => x.kind === 'task' && x.body.status === 'Open',
          )"
          class="row box"
        >
          <input
            type="checkbox"
            :aria-label="tr('Complete task')"
            @change="toggle(t, 'status', 'Done')"
          /><button class="link grow" @click="open(t)">{{ t.body.name }}</button
          ><small :class="{ late: overdue(t) }">{{
            date(t.body.due, true)
          }}</small>
        </div>
      </template>
      <div class="tabs">
        <button
          v-for="t in ['Activity', 'Linked records', 'History']"
          :class="{ selected: tab === t }"
          @click="tab = t"
        >
          {{ tr(t) }}
        </button>
      </div>
      <template v-if="tab === 'Activity'">
        <div class="row wrap">
          <select :aria-label="tr('Activity type')" v-model="type">
            <option value="">{{ tr("All activities") }}</option>
            <option value="Call">{{ tr("Call") }}</option>
            <option value="Note">{{ tr("Note") }}</option>
            <option value="Meeting">{{ tr("Meeting") }}</option></select
          ><select v-model="who" :aria-label="tr('Author')">
            <option value="">{{ tr("All authors") }}</option>
            <option
              v-for="id in new Set(
                links.filter((x) => x.kind === 'activity').map((x) => x.owner),
              )"
              :value="id"
            >
              {{ member(id).name }}
            </option></select
          ><input type="date" :aria-label="tr('Since')" v-model="since" />
        </div>
        <p class="empty" v-if="!log.length">
          {{ tr("No activities to show.") }}
        </p>
        <div v-for="x in log.slice(0, limit)" class="box timeline">
          <div class="row">
            <I :name="taskIcon[x.body.type]" /><strong class="grow">{{
              x.body.name
            }}</strong
            ><button
              class="icon"
              :class="{ tint: x.body.pinned }"
              :aria-label="tr('Pin')"
              @click="toggle(x, 'pinned', !x.body.pinned)"
            >
              <I name="Pin" /></button
            ><button
              class="icon"
              :aria-label="tr('Edit activity')"
              @click="edit(x)"
            >
              <I name="Edit3" />
            </button>
          </div>
          <p class="pre">{{ x.body.text }}</p>
          <small
            >{{ tr(x.body.type) }} · {{ member(x.owner).name }} ·
            {{ date(x.body.at, true) }} {{ x.body.outcome }}</small
          >
          <p v-if="x.body.next">{{ tr("Next step") }} · {{ x.body.next }}</p>
        </div>
        <button v-if="log.length > limit" @click="limit += 10">
          {{ tr("Show more") }}
        </button>
      </template>
      <template v-if="tab === 'Linked records'"
        ><p v-if="!links.length" class="empty">{{ tr("No linked records") }}</p>
        <button class="result" v-for="x in links" @click="open(x)">
          <Avatar :name="x.body.name" :company="x.kind === 'company'" /><span
            class="grow"
            >{{ x.body.name }}</span
          ><small
            >{{ r.body.primary === x.id ? tr("Primary") + " · " : ""
            }}{{
              relationship(r.body.links[x.id] || x.body.links[r.id] || x.kind)
            }}</small
          ><I name="ChevronRight" />
        </button>
      </template>
      <template v-if="tab === 'History'"
        ><div class="box" v-for="e in events" :key="e.id">
          <strong>{{ eventLabel(e.action) }}</strong>
          {{
            pipelineLabel({ id: e.detail.stage, name: e.detail.stageName }) ||
            tr(e.detail.lifecycle || e.detail.status)
          }}
          {{ e.detail.owner ? member(e.detail.owner).name : "" }}
          <p v-if="e.detail.previous" class="pre">{{ e.detail.previous }}</p>
          <small>{{ member(e.actor).name }} · {{ date(e.at, true) }}</small>
        </div></template
      >
    </div></Dialog
  >
</template>
