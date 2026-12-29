<script setup>
import {
  tr,
  message,
  format,
  formats,
  eventLabel,
  pipelineLabel,
} from "./i18n";
import { computed, ref, watch } from "vue";
import {
  ui,
  api,
  me,
  members,
  member,
  config,
  panel,
  save,
  clone,
  list,
  perform,
  date,
  rows,
} from "./store";
import LanguagePicker from "./LanguagePicker.vue";
const zones = ["UTC", ...Intl.supportedValuesOf("timeZone")];
const tabs = ["Account", "Team", "Pipelines", "Properties", "Workspace"];
const tab = ref("Account"),
  cfg = ref(clone(config.value)),
  revision = ref(me.value.revision),
  move = ref({}),
  target = ref({}),
  invite = ref(""),
  pwd = ref({}),
  audit = ref([]),
  filters = ref({ actor: "", id: "", from: "", until: "", offset: 0 });
const id = () => "f" + crypto.randomUUID().slice(0, 10);
async function apply() {
  for (const f of cfg.value.fields)
    if (f.options)
      f.options = f.options
        .split(",")
        .map((x) => x.trim())
        .join(",");
  if (
    await save("config", {
      config: cfg.value,
      revision: revision.value,
      move: move.value,
    })
  ) {
    revision.value = me.value.revision;
    cfg.value = clone(config.value);
    move.value = {};
  }
}
function shift(arr, i, n) {
  if (i + n < 0 || i + n >= arr.length) return;
  arr.splice(i + n, 0, arr.splice(i, 1)[0]);
}
function remove(p, s, i) {
  let count = affected(p, s);
  if (count && !move.value[p.id + ":" + s.id]) {
    ui.error = "Choose a destination for the affected deals.";
    return;
  }
  if (
    confirm(
      tr("Remove {stage} and move {count} deals when you save?", {
        stage: pipelineLabel(s),
        count,
      }),
    )
  )
    p.stages.splice(i, 1);
}
function affected(p, s) {
  return rows.value.filter(
    (r) =>
      r.kind === "deal" && r.body.pipeline === p.id && r.body.stage === s.id,
  ).length;
}
function addPipe() {
  cfg.value.pipelines.push({
    id: id(),
    name: "New pipeline",
    stages: ["open", "won", "lost"].map((status, i) => ({
      id: id(),
      status,
      name: ["New", "Won", "Lost"][i],
      probability: [10, 100, 0][i],
      required: [],
    })),
  });
}
function dialog(m) {
  target.value = m
    ? clone(m)
    : { role: "rep", team: me.value.team, active: true };
  panel("member");
}
async function updateMember(action, m) {
  const result = await save(
    action,
    m,
    action === "invite" ? "Invitation created" : "Access updated",
  );
  if (result?.link) {
    invite.value = result.link;
    panel("link");
  }
}
async function changePass() {
  await perform(async () => {
    await api("changePassword", pwd.value);
    location.replace("/");
  });
}
function auditDetail(detail) {
  return Object.entries(detail)
    .map(([key, value]) => {
      if (["lifecycle", "status", "role", "active", "outcome"].includes(key))
        value = tr(String(value));
      if (key === "stageName")
        value = pipelineLabel({ id: detail.stage, name: value });
      return tr(key) + " · " + value;
    })
    .join(", ");
}
async function load() {
  await perform(async () => {
    audit.value = await api("audit", filters.value);
  });
}
if (ui.page === "audit") load();
</script>
<template>
  <div v-if="ui.page === 'audit'" class="stack">
    <h1>{{ tr("Audit log") }}</h1>
    <form
      class="row wrap"
      @submit.prevent="
        filters.offset = 0;
        load();
      "
    >
      <label
        >{{ tr("Actor")
        }}<select v-model="filters.actor">
          <option value="">{{ tr("All members") }}</option>
          <option v-for="m in members" :value="m.id">{{ m.name }}</option>
        </select></label
      ><label>{{ tr("Record ID") }}<input v-model="filters.id" /></label
      ><label
        >{{ tr("From (UTC)")
        }}<input type="date" v-model="filters.from" /></label
      ><label
        >{{ tr("Before (UTC)")
        }}<input type="date" v-model="filters.until" /></label
      ><button class="primary">{{ tr("Filter") }}</button>
    </form>
    <div class="tablewrap">
      <table>
        <thead>
          <tr>
            <th>{{ tr("When") }}</th>
            <th>{{ tr("Action") }}</th>
            <th>{{ tr("Actor") }}</th>
            <th>{{ tr("Target") }}</th>
            <th>{{ tr("Change") }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="e in audit">
            <td>{{ date(e.at, true) }}</td>
            <td>{{ eventLabel(e.action) }}</td>
            <td>{{ member(e.actor).name }}</td>
            <td>{{ e.subject }}</td>
            <td>
              {{ auditDetail(e.detail) }}
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    <div class="row">
      <button
        :disabled="!filters.offset"
        @click="
          filters.offset -= 200;
          load();
        "
      >
        {{ tr("Previous") }}</button><button
        :disabled="audit.length < 200"
        @click="
          filters.offset += 200;
          load();
        "
      >
        {{ tr("Next") }}
      </button>
    </div>
  </div>
  <div v-else class="stack settings">
    <h1>{{ tr("Settings") }}</h1>
    <div class="tabs">
      <button
        v-for="t in me.role === 'admin' ? tabs : ['Account']"
        :class="{ selected: tab === t }"
        @click="
          tab = t;
          ui.error = '';
        "
      >
        {{ tr(t) }}
      </button>
    </div>
    <template v-if="tab === 'Account'">
      <div class="sheet stack">
        <h2>{{ me.name }}</h2>
        <p>{{ me.email }} · {{ tr(me.role) }} · {{ me.team }}</p>
        <LanguagePicker /><label
          >{{ tr("Display format")
          }}<select v-model="format">
            <option value="">{{ tr("Match language") }}</option>
            <option v-for="l in formats" :value="l">
              {{ l }}
            </option>
          </select></label
        ><small>{{ tr("Workspace time zone") }} · {{ config.zone }}</small>
      </div>
      <form class="sheet stack" @submit.prevent="changePass">
        <h2>{{ tr("Change password") }}</h2>
        <label
          >{{ tr("Current password")
          }}<input
            required
            type="password"
            autocomplete="current-password"
            v-model="pwd.current" /></label
        ><label
          >{{ tr("New password")
          }}<input
            required
            minlength="12"
            type="password"
            autocomplete="new-password"
            v-model="pwd.password"
        /></label>
        <div>
          <button>{{ tr("Save and sign out") }}</button>
        </div>
      </form>
    </template>
    <template v-else-if="tab === 'Team'">
      <div class="row">
        <h2 class="grow">{{ tr("Members") }}</h2>
        <button class="primary" @click="dialog()">
          <I name="UserPlus" />{{ tr("Invite member") }}
        </button>
      </div>
      <div class="tablewrap">
        <table>
          <thead>
            <tr>
              <th>{{ tr("Name") }}</th>
              <th>{{ tr("Team") }}</th>
              <th>{{ tr("Role") }}</th>
              <th>{{ tr("Access") }}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="m in members">
              <td>
                {{ m.name }}<small>{{ m.email }}</small>
              </td>
              <td>{{ m.team }}</td>
              <td>{{ tr(m.role) }}</td>
              <td>
                {{
                  tr(!m.active ? "Disabled" : m.pending ? "Pending" : "Active")
                }}
              </td>
              <td>
                <div class="row">
                  <button
                    v-if="m.pending && m.active"
                    @click="updateMember('invite', m)"
                  >
                    {{ tr("New link") }}</button><button @click="dialog(m)">
                    {{ tr("Edit") }}</button
                  ><button
                    v-if="m.id !== me.id"
                    @click="updateMember('revoke', m)"
                  >
                    {{ tr("Revoke links & sessions") }}
                  </button>
                </div>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
    <form class="stack" v-else @submit.prevent="apply">
      <div v-if="tab === 'Workspace'" class="sheet stack">
        <label
          >{{ tr("Currency")
          }}<select v-model="cfg.currency">
            <option
              v-for="c in [
                'USD',
                'EUR',
                'GBP',
                'VND',
                'JPY',
                'AUD',
                'CAD',
                'SGD',
                'INR',
              ]"
            >
              {{ c }}
            </option>
          </select></label
        >
        <small>{{ tr("Currency locks after the first deal.") }}</small><label
          >{{ tr("Workspace time zone")
          }}<input v-model="cfg.zone" list="zones" /></label
        ><datalist id="zones">
          <option v-for="z in zones">{{ z }}</option>
        </datalist>
      </div>
      <template v-if="tab === 'Pipelines'">
        <div v-for="p in cfg.pipelines" class="sheet stack">
          <label
            >{{ tr("Pipeline name") }}<input required v-model="p.name"
          /></label>
          <div v-for="(s, i) in p.stages" :key="s.id" class="box stack">
            <div class="row wrap">
              <label class="grow"
                >{{ tr("Stage") }}<input required v-model="s.name" /></label
              ><label
                >{{ tr("Outcome")
                }}<select
                  v-model="s.status"
                  :disabled="
                    config.pipelines.some((x) =>
                      x.stages.some((y) => y.id === s.id),
                    )
                  "
                >
                  <option value="open">{{ tr("open") }}</option>
                  <option value="won">{{ tr("won") }}</option>
                  <option value="lost">{{ tr("lost") }}</option>
                </select></label
              ><label
                >{{ tr("Probability (%)")
                }}<input
                  type="number"
                  min="0"
                  max="100"
                  v-model.number="s.probability"
                  required
              /></label>
              <button
                type="button"
                class="icon"
                :aria-label="tr('Move up')"
                @click="shift(p.stages, i, -1)"
              >
                <I name="ArrowUp" /></button
              ><button
                type="button"
                class="icon"
                :aria-label="tr('Move down')"
                @click="shift(p.stages, i, 1)"
              >
                <I name="ArrowDown" />
              </button>
            </div>
            <div class="row wrap">
              <small>{{ tr("Required") }}</small><label
                v-for="f in [
                  { name: tr('Close date'), id: 'close' },
                  { name: tr('Next step'), id: 'next' },
                  ...cfg.fields.filter((x) => x.kind === 'deal' && !x.archived),
                ]"
                class="row"
                ><input type="checkbox" v-model="s.required" :value="f.id" />{{
                  f.name
                }}</label
              >
            </div>
            <div class="row wrap">
              <small>{{
                tr("{count} deals", { count: affected(p, s) })
              }}</small><select
                v-if="affected(p, s)"
                v-model="move[p.id + ':' + s.id]"
                :aria-label="tr('Destination')"
              >
                <option :value="undefined">
                  {{ tr("Move deals on removal…") }}
                </option>
                <option
                  v-for="d in p.stages.filter(
                    (x) => x.id !== s.id && x.status === s.status,
                  )"
                  :value="d.id"
                >
                  {{ pipelineLabel(d) }}
                </option></select
              ><button type="button" @click="remove(p, s, i)">
                {{ tr("Remove stage") }}
              </button>
            </div>
          </div>
          <button
            type="button"
            @click="
              p.stages.push({
                id: id(),
                name: 'New stage',
                status: 'open',
                probability: 10,
                required: [],
              })
            "
          >
            {{ tr("Add stage") }}
          </button>
        </div>
        <button type="button" @click="addPipe">{{ tr("Add pipeline") }}</button>
      </template>
      <template v-if="tab === 'Properties'">
        <div class="sheet stack" v-for="(f, i) in cfg.fields" :key="f.id">
          <div class="row wrap">
            <label
              >{{ tr("Object")
              }}<select
                v-model="f.kind"
                :disabled="config.fields.some((x) => x.id === f.id)"
              >
                <option value="contact">{{ tr("contact") }}</option>
                <option value="company">{{ tr("company") }}</option>
                <option value="deal">{{ tr("deal") }}</option>
              </select></label
            >
            <label>{{ tr("Name") }}<input required v-model="f.name" /></label
            ><label>{{ tr("Group") }}<input v-model="f.group" /></label
            ><label
              >{{ tr("Type")
              }}<select
                v-model="f.type"
                :disabled="config.fields.some((x) => x.id === f.id)"
              >
                <option
                  v-for="t in ['text', 'date', 'select', 'boolean', 'number']"
                  :value="t"
                >
                  {{ tr(t) }}
                </option>
              </select></label
            >
            <button
              type="button"
              :aria-label="tr('Move up')"
              @click="shift(cfg.fields, i, -1)"
            >
              <I name="ArrowUp" />
            </button>
          </div>
          <label v-if="f.type === 'select'"
            >{{ tr("Options (comma separated)")
            }}<input v-model="f.options" required
          /></label>
          <label class="row"
            ><input type="checkbox" v-model="f.archived" />{{
              tr("Archived")
            }}
            · {{ f.id }}</label
          >
        </div>
        <button
          type="button"
          @click="
            cfg.fields.push({
              id: id(),
              name: '',
              kind: 'contact',
              type: 'text',
            })
          "
        >
          <I name="Plus" />{{ tr("Add property") }}
        </button>
      </template>
      <button class="primary">{{ tr("Save settings") }}</button>
    </form>
  </div>
  <Dialog
    v-if="ui.panel === 'member'"
    :title="tr(target.id ? 'Edit member' : 'Invite member')"
    @close="panel('')"
  >
    <form
      class="stack"
      @submit.prevent="updateMember(target.id ? 'member' : 'invite', target)"
    >
      <label>{{ tr("Name") }}<input required v-model="target.name" /></label
      ><label
        >{{ tr("Email")
        }}<input
          type="email"
          required
          v-model="target.email"
          :disabled="!!target.id" /></label
      ><label>{{ tr("Team") }}<input required v-model="target.team" /></label
      ><label
        >{{ tr("Role")
        }}<select v-model="target.role">
          <option value="admin">{{ tr("admin") }}</option>
          <option value="manager">{{ tr("manager") }}</option>
          <option value="rep">{{ tr("rep") }}</option>
        </select></label
      ><label class="row" v-if="target.id"
        ><input type="checkbox" v-model="target.active" />{{
          tr("Enabled")
        }}</label
      >
      <p v-if="ui.error" class="error">{{ message(ui.error) }}</p>
      <button class="primary">
        {{ tr(target.id ? "Save member" : "Create invitation") }}
      </button>
    </form>
  </Dialog>
  <Dialog
    v-if="ui.panel === 'link'"
    :title="tr('One-time invitation')"
    @close="panel('')"
    ><div class="stack">
      <p>
        {{
          tr(
            "Share this link privately. It expires in one hour. The workspace ID is",
          )
        }}
        <strong>{{ me.w }}</strong>.
      </p>
      <input readonly :value="invite" @focus="$event.target.select()" /></div
  ></Dialog>
</template>
