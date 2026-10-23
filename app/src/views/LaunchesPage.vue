<template>
  <ion-page>
    <!-- the bell sits in both toolbars: iOS shows the condensed copy beside the large title, the main one once scrolled -->
    <ion-header :translucent="true">
      <ion-toolbar>
        <ion-title>Launches</ion-title>
        <ion-buttons slot="end" :collapse="true">
          <ion-button aria-label="Notifications for all launches" :aria-pressed="String(pushEnabled)" @click="toggleNotifications">
            <ion-icon slot="icon-only" :icon="pushEnabled ? notifications : notificationsOutline" />
          </ion-button>
        </ion-buttons>
      </ion-toolbar>
    </ion-header>
    <ion-content :fullscreen="true">
      <ion-header collapse="condense">
        <ion-toolbar>
          <ion-title size="large">Launches</ion-title>
          <ion-buttons slot="end">
            <ion-button aria-label="Notifications for all launches" :aria-pressed="String(pushEnabled)" @click="toggleNotifications">
              <ion-icon slot="icon-only" :icon="pushEnabled ? notifications : notificationsOutline" />
            </ion-button>
          </ion-buttons>
        </ion-toolbar>
      </ion-header>

      <router-link v-if="next" class="clock-card" :to="`/launch/${next.id}`">
        <CountdownClock :net="next.net" />
        <h2>{{ next.name }}</h2>
        <p>{{ next.rocket }} from {{ next.pad.location }}</p>
        <div class="card-foot">
          <span class="status" :class="next.status.key">{{ next.status.name }}</span>
          <span>{{ netLabel(next.net, next.net_precision, userTz) }}</span>
        </div>
      </router-link>

      <div class="chips" role="group" aria-label="Filter by provider">
        <ion-chip :aria-pressed="String(filter === 0)" @click="filter = 0">All</ion-chip>
        <ion-chip v-for="p in providers" :key="p.id" :aria-pressed="String(filter === p.id)" @click="filter = p.id">{{ p.name }}</ion-chip>
      </div>

      <template v-for="g in groups" :key="g.day">
        <h3 class="day-label">{{ g.day }}</h3>
        <ion-list class="inset" lines="inset">
          <ion-item v-for="l in g.items" :key="l.id" :router-link="`/launch/${l.id}`" :detail="false">
            <ProviderMark slot="start" :abbrev="l.provider.abbrev" :logo="l.provider.logo" />
            <ion-label>
              <h3>{{ l.name }}</h3>
              <p>{{ l.rocket }}</p>
              <p>{{ l.pad.location }}</p>
            </ion-label>
            <div class="when" slot="end">
              <b>{{ listTime(l.net, l.net_precision) }}</b>
              <span class="status" :class="l.status.key">{{ l.status.abbrev }}</span>
            </div>
          </ion-item>
        </ion-list>
      </template>
      <p v-if="launchesLoaded && !groups.length" class="prose muted empty">No upcoming launches from this provider. Pick another one above.</p>
    </ion-content>
  </ion-page>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { IonButton, IonButtons, IonChip, IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonPage, IonTitle, IonToolbar, toastController } from '@ionic/vue';
import { notifications, notificationsOutline } from 'ionicons/icons';
import { disablePush, enablePush, pushBlocker, pushEnabled, refreshPushState } from '@/composables/usePush';
import CountdownClock from '@/components/CountdownClock.vue';
import ProviderMark from '@/components/ProviderMark.vue';
import { launches, launchesLoaded } from '@/data';
import { clockTime, dayGroup, netLabel, precisionLevel, userTz } from '@/utils/format';

const filter = ref(0);
// undefined until the API answers
const next = computed(() => launches.value.at(0));
const providers = computed(() => [...new Map(launches.value.map((l) => [l.provider.id, l.provider])).values()]);

const dayOf = (net: string, precision: string) => (precisionLevel(precision) === 'month' ? 'Later' : dayGroup(net));

const groups = computed(() => {
  const rows = launches.value.slice(1).filter((l) => !filter.value || l.provider.id === filter.value);
  const days = [...new Set(rows.map((l) => dayOf(l.net, l.net_precision)))];
  return days.map((day) => ({ day, items: rows.filter((l) => dayOf(l.net, l.net_precision) === day) }));
});

async function say(message: string) {
  const toast = await toastController.create({ message, duration: 3500, position: 'top' });
  await toast.present();
}

onMounted(refreshPushState);

async function toggleNotifications() {
  const blocker = pushBlocker();
  if (blocker) return say(blocker);

  try {
    if (pushEnabled.value) {
      await disablePush();
      return say('Launch notifications are off.');
    }
    const granted = await enablePush();
    say(granted
      ? "You'll get a notification when any launch changes status or timing, or a vehicle docks."
      : 'Notifications are blocked for Orbital. Allow them in Settings, then tap the bell again.');
  } catch (e) {
    say("Couldn't change notifications. Try again in a moment.");
    throw e;
  }
}

function listTime(net: string, precision: string) {
  const level = precisionLevel(precision);
  if (level === 'time') return clockTime(net);
  if (level === 'month') return new Date(net).toLocaleDateString('en-US', { month: 'short' });
  return 'Time TBD';
}
</script>

<style scoped>
.chips { display: flex; gap: 6px; overflow-x: auto; padding: 4px 16px 0; scrollbar-width: none; }
.chips::-webkit-scrollbar { display: none; }
.chips ion-chip { flex: none; margin: 0; font-weight: 600; }
.chips ion-chip[aria-pressed="true"] { --background: var(--backdrop); --color: var(--backdrop-text); }
@media (prefers-color-scheme: dark) { .chips ion-chip[aria-pressed="true"] { --background: var(--accent); --color: var(--backdrop); } }
.when { text-align: right; flex: none; margin-left: 10px; }
.when b { display: block; font-size: 15px; font-variant-numeric: tabular-nums; }
.when .status { font-size: 12px; margin-top: 3px; }
ion-item .mark { margin-right: 12px; }
.empty { margin-top: 24px; }
</style>
