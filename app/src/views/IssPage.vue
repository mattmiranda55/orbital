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
        <div><dt>Altitude</dt><dd>{{ iss.orbit.altitude_km }} km</dd></div>
        <div><dt>Speed</dt><dd>{{ thousands(iss.orbit.speed_kmh) }} km/h</dd></div>
        <div><dt>One orbit</dt><dd>{{ Math.round(iss.orbit.period_min) }} min</dd></div>
        <div><dt>Crew</dt><dd>{{ iss.onboard_crew }}</dd></div>
      </dl>

      <ion-list class="inset station-link">
        <ion-item router-link="/station" :detail="true">
          <ion-icon slot="start" :icon="cubeOutline" color="primary" />
          <ion-label>
            <h3>Station in 3D</h3>
            <p>{{ iss.docked.length }} vehicles docked. Tap modules to learn what they do.</p>
          </ion-label>
        </ion-item>
      </ion-list>

      <h2 class="section-title">On board, {{ iss.expedition.name }}</h2>
      <template v-for="d in crewed" :key="d.flight">
        <p class="crew-group">Arrived on <b>{{ d.vehicle }}</b><template v-if="d.flight !== d.vehicle"> ({{ d.flight }})</template></p>
        <ion-list class="inset">
          <ion-item v-for="c in d.crew" :key="c.name" button :detail="false">
            <div class="avatar" slot="start" :style="{ '--tone': c.tone }" aria-hidden="true">{{ initials(c.name) }}</div>
            <ion-label>
              <h3>{{ c.name }}</h3>
              <p>{{ c.role }}, {{ c.agency }}</p>
            </ion-label>
          </ion-item>
        </ion-list>
      </template>
    </ion-content>
  </ion-page>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonPage, IonTitle, IonToolbar } from '@ionic/vue';
import { cubeOutline } from 'ionicons/icons';
import IssGlobe from '@/components/IssGlobe.vue';
import { iss } from '@/data';
import { initials, thousands } from '@/utils/format';

// crew grouped by the vehicle they arrived on
const crewed = computed(() => iss.value.docked.filter((d) => d.crew.length));
</script>

<style scoped>
.spaced { margin-top: 12px; }
.station-link { margin-top: 20px; }
.crew-group { margin: 14px 20px 6px; font-size: 14px; color: var(--muted); }
.crew-group b { color: var(--ion-text-color); font-weight: 600; }
ion-list.inset:last-child { margin-bottom: 24px; }
</style>
