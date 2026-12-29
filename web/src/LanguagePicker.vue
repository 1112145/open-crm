<script setup>
import { language, tr } from "./i18n";
import vi from "./locales/vi.json";
defineProps({ compact: Boolean });
</script>
<template>
  <label :class="{ 'language-picker row': compact }">
    <template v-if="compact">
      <I name="Globe2" :size="16" />
      <span aria-hidden="true">{{ language.toUpperCase() }}</span>
      <I name="ChevronDown" :size="13" />
    </template>
    <template v-else>{{ tr("Language") }}</template>
    <select
      v-model="language"
      :aria-label="tr('Language')"
      :title="tr('Language')"
    >
      <option value="en" lang="en">English</option>
      <option value="vi" lang="vi">{{ vi.Vietnamese }}</option>
    </select>
  </label>
</template>
