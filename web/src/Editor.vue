<script setup>
import { tr, message, pipelineLabel } from "./i18n";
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
  title = computed(() =>
    tr(r.id ? "Edit {kind}" : "New {kind}", { kind: tr(k) }),
  );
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
  <Dialog :title="title" @close="panel('')" wide>
    <form class="form" @submit.prevent="submit">
      <label class="full"
        >{{
          tr(
            k === "activity"
              ? "Subject"
              : k === "task"
                ? "Task name"
                : k === "contact"
                  ? "Full name"
                  : k === "deal"
                    ? "Deal name"
                    : "Company name",
          )
        }}<input
          required
          autofocus
          v-model.trim="b.name"
          maxlength="300"
          :placeholder="tr('Enter a name')"
      /></label>
      <template v-if="k === 'contact'">
        <label
          >{{ tr("Email") }}<input type="email" v-model.trim="b.email" /></label
        ><label>{{ tr("Phone") }}<input type="tel" v-model="b.phone" /></label>
        <label>{{ tr("Job title") }}<input v-model="b.role" /></label
        ><label>{{ tr("Source") }}<input v-model="b.source" /></label>
        <label
          >{{ tr("Lifecycle stage")
          }}<select v-model="b.lifecycle">
            <option
              v-for="s in [
                'Lead',
                'Qualified',
                'Opportunity',
                'Customer',
                'Other',
              ]"
              :value="s"
            >
              {{ tr(s) }}
            </option>
          </select></label
        ></template
      >
      <template v-if="k === 'company'"
        ><label
          >{{ tr("Domain")
          }}<input v-model="b.domain" placeholder="example.com" /></label
        ><label>{{ tr("Industry") }}<input v-model="b.industry" /></label
        ><label>{{ tr("Company size") }}<input v-model="b.size" /></label
      ></template>
      <template v-if="k === 'deal'">
        <label
          >{{ tr("Amount") }} ({{ config.currency }})<input
            type="number"
            required
            min="0"
            :step="1 / unit"
            v-model.number="amount"
        /></label>
        <label
          >{{ tr("Expected close")
          }}<input
            type="date"
            v-model="b.close"
            :required="stage(b)?.required?.includes('close')"
        /></label>
        <label
          >{{ tr("Pipeline")
          }}<select
            v-model="b.pipeline"
            @change="b.stage = pipeline.stages[0].id"
          >
            <option v-for="p in config.pipelines" :value="p.id">
              {{ pipelineLabel(p) }}
            </option>
          </select></label
        >
        <label
          >{{ tr("Stage")
          }}<select :aria-label="tr('Stage')" v-model="b.stage">
            <option v-for="s in pipeline.stages" :value="s.id">
              {{ pipelineLabel(s) }}
            </option>
          </select></label
        >
        <label class="full" v-if="stage(b)?.status === 'lost'"
          >{{ tr("Loss reason") }}<input required v-model.trim="b.reason"
        /></label>
        <label
          >{{ tr("Next step")
          }}<input
            v-model="b.next"
            :required="stage(b)?.required?.includes('next')"
        /></label>
      </template>
      <template v-if="k === 'task' || k === 'activity'">
        <label
          >{{ tr("Type")
          }}<select v-model="b.type">
            <option
              v-for="type in k === 'task'
                ? ['To-do', 'Call', 'Email', 'Meeting']
                : ['Note', 'Call', 'Meeting']"
              :value="type"
            >
              {{ tr(type) }}
            </option>
          </select></label
        >
        <label
          >{{ tr(k === "task" ? "Due (device time)" : "Occurred (device time)")
          }}<input type="datetime-local" v-model="when" required
        /></label>
        <template v-if="k === 'task'">
          <label
            >{{ tr("Priority")
            }}<select v-model="b.priority">
              <option v-for="p in ['Low', 'Normal', 'High']" :value="p">
                {{ tr(p) }}
              </option>
            </select></label
          >
          <label
            >{{ tr("Status")
            }}<select v-model="b.status">
              <option v-for="s in ['Open', 'Done', 'Cancelled']" :value="s">
                {{ tr(s) }}
              </option>
            </select></label
          >
          <label
            >{{ tr("Reminder")
            }}<select v-model.number="b.remind">
              <option :value="-1">{{ tr("Off") }}</option>
              <option :value="0">{{ tr("At due time") }}</option>
              <option v-for="n in [15, 30, 60, 1440]" :value="n">
                {{ tr("{minutes} minutes before", { minutes: n }) }}
              </option>
            </select></label
          >
        </template>
        <template v-else
          ><label>{{ tr("Outcome") }}<input v-model="b.outcome" /></label
          ><label>{{ tr("Next step") }}<input v-model="b.next" /></label
          ><label class="row"
            ><input type="checkbox" v-model="b.pinned" />{{
              tr("Pin to top")
            }}</label
          ></template
        >
        <label class="full"
          >{{ tr("Notes") }}<textarea v-model="b.text" rows="4" />
        </label>
      </template>
      <label v-if="k !== 'activity'"
        >{{ tr("Owner")
        }}<select required v-model="r.owner" :disabled="me.role === 'rep'">
          <option v-for="m in members.filter((m) => m.active)" :value="m.id">
            {{ m.name }}
          </option>
        </select></label
      >
      <label v-if="['contact', 'company'].includes(k)"
        >{{ tr("External ID")
        }}<input
          v-model.trim="b.external"
          :placeholder="tr('Optional import key')"
      /></label>
      <div v-if="matches.length" class="full warn stack">
        <strong>{{ tr("Possible duplicate") }}</strong><button
          type="button"
          class="quiet"
          v-for="x in matches"
          @click="open(x)"
        >
          {{ x.body.name }} <I name="ArrowUpRight" /></button
        ><label class="row"
          ><input type="checkbox" v-model="manual" />
          {{ tr("Save as distinct records") }}</label
        >
      </div>
      <label v-for="f in fields(k)" :key="f.id"
        >{{ f.group ? f.group + " · " : "" }}{{ f.name }}
        <select
          v-if="['select', 'boolean'].includes(f.type)"
          v-model="b.custom[f.id]"
        >
          <option value="">{{ tr("Unset") }}</option>
          <option
            v-for="val in f.type === 'select'
              ? f.options.split(',')
              : ['true', 'false']"
            :value="val"
          >
            {{ f.type === "boolean" ? tr(val) : val }}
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
          >{{ tr("Linked records")
          }}<input
            type="search"
            v-model="q"
            :placeholder="
              tr(k === 'contact' ? 'Search companies' : 'Find a related record')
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
            {{ x.body.name }} <small>{{ tr(x.kind) }}</small>
          </button>
          <p v-if="!candidates.length">{{ tr("No matches") }}</p>
        </div>
        <div class="row" v-for="(v, id) in b.links" :key="id">
          <span class="grow truncate">{{ get(id)?.body.name }}</span><template
            v-if="k === 'contact'"
            ><input
              :aria-label="tr('Relationship')"
              v-model="b.links[id]"
              style="width: 28%"
            /><label class="row"
              ><input type="radio" v-model="b.primary" :value="id" />{{
                tr("Primary")
              }}</label
            ></template
          ><button
            type="button"
            class="icon"
            :aria-label="tr('Unlink')"
            @click="unlink(id)"
          >
            <I name="X" />
          </button>
        </div>
      </div>
      <p class="full error" role="alert" v-if="ui.error">
        {{ message(ui.error) }}
      </p>
      <footer class="full">
        <button type="button" @click="panel('')">
          {{ tr("Cancel") }}</button><button
          class="primary"
          :disabled="!!ui.pending"
        >
          {{ r.id ? tr("Save changes") : tr("Create {kind}", { kind: tr(k) }) }}
        </button>
      </footer>
    </form></Dialog
  >
</template>
