import { createApp } from "vue";
import "@fontsource-variable/inter/index.css";
import "./style.css";
import App from "./App.vue";
import Icon from "./Icon.vue";
import Avatar from "./Avatar.vue";
import Dialog from "./Dialog.vue";
createApp(App)
  .component("I", Icon)
  .component("Avatar", Avatar)
  .component("Dialog", Dialog)
  .mount("#app");
