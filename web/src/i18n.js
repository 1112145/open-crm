import { computed, ref, watch } from "vue";
import vi from "./locales/vi.json" with { type: "json" };

const catalogs = { en: {}, vi };
export const formats = ["en-US", "en-GB", "vi-VN", "de-DE", "fr-FR", "ja-JP"];
export const language = ref(
  localStorage.getItem("language") === "vi" ? "vi" : "en",
);
const savedFormat = localStorage.getItem("locale");
export const format = ref(formats.includes(savedFormat) ? savedFormat : "");
export const locale = computed(
  () => format.value || (language.value === "vi" ? "vi-VN" : "en-US"),
);

watch(language, (value) => {
  localStorage.setItem("language", value);
});
watch(format, (value) => {
  localStorage.setItem("locale", value);
});

// Only pass application copy to tr. Customer data belongs in placeholders.
export function tr(key, params) {
  const catalog = catalogs[language.value] ?? catalogs.en;
  const text = Object.hasOwn(catalog, key) ? catalog[key] : key;
  return params
    ? text.replace(/\{(\w+)\}/g, (token, name) =>
        Object.hasOwn(params, name) ? params[name] : token,
      )
    : text;
}

const defaults = {
  sales: "Sales pipeline",
  discovery: "Discovery",
  qualified: "Qualified",
  proposal: "Proposal sent",
  negotiation: "Negotiation",
  won: "Closed won",
  lost: "Closed lost",
};
export function isDefaultLabel(item) {
  return (
    !!item &&
    Object.hasOwn(defaults, item.id) &&
    defaults[item.id] === item.name
  );
}

export function pipelineLabel(item) {
  return isDefaultLabel(item) ? tr(item.name) : item?.name;
}

// A shared filter must also work when a teammate uses the other language.
export function filterLabels(key) {
  return Object.values(catalogs).map((catalog) =>
    Object.hasOwn(catalog, key) ? catalog[key] : key,
  );
}

// Some API messages include a property name or counts. Keep those values intact.
export function message(text) {
  if (!text) return "";
  const assigned = /^Assigned (\d+), skipped (\d+)\.$/.exec(text);
  if (assigned)
    return tr("Assigned {count}, skipped {skipped}.", {
      count: assigned[1],
      skipped: assigned[2],
    });
  for (const prefix of [
    "Enter a number for ",
    "Invalid option for ",
    "Required for this stage: ",
  ]) {
    if (text.startsWith(prefix))
      return tr(prefix + "{field}", { field: text.slice(prefix.length) });
  }
  return tr(text);
}

export function eventLabel(action) {
  const match =
    /^(Created|Updated|Archived|Restored) (company|contact|deal|task|activity)$/.exec(
      action,
    );
  return match ? tr(match[1] + " {kind}", { kind: tr(match[2]) }) : tr(action);
}
