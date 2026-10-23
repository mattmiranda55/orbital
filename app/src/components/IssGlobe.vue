<template>
  <div class="globe">
    <canvas ref="globe" role="img" aria-label="Globe showing the station's position and ground track"></canvas>
    <div class="pos"><span>Now over</span><b>{{ latlon }}</b></div>
    <div class="legend"><span><i></i>Last 45 min</span><br><span><i class="next"></i>Next 45 min</span></div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted, ref, useTemplateRef } from 'vue';
import { geoGraticule10, geoOrthographic, geoPath } from 'd3-geo';
import { range } from 'd3-array';
import { iss } from '@/data';
import { land } from '@/utils/geo';
import { cssVar } from '@/utils/format';

const canvas = useTemplateRef('globe');
const latlon = ref('');
let timer = 0;

// fake circular orbit until CelesTrak TLE + satellite.js are wired in
const { orbit } = iss.value;
const inc = (orbit.inclination * Math.PI) / 180;
const T = orbit.period_min * 60;
const we = (2 * Math.PI) / 86164;
const t0 = Date.now() / 1000;
const u0 = 0.6, lon0 = -2.2;
function subpoint(t: number) {
  const u = u0 + (2 * Math.PI * t) / T;
  const lat = Math.asin(Math.sin(inc) * Math.sin(u));
  const lon = lon0 + Math.atan2(Math.cos(inc) * Math.sin(u), Math.cos(u)) - we * t;
  return [((((lon * 180) / Math.PI + 540) % 360) - 180), (lat * 180) / Math.PI];
}

onMounted(async () => {
  const landShape = await land;
  const el = canvas.value!;
  const ctx = el.getContext('2d')!;
  const proj = geoOrthographic().clipAngle(90);
  const path = geoPath(proj, ctx);
  const graticule = geoGraticule10();
  const C = { sea: cssVar('--sea'), land: cssVar('--land'), accent: cssVar('--accent'), backdrop: cssVar('--backdrop'), text: cssVar('--backdrop-text') };
  const track = (t: number, from: number, to: number) => range(from, to, 30).map((s) => subpoint(t + s));

  function draw() {
    const size = el.clientWidth, dpr = devicePixelRatio;
    if (el.width !== size * dpr) { el.width = el.height = size * dpr; }
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, size, size);

    const t = Date.now() / 1000 - t0;
    const [lon, lat] = subpoint(t);
    proj.translate([size / 2, size / 2 - 10]).scale(size * 0.4).rotate([-lon, -lat * 0.6]);

    ctx.beginPath(); path({ type: 'Sphere' }); ctx.fillStyle = C.sea; ctx.fill();
    ctx.globalAlpha = 0.07; ctx.beginPath(); path(graticule); ctx.strokeStyle = C.text; ctx.lineWidth = 1; ctx.stroke();
    ctx.globalAlpha = 1; ctx.beginPath(); path(landShape); ctx.fillStyle = C.land; ctx.fill();

    ctx.lineWidth = 2; ctx.strokeStyle = C.accent;
    ctx.setLineDash([]); ctx.beginPath(); path({ type: 'LineString', coordinates: track(t, -2700, 1) }); ctx.stroke();
    ctx.globalAlpha = 0.6; ctx.setLineDash([5, 5]); ctx.beginPath(); path({ type: 'LineString', coordinates: track(t, 0, 2701) }); ctx.stroke();
    ctx.globalAlpha = 1; ctx.setLineDash([]);

    const [x, y] = proj([lon, lat])!;
    ctx.globalAlpha = 0.22; ctx.beginPath(); ctx.arc(x, y, 13, 0, 2 * Math.PI); ctx.fillStyle = C.accent; ctx.fill();
    ctx.globalAlpha = 1; ctx.beginPath(); ctx.arc(x, y, 6, 0, 2 * Math.PI); ctx.fill();
    ctx.lineWidth = 2; ctx.strokeStyle = C.backdrop; ctx.stroke();

    const ns = lat >= 0 ? 'N' : 'S', ew = lon >= 0 ? 'E' : 'W';
    latlon.value = `${Math.abs(lat).toFixed(1)}° ${ns}, ${Math.abs(lon).toFixed(1)}° ${ew}`;
  }
  draw();
  timer = window.setInterval(draw, 1000);
});

onUnmounted(() => clearInterval(timer));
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
