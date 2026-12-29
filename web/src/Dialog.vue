<script setup>
import { tr } from "./i18n";
import { ref, onMounted, onBeforeUnmount } from "vue";
const emit = defineEmits(["close"]);
defineProps({ title: String, wide: Boolean, drawer: Boolean });
const el = ref();
onMounted(() => el.value.showModal());
onBeforeUnmount(() => el.value.close());
</script>
<template>
  <dialog
    :aria-label="title"
    ref="el"
    :class="{ wide, drawer }"
    @cancel.prevent="emit('close')"
    @click.self="
      (e) => {
        if (
          e.target === el &&
          (e.clientX < el.getBoundingClientRect().left ||
            e.clientY < el.getBoundingClientRect().top ||
            e.clientX > el.getBoundingClientRect().right ||
            e.clientY > el.getBoundingClientRect().bottom)
        )
          emit('close');
      }
    "
  >
    <header>
      <h2>{{ title }}</h2>
      <button
        type="button"
        class="icon"
        :aria-label="tr('Close')"
        @click="emit('close')"
      >
        <I name="X" />
      </button>
    </header>
    <div class="dialog-body"><slot /></div>
  </dialog>
</template>
