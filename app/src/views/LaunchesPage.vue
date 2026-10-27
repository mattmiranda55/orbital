<template>
  <ion-page>
    <!-- the bell sits in both toolbars: iOS shows the condensed copy beside the large title, the main one once scrolled -->
    <ion-header :translucent="true">
      <ion-toolbar>
        <ion-title>Launches</ion-title>
        <ion-buttons slot="end" :collapse="true">
          <ion-button aria-label="Notification settings" :aria-pressed="String(pushEnabled)" @click="openNotifications">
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
            <ion-button aria-label="Notification settings" :aria-pressed="String(pushEnabled)" @click="openNotifications">
              <ion-icon slot="icon-only" :icon="pushEnabled ? notifications : notificationsOutline" />
            </ion-button>
          </ion-buttons>
        </ion-toolbar>
      </ion-header>

      <ion-segment v-model="view" class="view">
        <ion-segment-button value="upcoming"><ion-label>Upcoming</ion-label></ion-segment-button>
        <ion-segment-button value="history"><ion-label>History</ion-label></ion-segment-button>
      </ion-segment>

      <template v-if="view === 'upcoming'">
        <router-link v-if="next" class="clock-card" :to="`/launch/${next.id}`">
          <CountdownClock :net="next.net" />
          <h2>{{ next.name }}</h2>
          <p>{{ next.rocket }} from {{ next.pad.location }}</p>
          <div class="card-foot">
            <span class="status" :class="next.status.key">{{ next.status.name }}</span>
            <span>{{ netLabel(next.net, next.net_precision, userTz) }}</span>
          </div>
        </router-link>
        <div v-else-if="!launchesLoaded" class="clock-card" aria-busy="true" aria-label="Loading the next launch">
          <ion-skeleton-text animated class="sk-clock" />
          <ion-skeleton-text animated class="sk-title" />
          <ion-skeleton-text animated class="sk-line" />
        </div>
      </template>

      <div v-if="providers.length" class="chips" role="group" aria-label="Filter by provider">
        <ion-chip :aria-pressed="String(filter === 0)" @click="filter = 0">All</ion-chip>
        <ion-chip v-for="p in providers" :key="p.id" :aria-pressed="String(filter === p.id)" @click="filter = p.id">{{ p.name }}</ion-chip>
      </div>

      <template v-if="view === 'upcoming'">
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
        <SkeletonList v-if="!launchesLoaded" class="loading" />
        <p v-else-if="!groups.length" class="prose muted empty">No upcoming launches from this provider. Pick another one above.</p>
      </template>

      <template v-else>
        <ion-list v-if="past.length" class="inset past" lines="inset">
          <ion-item v-for="l in past" :key="l.id" :router-link="`/launch/${l.id}`" :detail="false">
            <ProviderMark slot="start" :abbrev="l.provider.abbrev" :logo="l.provider.logo" />
            <ion-label>
              <h3>{{ l.name }}</h3>
              <p>{{ l.rocket }}</p>
              <p>{{ l.pad.location }}</p>
            </ion-label>
            <div class="when" slot="end">
              <b>{{ shortDate(l.net) }}</b>
              <span class="status" :class="l.status.key">{{ l.status.abbrev }}</span>
            </div>
          </ion-item>
        </ion-list>
        <SkeletonList v-else-if="!historyLoaded" class="loading past" />
        <p v-else class="prose muted empty">No finished launches from this provider yet.</p>
      </template>
    </ion-content>

    <ion-modal :is-open="settingsOpen" @did-dismiss="settingsOpen = false">
      <NotificationSettings @close="settingsOpen = false" />
    </ion-modal>
  </ion-page>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { IonButton, IonButtons, IonChip, IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonModal, IonPage, IonSegment, IonSegmentButton, IonSkeletonText, IonTitle, IonToolbar, toastController } from '@ionic/vue';
import { notifications, notificationsOutline } from 'ionicons/icons';
import { enablePush, pushBlocker, pushEnabled, refreshPushState } from '@/composables/usePush';
import CountdownClock from '@/components/CountdownClock.vue';
import NotificationSettings from '@/components/NotificationSettings.vue';
import ProviderMark from '@/components/ProviderMark.vue';
import SkeletonList from '@/components/SkeletonList.vue';
import { history, historyLoaded, launches, launchesLoaded } from '@/data';
import { clockTime, dayGroup, netLabel, precisionLevel, userTz } from '@/utils/format';

const view = ref('upcoming');
const filter = ref(0);
const settingsOpen = ref(false);
// undefined until the API answers
const next = computed(() => launches.value.at(0));
const shown = computed(() => (view.value === 'upcoming' ? launches.value : history.value));
const providers = computed(() => [...new Map(shown.value.map((l) => [l.provider.id, l.provider])).values()]);

const dayOf = (net: string, precision: string) => (precisionLevel(precision) === 'month' ? 'Later' : dayGroup(net));

const groups = computed(() => {
  const rows = launches.value.slice(1).filter((l) => !filter.value || l.provider.id === filter.value);
  const days = [...new Set(rows.map((l) => dayOf(l.net, l.net_precision)))];
  return days.map((day) => ({ day, items: rows.filter((l) => dayOf(l.net, l.net_precision) === day) }));
});

const past = computed(() => history.value.filter((l) => !filter.value || l.provider.id === filter.value));

async function say(message: string) {
  const toast = await toastController.create({ message, duration: 3500, position: 'top' });
  await toast.present();
}

onMounted(refreshPushState);

// turning push on has to happen inside this tap for iOS to show the permission prompt; after that the bell opens the settings
async function openNotifications() {
  const blocker = pushBlocker();
  if (blocker) return say(blocker);

  if (pushEnabled.value) {
    settingsOpen.value = true;
    return;
  }

  try {
    if (await enablePush()) settingsOpen.value = true;
    else say('Notifications are blocked for Orbital. Allow them in Settings, then tap the bell again.');
  } catch (e) {
    say("Couldn't turn on notifications. Try again in a moment.");
    throw e;
  }
}

function listTime(net: string, precision: string) {
  const level = precisionLevel(precision);
  if (level === 'time') return clockTime(net);
  if (level === 'month') return new Date(net).toLocaleDateString('en-US', { month: 'short' });
  return 'Time TBD';
}

const shortDate = (net: string) => new Date(net).toLocaleDateString('en-US', { month: 'short', day: 'numeric' });
</script>

<style scoped>
.view { margin: 4px 16px 8px; width: auto; }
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
.loading { margin-top: 22px; }
.past { margin-top: 16px; margin-bottom: 24px; }
.sk-clock { width: 72%; height: 44px; }
.sk-title { width: 55%; height: 20px; margin-top: 18px; }
.sk-line { width: 40%; height: 14px; margin-top: 8px; }
</style>
