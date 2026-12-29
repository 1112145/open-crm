<script setup>
import { tr, pipelineLabel, locale } from "./i18n";
import { ref, computed } from "vue";
import {
  ui,
  list,
  member,
  members,
  day,
  date,
  overdue,
  money,
  stage,
  config,
  go,
  open,
} from "./store";
const owner = ref(""),
  pipeline = ref(""),
  team = ref(""),
  from = ref(""),
  to = ref("");
const eligible = (r) =>
  (!owner.value || owner.value === r.owner) &&
  (!team.value || member(r.owner).team === team.value);
const range = (d) =>
  (!from.value && !to.value) ||
  (d && (!from.value || d >= from.value) && (!to.value || d <= to.value));
const deals = computed(() =>
  list("deal").filter(
    (r) =>
      eligible(r) &&
      (!pipeline.value || pipeline.value === r.body.pipeline) &&
      range(r.body.closed ? day(r.body.closed) : r.body.close),
  ),
);
const tasks = computed(() =>
  list("task").filter(
    (t) =>
      overdue(t) &&
      eligible(t) &&
      range(day(t.body.due)) &&
      (!pipeline.value ||
        list("deal").some(
          (d) => t.body.links[d.id] && d.body.pipeline === pipeline.value,
        )),
  ),
);
const group = (s) => deals.value.filter((r) => stage(r.body)?.status === s);
const total = (items) => items.reduce((a, b) => a + b.body.amount, 0);
const stats = computed(() => {
  const active = group("open"),
    won = group("won"),
    closed = [...won, ...group("lost")];
  return [
    ["Open pipeline", money(total(active)), "Columns3", active],
    ["Won revenue", money(total(won)), "Wallet", won],
    [
      "Win rate",
      closed.length
        ? new Intl.NumberFormat(locale.value, {
            style: "percent",
            maximumFractionDigits: 1,
          }).format(won.length / closed.length)
        : "—",
      "Target",
      closed,
    ],
    ["Overdue tasks", tasks.value.length, "Clock3", tasks.value],
  ];
});
const bars = computed(() =>
  config.value.pipelines
    .filter((p) => !pipeline.value || pipeline.value === p.id)
    .flatMap((p) =>
      p.stages.map((s) => ({
        name:
          (config.value.pipelines.length > 1 ? pipelineLabel(p) + " · " : "") +
          pipelineLabel(s),
        rows: deals.value.filter(
          (r) => r.body.stage === s.id && r.body.pipeline === p.id,
        ),
      })),
    ),
);
function drill(items, kind = "deal") {
  ui.activeFilter = { kind, ids: items.map((x) => x.id) };
  go(kind);
}
</script>
<template>
  <div class="pagehead">
    <h1>{{ tr("Dashboard") }}</h1>
    <button @click="owner = pipeline = team = from = to = ''">
      {{ tr("Reset filters") }}
    </button>
  </div>
  <div class="toolbar wrap report-filters">
    <select v-model="pipeline" :aria-label="tr('Pipeline')">
      <option value="">{{ tr("All pipelines") }}</option>
      <option v-for="p in config.pipelines" :value="p.id">
        {{ pipelineLabel(p) }}
      </option>
    </select>
    <select :aria-label="tr('Team')" v-model="team">
      <option value="">{{ tr("All teams") }}</option>
      <option v-for="t in new Set(members.map((m) => m.team))">{{ t }}</option>
    </select>
    <select v-model="owner" :aria-label="tr('Owner')">
      <option value="">{{ tr("All owners") }}</option>
      <option v-for="m in members" :value="m.id">{{ m.name }}</option></select
    ><span class="grow"></span
    ><input type="date" :aria-label="tr('Start')" v-model="from" />–<input
      type="date"
      :aria-label="tr('End')"
      v-model="to"
    />
  </div>
  <div class="stats">
    <button
      class="sheet metric"
      v-for="([name, value, icon, items], i) in stats"
      @click="drill(items, i === 3 ? 'task' : 'deal')"
    >
      <span class="row"
        ><I :name="icon" />{{ tr(name) }}<span class="grow"></span
        ><I name="ArrowUpRight" /></span
      ><strong>{{ value }}</strong
      ><small
        >{{ items.length }}
        {{ tr(i === 3 ? "tasks" : i === 2 ? "closed deals" : "deals") }}</small
      >
    </button>
  </div>
  <div class="split">
    <div class="sheet stack">
      <h2>{{ tr("Pipeline by stage") }}</h2>
      <button v-for="(bar, i) in bars" class="bar" @click="drill(bar.rows)">
        <span class="row"
          ><span class="grow">{{ bar.name }} · {{ bar.rows.length }}</span
          ><strong>{{ money(total(bar.rows)) }}</strong></span
        >
        <div>
          <i
            :style="{
              width:
                (100 * total(bar.rows)) /
                  Math.max(1, ...bars.map((g) => total(g.rows))) +
                '%',
              background: [
                '#518bf4',
                '#9970ea',
                '#f4a736',
                '#20abbc',
                '#19aa82',
                '#dd6274',
              ][i % 6],
            }"
          ></i>
        </div>
      </button>
    </div>
    <div class="sheet stack">
      <h2>{{ tr("Overdue follow-ups") }}</h2>
      <p class="empty" v-if="!tasks.length">{{ tr("No overdue work.") }}</p>
      <button class="result" v-for="r in tasks.slice(0, 8)" @click="open(r)">
        <Avatar :name="member(r.owner).name" /><span class="grow">{{
          r.body.name
        }}</span
        ><small class="late">{{ date(r.body.due, true) }}</small>
      </button>
    </div>
  </div>
  <p class="footnote">
    {{
      tr(
        "Dates use expected close for open deals, actual close for wins and losses, and due date for tasks. Win rate is wins divided by all closed deals. Reopened deals return to open pipeline.",
      )
    }}
  </p>
</template>
