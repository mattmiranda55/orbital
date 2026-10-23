<template>
  <ion-page>
    <ion-header :translucent="true">
      <ion-toolbar>
        <ion-title>ISS</ion-title>
      </ion-toolbar>
    </ion-header>
    <ion-content :fullscreen="true">
      <ion-header collapse="condense">
        <ion-toolbar>
          <ion-title size="large">ISS</ion-title>
        </ion-toolbar>
      </ion-header>

      <IssGlobe />
      <dl class="facts spaced">
        <template v-if="tleLoaded">
          <div><dt>Altitude</dt><dd>{{ Math.round(position.altitudeKm) }} km</dd></div>
          <div><dt>Speed</dt><dd>{{ thousands(Math.round(position.speedKmh)) }} km/h</dd></div>
          <div><dt>One orbit</dt><dd>{{ Math.round(periodMin) }} min</dd></div>
        </template>
        <div v-if="stationLoaded"><dt>Crew</dt><dd>{{ station.onboard_crew }}</dd></div>
      </dl>

      <ion-list class="inset station-link">
        <ion-item router-link="/station" :detail="true">
          <ion-icon slot="start" :icon="cubeOutline" color="primary" />
          <ion-label>
            <h3>Station in 3D</h3>
            <p v-if="stationLoaded">{{ station.docked.length }} vehicles docked. Tap modules to learn what they do.</p>
            <p v-else>Tap modules to learn what they do.</p>
          </ion-label>
        </ion-item>
      </ion-list>

      <template v-if="stationLoaded">
        <h2 class="section-title">On board, {{ station.expedition.name }}</h2>
        <template v-for="g in groups" :key="g.title">
          <p class="crew-group">
            <template v-if="g.vehicle">Arrived on <b>{{ g.vehicle }}</b><template v-if="g.flight !== g.vehicle"> ({{ g.flight }})</template></template>
            <template v-else>{{ g.title }}</template>
          </p>
          <ion-list class="inset">
            <ion-item v-for="c in g.crew" :key="c.id" button :detail="false">
              <div class="avatar" slot="start" :style="{ '--tone': toneFor(c.id) }" aria-hidden="true">{{ initials(c.name) }}</div>
              <ion-label>
                <h3>{{ c.name }}</h3>
                <p>{{ c.role }}, {{ c.agency }}</p>
              </ion-label>
            </ion-item>
          </ion-list>
        </template>
      </template>
    </ion-content>
  </ion-page>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonPage, IonTitle, IonToolbar } from '@ionic/vue';
import { cubeOutline } from 'ionicons/icons';
import IssGlobe from '@/components/IssGlobe.vue';
import { useIss } from '@/composables/useIss';
import { station, stationLoaded, tleLoaded } from '@/data';
import { initials, thousands, toneFor } from '@/utils/format';

const { position, periodMin } = useIss();

// crew grouped by the vehicle they arrived on, then anyone whose vehicle LL2 doesn't link
const groups = computed(() => [
  ...station.value.docked
    .filter((d) => d.crew.length)
    .map((d) => ({ title: d.port, vehicle: d.vehicle, flight: d.flight, crew: d.crew })),
  ...(station.value.other_crew.length ? [{ title: 'Also on board', vehicle: '', flight: '', crew: station.value.other_crew }] : []),
]);
</script>

<style scoped>
.spaced { margin-top: 12px; }
.station-link { margin-top: 20px; }
.crew-group { margin: 14px 20px 6px; font-size: 14px; color: var(--muted); }
.crew-group b { color: var(--ion-text-color); font-weight: 600; }
ion-list.inset:last-child { margin-bottom: 24px; }
</style>
