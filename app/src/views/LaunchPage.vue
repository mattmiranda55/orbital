<template>
  <ion-page>
    <ion-header :translucent="true">
      <ion-toolbar>
        <ion-buttons slot="start">
          <ion-back-button default-href="/tabs/launches" text="Launches" />
        </ion-buttons>
      </ion-toolbar>
    </ion-header>
    <ion-content :fullscreen="true">
      <p v-if="launchesLoaded && historyLoaded && !L" class="prose muted missing">This launch is no longer on the schedule.</p>
      <div v-else-if="!L" aria-busy="true" aria-label="Loading the launch">
        <div class="head">
          <ion-skeleton-text animated class="sk-mark" />
          <ion-skeleton-text animated class="sk-provider" />
        </div>
        <ion-skeleton-text animated class="sk-title" />
        <div class="clock-card">
          <ion-skeleton-text animated class="sk-clock" />
          <ion-skeleton-text animated class="sk-times" />
        </div>
        <SkeletonList :rows="3" :lead="false" />
      </div>
      <template v-else>
        <div class="head">
          <ProviderMark :abbrev="L.provider.abbrev" :logo="L.provider.logo" />
          <p>{{ L.provider.name }}<br>{{ L.rocket }}</p>
        </div>
        <h1 class="title">{{ L.name }}</h1>
        <p class="sub"><span class="status" :class="L.status.key">{{ L.status.name }}</span></p>

        <div class="clock-card">
          <p v-if="finished" class="result" :class="L.status.key">{{ L.status.name }}</p>
          <CountdownClock v-else class="clock-sm" :net="L.net" />
          <div class="times">
            <div>{{ finished ? 'Launched, your time' : 'Your time' }}<b>{{ netLabel(L.net, L.net_precision, userTz) }}</b></div>
            <div>At the pad<b>{{ netLabel(L.net, L.net_precision, L.pad.tz) }}</b></div>
          </div>
          <div v-if="!finished && L.window_start && L.window_end && L.window_start !== L.window_end" class="card-foot">
            <span>Window</span><span>{{ clockTime(L.window_start) }} to {{ clockTime(L.window_end) }}</span>
          </div>
        </div>

        <template v-if="L.timeline?.length">
          <h2 class="section-title">Timeline</h2>
          <LaunchTimeline :launch-id="L.id" />
        </template>

        <template v-if="L.vid_urls?.length">
          <h2 class="section-title">Watch</h2>
          <ion-list class="inset">
            <ion-item v-for="v in L.vid_urls" :key="v.url" :href="v.url" target="_blank" :detail="true">
              <ion-icon slot="start" :icon="playCircle" color="primary" />
              <ion-label>
                <h3>{{ v.title }}</h3>
                <p v-if="v.live"><span class="live-badge">Live now</span> on {{ v.source }}</p>
                <p v-else>{{ v.publisher }} on {{ v.source }}<template v-if="v.start_time">, starts {{ clockTime(v.start_time) }}</template></p>
              </ion-label>
            </ion-item>
          </ion-list>
        </template>

        <template v-if="L.mission">
          <h2 class="section-title">Mission</h2>
          <p v-if="L.mission.description" class="prose">{{ L.mission.description }}</p>
          <dl class="facts spaced">
            <div><dt>Type</dt><dd>{{ L.mission.type }}</dd></div>
            <div v-if="L.mission.orbit"><dt>Orbit</dt><dd>{{ L.mission.orbit.name }}</dd></div>
          </dl>
        </template>

        <template v-if="L.probability != null">
          <h2 class="section-title">Weather</h2>
          <div class="panel">
            <b>{{ L.probability }}% chance of acceptable weather</b>
            <div class="bar"><i :style="{ width: `${L.probability}%` }"></i></div>
            <p v-if="L.weather_concerns" class="muted">{{ L.weather_concerns }}</p>
          </div>
        </template>

        <template v-if="L.configuration">
          <h2 class="section-title">Rocket</h2>
          <p v-if="L.configuration.description" class="prose">{{ L.configuration.description }}</p>
          <dl class="facts spaced">
            <div v-if="L.configuration.length != null"><dt>Height</dt><dd>{{ L.configuration.length }} m</dd></div>
            <div v-if="L.configuration.diameter != null"><dt>Diameter</dt><dd>{{ L.configuration.diameter }} m</dd></div>
            <div v-if="L.configuration.leo_capacity != null"><dt>To low Earth orbit</dt><dd>{{ thousands(L.configuration.leo_capacity) }} kg</dd></div>
            <div v-if="L.configuration.gto_capacity != null"><dt>To GTO</dt><dd>{{ thousands(L.configuration.gto_capacity) }} kg</dd></div>
            <div><dt>Launches</dt><dd>{{ L.configuration.successful_launches + L.configuration.failed_launches }} ({{ L.configuration.failed_launches }} failed)</dd></div>
            <div v-if="L.configuration.attempted_landings"><dt>Landings</dt><dd>{{ L.configuration.successful_landings }} of {{ L.configuration.attempted_landings }}</dd></div>
          </dl>
        </template>

        <template v-if="L.booster">
          <h2 class="section-title">Booster</h2>
          <dl class="facts">
            <div><dt>Booster</dt><dd>{{ L.booster.serial_number }}</dd></div>
            <div><dt>This flight</dt><dd>{{ ordinal(L.booster.launcher_flight_number) }}</dd></div>
            <div v-if="L.booster.turn_around_time"><dt>Since last flight</dt><dd>{{ L.booster.turn_around_time }}</dd></div>
            <div v-if="L.booster.previous_flight"><dt>Last flew on</dt><dd>{{ L.booster.previous_flight }}</dd></div>
          </dl>
          <div v-if="L.booster.landing" class="panel">
            <b>Landing on {{ L.booster.landing.location }}</b>
            <span class="muted">{{ L.booster.landing.type }} {{ L.booster.landing.abbrev }}<template v-if="L.booster.landing.downrange_distance">, {{ thousands(L.booster.landing.downrange_distance) }} km downrange</template></span>
          </div>
        </template>

        <h2 class="section-title">Launch pad</h2>
        <PadMap :lat="L.pad.lat" :lon="L.pad.lon" :label="`Map of ${L.pad.location}`" />
        <ion-list class="inset spaced-sm">
          <ion-item>
            <ion-label>
              <h3>{{ L.pad.name }}</h3>
              <p>{{ L.pad.location }}</p>
              <template v-if="L.stats">
                <p>{{ thousands(L.stats.pad_launch_attempt_count) }} launches from this pad</p>
                <p v-if="L.stats.pad_turnaround">Pad turnaround {{ L.stats.pad_turnaround }}</p>
              </template>
            </ion-label>
          </ion-item>
        </ion-list>

        <template v-if="related.length">
          <h2 class="section-title">Related news</h2>
          <ion-list class="inset">
            <ion-item v-for="a in related" :key="a.id" :href="a.url" target="_blank" :detail="false">
              <img class="thumb small" slot="start" :src="a.thumb" alt="" loading="lazy" :style="{ '--tone': toneFor(a.id) }">
              <ion-label class="ion-text-wrap">
                <h3>{{ a.title }}</h3>
                <p>{{ a.news_site }}, {{ timeAgo(a.published_at) }}</p>
              </ion-label>
            </ion-item>
          </ion-list>
        </template>

        <template v-if="L.updates?.length">
          <h2 class="section-title">Updates</h2>
          <ion-list class="inset">
            <ion-item v-for="u in L.updates" :key="u.created_on">
              <ion-label class="ion-text-wrap">
                <h3>{{ u.comment }}</h3>
                <p>{{ timeAgo(u.created_on) }}</p>
              </ion-label>
            </ion-item>
          </ion-list>
        </template>

        <template v-if="L.info_urls?.length || L.flightclub_url">
          <h2 class="section-title">Links</h2>
          <ion-list class="inset">
            <ion-item v-for="u in L.info_urls" :key="u.url" :href="u.url" target="_blank" :detail="false">
              <ion-icon slot="start" :icon="globeOutline" />
              <ion-label>{{ u.title }} on {{ u.source }}</ion-label>
              <ion-icon slot="end" :icon="openOutline" class="muted" />
            </ion-item>
            <ion-item v-if="L.flightclub_url" :href="L.flightclub_url" target="_blank" :detail="false">
              <ion-icon slot="start" :icon="analyticsOutline" />
              <ion-label>Trajectory on Flight Club</ion-label>
              <ion-icon slot="end" :icon="openOutline" class="muted" />
            </ion-item>
          </ion-list>
        </template>
        <p v-if="L.stats" class="prose muted year-count">{{ L.provider.name }}'s {{ ordinal(L.stats.agency_launch_attempt_count_year) }} launch this year.</p>
      </template>
    </ion-content>
  </ion-page>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import { IonBackButton, IonButtons, IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonPage, IonSkeletonText, IonToolbar } from '@ionic/vue';
import { analyticsOutline, globeOutline, openOutline, playCircle } from 'ionicons/icons';
import CountdownClock from '@/components/CountdownClock.vue';
import LaunchTimeline from '@/components/LaunchTimeline.vue';
import PadMap from '@/components/PadMap.vue';
import ProviderMark from '@/components/ProviderMark.vue';
import SkeletonList from '@/components/SkeletonList.vue';
import { findLaunch, historyLoaded, launchesLoaded, news } from '@/data';
import { clockTime, isFinished, netLabel, ordinal, thousands, timeAgo, toneFor, userTz } from '@/utils/format';

// read once: Ionic keeps this page alive while the global route moves on
const id = String(useRoute().params.id);

const L = computed(() => findLaunch(id));
const finished = computed(() => isFinished(L.value!.status.abbrev));
const related = computed(() => news.value.filter((a) => a.launches.includes(id)));
</script>

<style scoped>
.head { display: flex; gap: 12px; align-items: center; margin: 8px 20px 0; }
.head p { margin: 0; font-size: 14px; color: var(--muted); }
h1.title { margin: 10px 20px 2px; font-size: 30px; font-weight: 800; line-height: 1.1; letter-spacing: -0.01em; }
.sub { margin: 0 20px; color: var(--muted); font-size: 15px; }
.clock-card { margin-top: 18px; }
.clock-card .clock-sm { font-size: calc(var(--clock-size) * 0.875); }
.times { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; margin-top: 14px; font-size: 13px; color: var(--backdrop-muted); }
.times b { display: block; color: var(--backdrop-text); font-size: 15px; font-weight: 600; }
.live-badge { color: var(--accent-ink); font-weight: 600; }
.spaced { margin-top: 14px; }
.spaced-sm { margin-top: 10px; }
.panel { margin: 10px 16px 0; padding: 12px 14px; border-radius: 14px; background: var(--ion-item-background); font-size: 15px; line-height: 1.45; }
.panel b { display: block; font-size: 17px; }
.panel p { margin: 8px 0 0; }
.bar { height: 8px; border-radius: 4px; background: var(--hairline); overflow: hidden; margin-top: 8px; }
.bar i { display: block; height: 100%; background: var(--go); }
.thumb.small { width: 56px; height: 56px; }
.year-count { margin-top: 20px; margin-bottom: 40px; font-size: 14px; }
.missing { margin-top: 24px; }
.result { margin: 0; font-size: 28px; font-weight: 800; line-height: 1.1; }
.clock-card .result.go { color: var(--go-bright); }
.clock-card .result.hold { color: var(--hold-bright); }
.sk-mark { width: 40px; height: 40px; --border-radius: 10px; }
.sk-provider { width: 40%; height: 14px; }
.sk-title { width: auto; height: 30px; margin: 12px 20px 0; }
.sk-clock { width: 70%; height: 40px; }
.sk-times { width: 85%; height: 14px; margin-top: 16px; }
</style>
