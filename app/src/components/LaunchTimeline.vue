<template>
  <div ref="track" class="htl" role="list" aria-label="Launch timeline" @pointerdown="touched" @wheel.passive="touched" @touchstart.passive="touched">
    <div
      v-for="(s, i) in timeline"
      :key="i"
      class="step"
      role="listitem"
      :class="{ done: i < cur || (!active && i <= cur), current: active && i === cur }"
      :aria-current="active && i === cur ? 'step' : undefined"
      :style="{ '--p': progress(i) }"
    >
      <span class="t">{{ relTime(s.relative_time) }}</span><span class="node" aria-hidden="true"></span>
      <b>{{ s.type.abbrev }}</b>
      <p v-if="s.type.description">{{ s.type.description }}</p>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, useTemplateRef, watch } from 'vue';
import { useNow } from '@/composables/useNow';
import { findLaunch } from '@/data';
import { isFinished, relSeconds, relTime } from '@/utils/format';

// only rendered for launches that have a timeline
const props = defineProps({ launchId: { type: String, required: true } });

const launch = computed(() => findLaunch(props.launchId)!);
const timeline = computed(() => launch.value.timeline!);
const times = computed(() => timeline.value.map((s) => relSeconds(s.relative_time)));

const now = useNow();
const liftedOff = computed(() => launch.value.status.abbrev === 'In Flight' || isFinished(launch.value.status.abbrev));
// LL2 can take minutes to post a slip, so the timeline waits just short of T0 until LL2 reports liftoff
const t = computed(() => {
  const sinceNet = (now.value - new Date(launch.value.net).getTime()) / 1000;
  return liftedOff.value ? sinceNet : Math.min(sinceNet, -1);
});
const active = computed(() => t.value >= times.value[0] && t.value <= times.value[times.value.length - 1] + 300);
const cur = computed(() => times.value.findLastIndex((s) => s <= t.value));

function progress(i: number) {
  const span = times.value[i + 1] - times.value[i];
  return i === cur.value && span ? Math.min(1, (t.value - times.value[i]) / span) : 0;
}

// open on the latest step reached, keep it centred while the launch is happening, but leave the user alone for a bit after they scroll
const track = useTemplateRef('track');
let idleAt = 0;
let placed = false;
const touched = () => { idleAt = Date.now() + 6000; placed = true; };

function centre(instant: boolean) {
  if (cur.value < 0 || (placed && !active.value) || Date.now() <= idleAt) return;
  const box = track.value!;
  // zero while Ionic is still laying out the page
  if (!box.clientWidth) return;
  const el = box.children[cur.value] as HTMLElement;
  const left = Math.max(0, Math.min(el.offsetLeft - (box.clientWidth - el.offsetWidth) / 2, box.scrollWidth - box.clientWidth));
  if (Math.abs(box.scrollLeft - left) > 4) box.scrollTo({ left, behavior: instant ? 'instant' : 'smooth' });
  else placed = true;
}

onMounted(() => centre(true));
// re-check every tick rather than once per step: an early scroll can be lost while Ionic lays out
watch(now, () => centre(false));
</script>

<style scoped>
.htl { position: relative; display: flex; overflow-x: auto; scroll-snap-type: x proximity; padding: 2px 20px 6px; scrollbar-width: none; }
.htl::-webkit-scrollbar { display: none; }
.step { position: relative; flex: 0 0 132px; padding-right: 14px; scroll-snap-align: center; --p: 0; }
.step .t { display: block; height: 22px; font-family: var(--font-display); font-stretch: var(--display-stretch); font-size: 15px; font-weight: 700; font-variant-numeric: tabular-nums; color: var(--muted); }
.step::before, .step::after { content: ""; position: absolute; top: 30px; left: 6px; height: 2px; width: 100%; background: var(--hairline); }
.step::after { width: calc(100% * var(--p)); background: var(--accent-ink); }
.step:last-child::before, .step:last-child::after { display: none; }
.step .node { display: block; width: 12px; height: 12px; margin: 3px 0 10px; border-radius: 50%; background: var(--ion-background-color); border: 2px solid var(--tbd); box-sizing: border-box; position: relative; z-index: 1; }
.step b { display: block; font-size: 15px; font-weight: 650; line-height: 1.25; }
.step p { margin: 3px 0 0; font-size: 13px; line-height: 1.35; color: var(--muted); }
.step.done::before { background: var(--accent-ink); }
.step.done .node { background: var(--accent-ink); border-color: var(--accent-ink); }
.step.done b, .step.done .t { color: var(--muted); }
.step.current .node { width: 16px; height: 16px; margin: 1px 0 8px -2px; background: var(--accent); border-color: var(--accent); box-shadow: 0 0 0 5px color-mix(in srgb, var(--accent) 22%, transparent); }
.step.current .t, .step.current b { color: var(--accent-ink); }
</style>
