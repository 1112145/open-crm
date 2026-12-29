<script setup>
import { ref, computed } from "vue";
import {
  ui,
  me,
  fields,
  config,
  unit,
  members,
  member,
  active,
  get,
  save,
  stage,
  duplicateKeys,
  search,
  localTime,
  panel,
  open,
  labels,
} from "./store";
const r = ui.editing,
  b = r.body,
  k = r.kind,
  title = r.id ? "Edit " : "New ";
const amount = ref((b.amount || 0) / unit.value),
  when = ref(localTime(b.due || b.at || new Date())),
  q = ref("");
const candidates = computed(() =>
  active.value
    .filter(
      (x) =>
        ({
          contact: ["company"],
          company: [],
          deal: ["company", "contact"],
          task: ["company", "contact", "deal"],
          activity: ["company", "contact", "deal"],
        })[k].includes(x.kind) &&
        !Object.hasOwn(b.links, x.id) &&
        search(x, q.value),
    )
    .slice(0, 8),
);
const pipeline = computed(() =>
  config.value.pipelines.find((x) => x.id === b.pipeline),
);
const matches = computed(() =>
  active.value
    .filter(
      (x) =>
        x.kind === k &&
        x.id !== r.id &&
        duplicateKeys(x).some((key) =>
          duplicateKeys({ ...r, body: { ...b, digits: null } }).includes(key),
        ),
    )
    .slice(0, 4),
);
const manual = ref(false);
async function submit() {
  if (k === "task") b.due = new Date(when.value).toISOString();
  if (k === "activity") b.at = new Date(when.value).toISOString();
  if (k === "deal") b.amount = Math.round(amount.value * unit.value);
  if (matches.value.length && !manual.value) {
    ui.error = "Review possible duplicates before saving.";
    return;
  }
  const result = await save(
    "save",
    r,
    r.id ? "Record updated" : "Record created",
  );
  if (result && ui.id && r.id === ui.id && !get(r.id)) location.hash = ui.page;
}
function unlink(id) {
  delete b.links[id];
  if (b.primary === id) b.primary = "";
}
</script>
<template>
  <Dialog :title="title + k" @close="panel('')" wide>
    <form class="form" @submit.prevent="submit">
      <label class="full"
        >{{
          k === "activity"
            ? "Subject"
            : k === "task"
              ? "Task name"
              : k === "contact"
                ? "Full name"
                : k === "deal"
                  ? "Deal name"
                  : "Company name"
        }}<input
          required
          autofocus
          v-model.trim="b.name"
          maxlength="300"
          placeholder="Enter a name"
      /></label>
      <template v-if="k === 'contact'">
        <label>Email<input type="email" v-model.trim="b.email" /></label
        ><label>Phone<input type="tel" v-model="b.phone" /></label>
        <label>Job title<input v-model="b.role" /></label
        ><label>Source<input v-model="b.source" /></label>
        <label
          >Lifecycle stage<select v-model="b.lifecycle">
            <option
              v-for="s in [
                'Lead',
                'Qualified',
                'Opportunity',
                'Customer',
                'Other',
              ]"
            >
              {{ s }}
            </option>
          </select></label
        ></template
      >
      <template v-if="k === 'company'"
        ><label
          >Domain<input v-model="b.domain" placeholder="example.com" /></label
        ><label>Industry<input v-model="b.industry" /></label
        ><label>Company size<input v-model="b.size" /></label
      ></template>
      <template v-if="k === 'deal'">
        <label
          >Amount ({{ config.currency }})<input
            type="number"
            required
            min="0"
            :step="1 / unit"
            v-model.number="amount"
        /></label>
        <label
          >Expected close<input
            type="date"
            v-model="b.close"
            :required="stage(b)?.required?.includes('close')"
        /></label>
        <label
          >Pipeline<select
            v-model="b.pipeline"
            @change="b.stage = pipeline.stages[0].id"
          >
            <option v-for="p in config.pipelines" :value="p.id">
              {{ p.name }}
            </option>
          </select></label
        >
        <label
          >Stage<select aria-label="Stage" v-model="b.stage">
            <option v-for="s in pipeline.stages" :value="s.id">
              {{ s.name }}
            </option>
          </select></label
        >
        <label class="full" v-if="stage(b)?.status === 'lost'"
          >Loss reason<input required v-model.trim="b.reason"
        /></label>
        <label
          >Next step<input
            v-model="b.next"
            :required="stage(b)?.required?.includes('next')"
        /></label>
      </template>
      <template v-if="k === 'task' || k === 'activity'">
        <label
          >Type<select v-model="b.type">
            <option
              v-for="type in k === 'task'
                ? ['To-do', 'Call', 'Email', 'Meeting']
                : ['Note', 'Call', 'Meeting']"
            >
              {{ type }}
            </option>
          </select></label
        >
        <label
          >{{ k === "task" ? "Due" : "Occurred" }} (device time)<input
            type="datetime-local"
            v-model="when"
            required
        /></label>
        <template v-if="k === 'task'">
          <label
            >Priority<select v-model="b.priority">
              <option v-for="p in ['Low', 'Normal', 'High']">{{ p }}</option>
            </select></label
          >
          <label
            >Status<select v-model="b.status">
              <option v-for="s in ['Open', 'Done', 'Cancelled']">
                {{ s }}
              </option>
            </select></label
          >
          <label
            >Reminder<select v-model.number="b.remind">
              <option :value="-1">Off</option>
              <option :value="0">At due time</option>
              <option v-for="n in [15, 30, 60, 1440]" :value="n">
                {{ n }} minutes before
              </option>
            </select></label
          >
        </template>
        <template v-else
          ><label>Outcome<input v-model="b.outcome" /></label
          ><label>Next step<input v-model="b.next" /></label
          ><label class="row"
            ><input type="checkbox" v-model="b.pinned" />Pin to top</label
          ></template
        >
        <label class="full">Notes<textarea v-model="b.text" rows="4" /></label>
      </template>
      <label v-if="k !== 'activity'"
        >Owner<select required v-model="r.owner" :disabled="me.role === 'rep'">
          <option v-for="m in members.filter((m) => m.active)" :value="m.id">
            {{ m.name }}
          </option>
        </select></label
      >
      <label v-if="['contact', 'company'].includes(k)"
        >External ID<input
          v-model.trim="b.external"
          placeholder="Optional import key"
      /></label>
      <div v-if="matches.length" class="full warn stack">
        <strong>Possible duplicate</strong
        ><button
          type="button"
          class="quiet"
          v-for="x in matches"
          @click="open(x)"
        >
          {{ x.body.name }} <I name="ArrowUpRight" /></button
        ><label class="row"
          ><input type="checkbox" v-model="manual" /> Save as distinct
          records</label
        >
      </div>
      <label v-for="f in fields(k)" :key="f.id"
        >{{ f.group ? f.group + " · " : "" }}{{ f.name }}
        <select
          v-if="['select', 'boolean'].includes(f.type)"
          v-model="b.custom[f.id]"
        >
          <option value="">Unset</option>
          <option
            v-for="val in f.type === 'select'
              ? f.options.split(',')
              : ['true', 'false']"
          >
            {{ val }}
          </option>
        </select>
        <input
          v-else
          :type="f.type"
          :value="b.custom[f.id]"
          @input="b.custom[f.id] = $event.target.value"
          step="any"
      /></label>
      <div class="full stack" v-if="k !== 'company'">
        <label
          >Linked records<input
            type="search"
            v-model="q"
            :placeholder="
              k === 'contact' ? 'Search companies' : 'Find a related record'
            "
        /></label>
        <div v-if="q" class="choices">
          <button
            type="button"
            class="result"
            v-for="x in candidates"
            @click="
              b.links[x.id] = x.kind === 'company' ? 'Company' : x.kind;
              if (k === 'contact' && !b.primary) b.primary = x.id;
              q = '';
            "
          >
            {{ x.body.name }} <small>{{ x.kind }}</small>
          </button>
          <p v-if="!candidates.length">No matches</p>
        </div>
        <div class="row" v-for="(v, id) in b.links" :key="id">
          <span class="grow truncate">{{ get(id)?.body.name }}</span><template
            v-if="k === 'contact'"
            ><input
              aria-label="Relationship"
              v-model="b.links[id]"
              style="width: 28%"
            /><label class="row"
              ><input
                type="radio"
                v-model="b.primary"
                :value="id"
              />Primary</label
            ></template
          ><button
            type="button"
            class="icon"
            aria-label="Unlink"
            @click="unlink(id)"
          >
            <I name="X" />
          </button>
        </div>
      </div>
      <p class="full error" role="alert" v-if="ui.error">{{ ui.error }}</p>
      <footer class="full">
        <button type="button" @click="panel('')">Cancel</button
        ><button class="primary" :disabled="!!ui.pending">
          {{ r.id ? "Save changes" : "Create " + k }}
        </button>
      </footer>
    </form></Dialog
  >
</template>
