<template>
  <ion-list class="inset" aria-busy="true" aria-label="Loading">
    <ion-item v-for="i in rows" :key="i">
      <ion-skeleton-text v-if="lead" slot="start" animated class="lead" />
      <ion-label>
        <h3><ion-skeleton-text animated :style="{ width: `${widths[i % widths.length]}%` }" /></h3>
        <p><ion-skeleton-text animated class="sub" /></p>
      </ion-label>
      <ion-skeleton-text v-if="thumb" slot="end" animated class="thumb-ph" />
    </ion-item>
  </ion-list>
</template>

<script setup lang="ts">
import { IonItem, IonLabel, IonList, IonSkeletonText } from '@ionic/vue';

defineProps({
  rows: { type: Number, default: 5 },
  lead: { type: Boolean, default: true },
  thumb: { type: Boolean, default: false },
});

// varied line lengths so the placeholder reads as a list, not a grid
const widths = [72, 58, 80, 64, 50];
</script>

<style scoped>
.lead { width: 40px; height: 40px; margin: 10px 12px 10px 0; --border-radius: 10px; }
.sub { width: 40%; }
.thumb-ph { width: 72px; height: 72px; margin: 10px 0 10px 12px; --border-radius: 10px; }
</style>
