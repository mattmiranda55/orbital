<template>
  <div class="map" role="img" :aria-label="label">
    <svg :viewBox="`0 0 ${W} ${H}`" aria-hidden="true">
      <path :d="grid" fill="none" class="grid" />
      <path v-if="landPath" :d="landPath" class="land" stroke-width="0.6" />
      <circle :cx="x" :cy="y" r="14" class="halo" />
      <circle :cx="x" :cy="y" r="5" class="pin" stroke-width="2" />
    </svg>
  </div>
</template>

<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { geoGraticule10, geoMercator, geoPath } from 'd3-geo';
import { land } from '@/utils/geo';

const props = defineProps({
  lat: { type: Number, required: true },
  lon: { type: Number, required: true },
  label: { type: String, required: true },
});

const W = 358, H = 170;
const proj = geoMercator().center([props.lon, props.lat]).scale(520).translate([W / 2, H / 2]);
const path = geoPath(proj);
const [x, y] = proj([props.lon, props.lat])!;
const grid = path(geoGraticule10())!;
const landPath = ref('');

onMounted(async () => {
  landPath.value = path(await land)!;
});
</script>

<style scoped>
.map { margin: 0 16px; border-radius: 14px; overflow: hidden; background: var(--backdrop); }
svg { display: block; width: 100%; height: auto; }
.grid { stroke: color-mix(in srgb, var(--backdrop-text) 8%, transparent); }
.land { fill: var(--land); stroke: var(--land-edge); }
.halo { fill: color-mix(in srgb, var(--accent) 18%, transparent); }
.pin { fill: var(--accent); stroke: var(--backdrop); }
</style>
