<template>
  <div class="globe">
    <canvas ref="globe" role="img" aria-label="Globe showing the station's position and ground track"></canvas>
    <div v-if="tleLoaded" class="pos"><span>Now over</span><b>{{ latlon }}</b></div>
    <div v-if="tleLoaded" class="legend"><span><i></i>Last 45 min</span><br><span><i class="next"></i>Next 45 min</span></div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue';
import { geoGraticule10, geoOrthographic, geoPath } from 'd3-geo';
import { range } from 'd3-array';
import { issAt, useIss } from '@/composables/useIss';
import { tleLoaded } from '@/data';
import { land } from '@/utils/geo';
import { cssVar } from '@/utils/format';

const canvas = useTemplateRef('globe');
const { now, satrec, position } = useIss();

const latlon = computed(() => {
  const { lat, lon } = position.value;
  return `${Math.abs(lat).toFixed(1)}° ${lat >= 0 ? 'N' : 'S'}, ${Math.abs(lon).toFixed(1)}° ${lon >= 0 ? 'E' : 'W'}`;
});

// ground track as [lon, lat] points every 30 s across the given offsets from now
const track = (from: number, to: number) => range(from, to, 30).map((s) => {
  const p = issAt(satrec.value, now.value + s * 1000);
  return [p.lon, p.lat];
});

// the watcher must be registered during setup so Vue stops it on unmount; drawing starts once the land shapes load
let draw = () => {};
watch([now, tleLoaded], () => draw());

onMounted(async () => {
  const landShape = await land;
  const el = canvas.value!;
  const ctx = el.getContext('2d')!;
  const proj = geoOrthographic().clipAngle(90);
  const path = geoPath(proj, ctx);
  const graticule = geoGraticule10();
  const C = { sea: cssVar('--sea'), land: cssVar('--land'), accent: cssVar('--accent'), backdrop: cssVar('--backdrop'), text: cssVar('--backdrop-text') };

  draw = () => {
    const size = el.clientWidth, dpr = devicePixelRatio;
    if (el.width !== size * dpr) { el.width = el.height = size * dpr; }
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, size, size);

    const { lat, lon } = position.value;
    proj.translate([size / 2, size / 2 - 10]).scale(size * 0.4).rotate(tleLoaded.value ? [-lon, -lat * 0.6] : [0, -20]);

    ctx.beginPath(); path({ type: 'Sphere' }); ctx.fillStyle = C.sea; ctx.fill();
    ctx.globalAlpha = 0.07; ctx.beginPath(); path(graticule); ctx.strokeStyle = C.text; ctx.lineWidth = 1; ctx.stroke();
    ctx.globalAlpha = 1; ctx.beginPath(); path(landShape); ctx.fillStyle = C.land; ctx.fill();
    if (!tleLoaded.value) return;

    ctx.lineWidth = 2; ctx.strokeStyle = C.accent;
    ctx.setLineDash([]); ctx.beginPath(); path({ type: 'LineString', coordinates: track(-2700, 1) }); ctx.stroke();
    ctx.globalAlpha = 0.6; ctx.setLineDash([5, 5]); ctx.beginPath(); path({ type: 'LineString', coordinates: track(0, 2701) }); ctx.stroke();
    ctx.globalAlpha = 1; ctx.setLineDash([]);

    const [x, y] = proj([lon, lat])!;
    ctx.globalAlpha = 0.22; ctx.beginPath(); ctx.arc(x, y, 13, 0, 2 * Math.PI); ctx.fillStyle = C.accent; ctx.fill();
    ctx.globalAlpha = 1; ctx.beginPath(); ctx.arc(x, y, 6, 0, 2 * Math.PI); ctx.fill();
    ctx.lineWidth = 2; ctx.strokeStyle = C.backdrop; ctx.stroke();
  };

  draw();
});
</script>

<style scoped>
.globe { position: relative; margin: 8px 16px 0; border-radius: 20px; background: var(--backdrop); overflow: hidden; }
canvas { display: block; width: 100%; aspect-ratio: 1; }
.pos { position: absolute; left: 16px; bottom: 14px; color: var(--backdrop-text); font-size: 13px; }
.pos b { display: block; font-family: var(--font-display); font-size: 22px; font-stretch: var(--display-stretch); font-weight: 750; font-variant-numeric: tabular-nums; }
.legend { position: absolute; right: 16px; bottom: 14px; color: var(--backdrop-muted); font-size: 12px; text-align: right; line-height: 1.6; }
.legend i { display: inline-block; width: 18px; height: 0; border-top: 2px solid var(--accent); vertical-align: middle; margin-right: 6px; }
.legend i.next { border-top-style: dashed; opacity: 0.7; }
</style>
