<script setup>
import { tr, message, language } from "./i18n";
import LanguagePicker from "./LanguagePicker.vue";
import { watchEffect, ref, computed, onMounted, onUnmounted } from "vue";
import {
  db,
  ui,
  api,
  refresh,
  perform,
  me,
  labels,
  active,
  member,
  rankedSearch,
  route,
  panel,
  go,
  open,
  get,
  duplicates,
  toast,
  save,
  list,
  overdue,
} from "./store";
import Records from "./Records.vue";
import Editor from "./Editor.vue";
import Details from "./Details.vue";
import Insights from "./Insights.vue";
import Settings from "./Settings.vue";
import DataTools from "./DataTools.vue";
watchEffect(() => {
  document.documentElement.lang = language.value;
  document.title = db.value ? tr(labels[ui.page]) + " · Open CRM" : "Open CRM";
});
const loading = ref(true),
  mode = ref("login"),
  notice = ref(""),
  sso = ref(""),
  access = location.hash.startsWith("#access=") ? location.hash.slice(8) : "",
  denied = location.hash.startsWith("#signin=") ? location.hash.slice(8) : "";
const reasons = {
  account:
    "You are not an active member of this workspace. Ask an administrator for access.",
  email: "Your identity provider has not verified your email address.",
  failed: "The identity provider could not sign you in. Try again.",
};
const creds = ref({
  workspace: localStorage.getItem("workspace") || "main",
  token: access,
  demo: true,
});
const nav = computed(() => [
  [
    "Workspace",
    [
      ["dashboard", "LayoutDashboard"],
      ["deal", "Columns3"],
      ["contact", "UsersRound"],
      ["company", "Building2"],
      ["task", "SquareCheckBig"],
    ],
  ],
  [
    "Manage",
    [
      ["duplicates", "Copy"],
      ...(me.value.role !== "rep" ? [["imports", "Upload"]] : []),
      ...(me.value.role === "admin" ? [["audit", "History"]] : []),
      ["settings", "Settings"],
    ],
  ],
]);
const results = computed(() => rankedSearch(active.value, ui.search));
const count = (k) =>
  k === "task"
    ? list(k).filter(overdue).length
    : k === "duplicates"
      ? duplicates.value.length
      : 0;
async function signout() {
  await api("logout");
  db.value = null;
  location.replace("/");
}
async function status() {
  await perform(async () => {
    const server = await api("status");
    if (server.setup) mode.value = "setup";
    sso.value = server.sso;
  });
}
function provider(other) {
  const workspace = creds.value.workspace || "main";
  localStorage.setItem("workspace", workspace);
  location.assign(
    "/auth/start?workspace=" +
      encodeURIComponent(workspace) +
      (other ? "&prompt=login" : ""),
  );
}
async function enter() {
  await perform(async () => {
    let c = creds.value;
    await api(mode.value, c);
    localStorage.setItem("workspace", c.workspace);
    c.password = "";
    c.key = "";
    if (["reset", "redeem"].includes(mode.value)) {
      notice.value =
        mode.value === "reset"
          ? "If this account is eligible, check your inbox."
          : "Password saved. Sign in to your workspace.";
      mode.value = "login";
      return;
    }
    await refresh();
    go("deal");
  });
}
function hotkey(e) {
  if ((e.metaKey || e.ctrlKey) && e.key === "k" && db.value && !ui.panel) {
    e.preventDefault();
    ui.search = "";
    panel("search");
  }
}
let polling;
onMounted(async () => {
  addEventListener("hashchange", route);
  addEventListener("keydown", hotkey);
  if (access) {
    history.replaceState(null, "", "/");
    mode.value = "redeem";
    await status();
  } else {
    if (denied) history.replaceState(null, "", "/");
    route();
    try {
      await refresh();
    } catch {
      await status();
      if (denied) ui.error = reasons[denied] || reasons.failed;
    }
  }
  loading.value = false;
  polling = setInterval(async () => {
    if (db.value && !document.hidden && !ui.pending && !ui.panel) {
      try {
        await refresh();
      } catch (e) {
        ui.error = e.message;
      }
    }
  }, 30000);
});
onUnmounted(() => {
  clearInterval(polling);
  removeEventListener("hashchange", route);
  removeEventListener("keydown", hotkey);
});
</script>
<template>
  <div v-if="loading" class="center">{{ tr("Opening your workspace…") }}</div>
  <main v-else-if="!db" class="auth center">
    <form class="login stack" @submit.prevent="enter">
      <div class="logo">
        <img src="/assets/mark.svg" alt="" />Open CRM<LanguagePicker compact />
      </div>
      <h1>
        {{
          tr(
            {
              login: "Welcome back",
              setup: "Create your workspace",
              reset: "Reset your password",
              redeem: "Choose a password",
            }[mode],
          )
        }}
      </h1>
      <p class="sub">
        {{
          tr(
            notice ||
              {
                login: "Sign in to manage your sales pipeline.",
                setup: "Use the setup key from your server.",
                reset: "We’ll send a link to your account email.",
                redeem: "Access links are valid for one hour.",
              }[mode],
          )
        }}
      </p>
      <template v-if="mode === 'setup'"
        ><label
          >{{ tr("Setup key")
          }}<input required type="password" v-model="creds.key" /></label
        ><label
          >{{ tr("Workspace name")
          }}<input required v-model="creds.company" placeholder="Acme" /></label
        ><label
          >{{ tr("Your name") }}<input required v-model="creds.name" /></label
      ></template>
      <template v-if="mode !== 'redeem'"
        ><label
          >{{ tr("Workspace ID")
          }}<input required v-model.trim="creds.workspace" /></label
        ><label
          >{{ tr("Email")
          }}<input
            type="email"
            autocomplete="username"
            required
            v-model="creds.email" /></label
      ></template>
      <label v-if="mode !== 'reset'"
        >{{ tr("Password")
        }}<input
          type="password"
          required
          minlength="12"
          :autocomplete="mode === 'login' ? 'current-password' : 'new-password'"
          v-model="creds.password"
          :placeholder="tr('At least 12 characters')"
      /></label>
      <label v-if="mode === 'setup'" class="row"
        ><input type="checkbox" v-model="creds.demo" />
        {{ tr("Include sample customer data") }}</label
      >
      <p class="error" v-if="ui.error">{{ message(ui.error) }}</p>
      <button class="primary" :disabled="!!ui.pending">
        {{
          tr(
            {
              login: "Sign in",
              setup: "Create workspace",
              reset: "Send reset link",
              redeem: "Save password",
            }[mode],
          )
        }}<I name="ArrowRight" />
      </button>
      <template v-if="sso && mode === 'login'">
        <button type="button" @click="provider(false)">
          {{ tr("Continue with {name}", { name: sso }) }}
        </button>
        <button type="button" @click="provider(true)">
          {{ tr("Use another {name} account", { name: sso }) }}
        </button>
      </template>
      <button
        type="button"
        v-if="mode !== 'setup'"
        class="quiet"
        @click="
          mode = mode === 'login' ? 'reset' : 'login';
          ui.error = notice = '';
        "
      >
        {{ tr(mode === "login" ? "Forgot password?" : "Back to sign in") }}
      </button>
    </form>
  </main>
  <div v-else class="shell">
    <div class="scrim" v-if="ui.side" @click="ui.side = false"></div>
    <aside :class="{ opened: ui.side }">
      <a class="logo" href="#deal"
        ><img src="/assets/mark.svg" alt="" />Open CRM</a
      >
      <button class="workspace" @click="panel('account')">
        <span class="initial">{{ me.workspace[0] }}</span><span
          class="grow truncate"
          >{{ me.workspace }}</span
        ><I name="ChevronsUpDown" :size="15" />
      </button>
      <nav v-for="[group, entries] in nav" :key="group">
        <small>{{ tr(group) }}</small>
        <a
          v-for="[key, icon] in entries"
          :key="key"
          :href="'#' + key"
          :class="{ active: ui.page === key }"
          @click="ui.side = false"
          ><I :name="icon" :size="18" />{{ tr(labels[key])
          }}<b v-if="count(key)">{{ count(key) }}</b></a
        >
      </nav>
      <button class="profile" @click="panel('account')">
        <Avatar :name="me.name" :size="34" /><span class="grow truncate"
          >{{ me.name
          }}<small>{{
            tr(
              me.role === "admin"
                ? "Administrator"
                : me.role === "manager"
                  ? "Manager"
                  : "Sales rep",
            )
          }}</small></span
        ><I name="MoreHorizontal" />
      </button>
    </aside>
    <main class="main">
      <div class="topbar">
        <button
          class="icon mobile"
          :aria-label="tr('Menu')"
          @click="ui.side = true"
        >
          <I name="Menu" />
        </button>
        <button
          class="global"
          @click="
            ui.search = '';
            panel('search');
          "
        >
          <I name="Search" /><span class="truncate">{{
            tr("Search records…")
          }}</span>
          <kbd>⌘ K</kbd>
        </button>
        <div class="grow"></div>
        <LanguagePicker compact />
        <button
          class="icon"
          :aria-label="tr('Refresh records')"
          :title="tr('Refresh records')"
          @click="perform(refresh)"
        >
          <I name="RefreshCw" />
        </button>
        <button
          class="icon notify"
          :aria-label="tr('Notifications')"
          @click="panel('inbox')"
        >
          <I name="Bell" :size="19" /><b v-if="db.notifications.length" />
        </button>
        <span class="divider"></span>
        <button
          class="icon"
          :aria-label="tr('Member account')"
          @click="panel('account')"
        >
          <Avatar :name="me.name" :size="32" />
        </button>
      </div>
      <div class="content">
        <div v-if="ui.error && !ui.panel" class="error row" role="alert">
          {{ message(ui.error)
          }}<button class="icon" @click="ui.error = ''"><I name="X" /></button>
        </div>
        <Records
          v-if="['deal', 'contact', 'company', 'task'].includes(ui.page)"
          :key="ui.page"
        />
        <Insights v-else-if="ui.page === 'dashboard'" />
        <DataTools
          v-else-if="['duplicates', 'imports'].includes(ui.page)"
          :key="ui.page"
        />
        <Settings v-else :key="ui.page" />
      </div>
    </main>
    <Details v-if="ui.id" :key="ui.id" />
    <Editor v-if="ui.panel === 'edit'" />
    <Dialog
      v-if="ui.panel === 'search'"
      :title="tr('Search records')"
      @close="panel('')"
    >
      <input
        type="search"
        autofocus
        :aria-label="tr('Search records')"
        :placeholder="tr('Name, company, email or phone')"
        v-model="ui.search"
        @keydown.enter="open(results[0])"
      />
      <p v-if="!results.length" class="empty">
        {{ tr("No matching records.") }}
      </p>
      <button class="result" v-for="r in results" :key="r.id" @click="open(r)">
        <Avatar :name="r.body.name" :company="r.kind === 'company'" /><span
          class="grow truncate"
          >{{ r.body.name }}</span
        ><small>{{ tr(r.kind) }}</small>
      </button>
    </Dialog>
    <Dialog
      v-if="ui.panel === 'inbox'"
      :title="tr('Notifications')"
      @close="panel('')"
    >
      <p class="empty" v-if="!db.notifications.length">
        {{ tr("You’re all caught up.") }}
      </p>
      <button
        class="result"
        v-for="n in db.notifications"
        :key="n.id"
        @click="open(get(n.task))"
      >
        <I name="Bell" />{{ get(n.task)?.body.name }}
      </button>
      <button
        v-if="db.notifications.length"
        @click="save('read', {}, 'Notifications cleared')"
      >
        {{ tr("Mark all read") }}
      </button></Dialog
    >
    <Dialog
      v-if="ui.panel === 'account'"
      :title="tr('Your account')"
      @close="panel('')"
      ><div class="stack">
        <strong>{{ me.name }}</strong>
        <p>{{ me.email }} · {{ me.workspace }} ({{ me.w }})</p>
        <button @click="go('settings')">
          <I name="Settings" />{{ tr("Account settings") }}
        </button>
        <button @click="signout">
          <I name="LogOut" />{{ tr("Sign out or switch workspace") }}
        </button>
      </div></Dialog
    >
    <div class="toast" role="status" v-if="ui.message">
      <I name="CircleCheck" />{{ message(ui.message) }}
    </div>
  </div>
</template>
