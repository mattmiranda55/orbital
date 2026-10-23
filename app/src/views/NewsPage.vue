<template>
  <ion-page>
    <ion-header :translucent="true">
      <ion-toolbar>
        <ion-title>News</ion-title>
      </ion-toolbar>
    </ion-header>
    <ion-content :fullscreen="true">
      <ion-refresher slot="fixed" @ion-refresh="refresh">
        <ion-refresher-content></ion-refresher-content>
      </ion-refresher>
      <ion-header collapse="condense">
        <ion-toolbar>
          <ion-title size="large">News</ion-title>
        </ion-toolbar>
      </ion-header>

      <a v-if="lead" class="lead" :href="lead.url" target="_blank" rel="noopener">
        <img class="art" :src="lead.image" alt="" :style="{ '--tone': toneFor(lead.id) }">
        <div class="body">
          <h2>{{ lead.title }}</h2>
          <p>{{ lead.summary }}</p>
          <span class="src"><b>{{ lead.news_site }}</b>, {{ timeAgo(lead.published_at) }}</span>
        </div>
      </a>

      <ion-list v-if="rest.length" class="inset feed" lines="inset">
        <!-- a click handler, not href: the launch tags inside are links themselves -->
        <ion-item v-for="a in rest" :key="a.id" button :detail="false" @click="openArticle(a.url)">
          <ion-label class="ion-text-wrap">
            <h3>{{ a.title }}</h3>
            <p class="src"><b>{{ a.news_site }}</b>, {{ timeAgo(a.published_at) }}</p>
            <router-link v-for="l in launchesFor(a.launches)" :key="l.id" class="tag" :to="`/launch/${l.id}`" @click.stop>{{ l.name }}</router-link>
          </ion-label>
          <img class="thumb" slot="end" :src="a.thumb" alt="" loading="lazy" :style="{ '--tone': toneFor(a.id) }">
        </ion-item>
      </ion-list>
    </ion-content>
  </ion-page>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { IonContent, IonHeader, IonItem, IonLabel, IonList, IonPage, IonRefresher, IonRefresherContent, IonTitle, IonToolbar, RefresherCustomEvent } from '@ionic/vue';
import { launches, loadNews, news } from '@/data';
import { timeAgo, toneFor } from '@/utils/format';

const lead = computed(() => news.value.at(0));
const rest = computed(() => news.value.slice(1));

// an article tagged with a tracked launch links to that launch's detail page
const launchesFor = (ids: string[]) => launches.value.filter((l) => ids.includes(l.id));

// opens Safari from the PWA; Capacitor's Browser plugin replaces this in the compiled app
const openArticle = (url: string) => window.open(url, '_blank', 'noopener');

async function refresh(e: RefresherCustomEvent) {
  try {
    await loadNews();
  } finally {
    e.target.complete();
  }
}
</script>

<style scoped>
.lead { display: block; margin: 8px 16px 8px; border-radius: 18px; overflow: hidden; background: var(--ion-item-background); color: inherit; text-decoration: none; }
.art { display: block; width: 100%; height: 190px; object-fit: cover; background: linear-gradient(135deg, color-mix(in srgb, var(--accent) var(--tone), var(--backdrop-raised)), var(--backdrop)); }
.body { padding: 14px 16px 16px; }
.lead h2 { margin: 0 0 6px; font-size: 22px; font-weight: 750; line-height: 1.2; }
.lead p { margin: 0 0 8px; font-size: 15px; line-height: 1.45; color: var(--muted); }
.src { font-size: 13px; color: var(--muted); }
.src b { color: var(--ion-text-color); font-weight: 600; }
.tag { display: inline-block; margin: 6px 6px 0 0; padding: 2px 8px; border-radius: 6px; font-size: 12px; font-weight: 600; background: rgba(var(--ion-color-primary-rgb), 0.14); color: var(--ion-color-primary); text-decoration: none; }
.feed { margin-top: 16px; margin-bottom: 24px; }
ion-item .thumb { margin: 10px 0 10px 12px; }
</style>
