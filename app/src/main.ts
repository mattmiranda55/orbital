import { createApp } from 'vue'
import App from './App.vue'
import router from './router';
import { loadAll } from './data';

import { IonicVue } from '@ionic/vue';

/* Core CSS required for Ionic components to work properly */
import '@ionic/vue/css/core.css';

/* Basic CSS for apps built with Ionic */
import '@ionic/vue/css/normalize.css';
import '@ionic/vue/css/structure.css';
import '@ionic/vue/css/typography.css';

/* Optional CSS utils that can be commented out */
import '@ionic/vue/css/padding.css';
import '@ionic/vue/css/float-elements.css';
import '@ionic/vue/css/text-alignment.css';
import '@ionic/vue/css/text-transformation.css';
import '@ionic/vue/css/flex-utils.css';
import '@ionic/vue/css/display.css';

/**
 * Ionic Dark Mode
 * -----------------------------------------------------
 * For more info, please see:
 * https://ionicframework.com/docs/theming/dark-mode
 */

/* @import '@ionic/vue/css/palettes/dark.always.css'; */
/* @import '@ionic/vue/css/palettes/dark.class.css'; */
import '@ionic/vue/css/palettes/dark.system.css';

/* Theme variables */
import './theme/variables.css';

const app = createApp(App)
  .use(IonicVue, { mode: 'ios' })
  .use(router);

router.isReady().then(() => {
  app.mount('#app');
});

// iOS PWAs get no background refresh, so refresh on open, whenever the app comes back to the foreground, and every few minutes while it's open
loadAll();
document.addEventListener('visibilitychange', () => {
  if (document.visibilityState === 'visible') loadAll();
});
setInterval(() => {
  if (document.visibilityState === 'visible') loadAll();
}, 5 * 60e3);

// a deploy's new service worker deletes the old build's chunks, so a page still running the old build would load a blank route; reload into the new build
if (navigator.serviceWorker.controller) {
  navigator.serviceWorker.addEventListener('controllerchange', () => window.location.reload());
}
