<template>
  <ion-header>
    <ion-toolbar>
      <ion-title>Notifications</ion-title>
      <ion-buttons slot="end">
        <ion-button :strong="true" @click="emit('close')">Done</ion-button>
      </ion-buttons>
    </ion-toolbar>
  </ion-header>
  <ion-content>
    <template v-if="preferencesLoaded">
      <h2 class="section-title">Launches</h2>
      <ion-list class="inset">
        <ion-item>
          <ion-select label="Reminder" interface="action-sheet" :value="p.reminder" @ion-change="set('reminder', $event.detail.value)">
            <ion-select-option v-for="o in reminders" :key="o.value" :value="o.value">{{ o.label }}</ion-select-option>
          </ion-select>
        </ion-item>
        <ion-item>
          <ion-toggle :checked="p.liftoff" @ion-change="set('liftoff', $event.detail.checked)">Liftoff</ion-toggle>
        </ion-item>
        <ion-item>
          <ion-toggle :checked="p.result" @ion-change="set('result', $event.detail.checked)">Result</ion-toggle>
        </ion-item>
        <ion-item>
          <ion-toggle :checked="p.schedule" @ion-change="set('schedule', $event.detail.checked)">Schedule changes</ion-toggle>
        </ion-item>
      </ion-list>
      <p class="prose muted note">Reminders come before launches timed to the minute. Schedule changes cover status changes and new times for launches in the next two weeks.</p>

      <template v-if="providers.length">
        <h2 class="section-title">Providers</h2>
        <ion-list class="inset">
          <ion-item v-for="pr in providers" :key="pr.id">
            <ion-toggle :checked="wantsProvider(pr.id)" @ion-change="toggleProvider(pr.id, $event.detail.checked)">{{ pr.name }}</ion-toggle>
          </ion-item>
        </ion-list>
      </template>

      <h2 class="section-title">ISS</h2>
      <ion-list class="inset">
        <ion-item>
          <ion-toggle :checked="p.docking" @ion-change="set('docking', $event.detail.checked)">Dockings and undockings</ion-toggle>
        </ion-item>
      </ion-list>

      <h2 class="section-title">Quiet hours</h2>
      <ion-list class="inset">
        <ion-item>
          <ion-toggle :checked="p.quiet.enabled" @ion-change="setQuiet('enabled', $event.detail.checked)">Quiet hours</ion-toggle>
        </ion-item>
        <template v-if="p.quiet.enabled">
          <ion-item>
            <ion-input type="time" label="From" :value="p.quiet.start" @ion-change="setQuiet('start', String($event.detail.value))" />
          </ion-item>
          <ion-item>
            <ion-input type="time" label="Until" :value="p.quiet.end" @ion-change="setQuiet('end', String($event.detail.value))" />
          </ion-item>
        </template>
      </ion-list>
      <p class="prose muted note">Nothing is sent during quiet hours. A reminder still comes once they end if the launch hasn't happened yet.</p>
    </template>
    <SkeletonList v-else class="loading" :rows="4" :lead="false" />

    <ion-list class="inset off">
      <ion-item button :detail="false" @click="turnOff">
        <ion-label color="danger">Turn off notifications</ion-label>
      </ion-item>
    </ion-list>
  </ion-content>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { IonButton, IonButtons, IonContent, IonHeader, IonInput, IonItem, IonLabel, IonList, IonSelect, IonSelectOption, IonTitle, IonToggle, IonToolbar, toastController } from '@ionic/vue';
import SkeletonList from '@/components/SkeletonList.vue';
import { disablePush, preferences, preferencesLoaded, savePreferences } from '@/composables/usePush';
import { history, launches } from '@/data';

const emit = defineEmits(['close']);

const p = preferences;

const reminders = [
  { value: 0, label: 'Off' },
  { value: 10, label: '10 minutes before' },
  { value: 30, label: '30 minutes before' },
  { value: 60, label: '1 hour before' },
  { value: 1440, label: '1 day before' },
];

const providers = computed(() => [...new Map([...launches.value, ...history.value].map((l) => [l.provider.id, l.provider])).values()]);

async function save() {
  try {
    await savePreferences();
  } catch (e) {
    const toast = await toastController.create({ message: "Couldn't save that setting. Try again in a moment.", duration: 3500, position: 'top' });
    await toast.present();
    throw e;
  }
}

function set(key: 'reminder' | 'liftoff' | 'result' | 'schedule' | 'docking', value: number | boolean) {
  Object.assign(p.value, { [key]: value });
  return save();
}

function setQuiet(key: 'enabled' | 'start' | 'end', value: boolean | string) {
  Object.assign(p.value.quiet, { [key]: value });
  return save();
}

const wantsProvider = (id: number) => !p.value.muted_providers.includes(id);

function toggleProvider(id: number, on: boolean) {
  p.value.muted_providers = on ? p.value.muted_providers.filter((x) => x !== id) : [...p.value.muted_providers, id];
  return save();
}

async function turnOff() {
  await disablePush();
  emit('close');
}
</script>

<style scoped>
.section-title { font-size: 17px; margin-top: 24px; }
.note { margin-top: 8px; font-size: 13px; }
.loading { margin-top: 20px; }
.off { margin-top: 28px; margin-bottom: 32px; }
</style>
