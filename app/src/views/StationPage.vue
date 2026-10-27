<template>
  <ion-page>
    <ion-header>
      <ion-toolbar>
        <ion-buttons slot="start">
          <ion-back-button default-href="/tabs/iss" text="ISS" />
        </ion-buttons>
        <ion-title>Station</ion-title>
        <ion-buttons slot="end">
          <ion-button :aria-pressed="String(teleOpen)" @click="teleOpen = !teleOpen">Telemetry</ion-button>
        </ion-buttons>
      </ion-toolbar>
    </ion-header>
    <ion-content :scroll-y="false">
      <div ref="stage" slot="fixed" class="stage"></div>
      <div slot="fixed" class="hint" :class="{ hidden: (hintHidden || teleOpen) && !modelError }">
        <ion-spinner v-if="!modelLoaded && !modelError" name="crescent" />{{ hint }}
      </div>
      <div v-if="teleOpen" slot="fixed" class="telemetry">
        <div class="live"><span>Live from the station</span><b :class="{ lost: teleStatus !== 'Live' }">{{ teleStatus }}</b></div>
        <dl class="grid">
          <div v-for="r in tele" :key="r.label"><dt>{{ r.label }}</dt><dd>{{ r.value }}</dd></div>
        </dl>
      </div>
    </ion-content>

    <ion-modal
      ref="sheet"
      :is-open="sheetOpen"
      :breakpoints="[0, 0.38, 0.7]"
      :initial-breakpoint="0.38"
      :backdrop-breakpoint="0.7"
      :handle="true"
      @did-dismiss="select('', -1)"
    >
      <ion-content>
        <div class="sheet">
          <template v-if="vehicle">
            <h2>{{ vehicle.vehicle }}</h2>
            <p class="meta">{{ vehicle.port }}, docked {{ dockedAgo(vehicle.docked) }}</p>
            <p v-if="vehicleFamilies.has(vehicle.family)" class="blurb">{{ vehicleFamilies.get(vehicle.family) }}</p>
            <template v-if="vehicle.crew.length">
              <h3 class="sub">Crew who arrived on it</h3>
              <ion-list class="inset">
                <ion-item v-for="c in vehicle.crew" :key="c.id">
                  <div class="avatar" slot="start" :style="{ '--tone': toneFor(c.id) }" aria-hidden="true">{{ initials(c.name) }}</div>
                  <ion-label>
                    <h3>{{ c.name }}</h3>
                    <p>{{ c.role }}, {{ c.agency }}</p>
                  </ion-label>
                </ion-item>
              </ion-list>
            </template>
            <p v-else class="meta uncrewed">Uncrewed cargo flight.</p>
          </template>

          <template v-else-if="mod">
            <h2>{{ mod.name }}</h2>
            <p class="meta">{{ mod.agency }}, since {{ mod.year }}</p>
            <p class="blurb">{{ mod.blurb }}</p>
            <template v-if="dockedHere.length">
              <h3 class="sub">Docked here</h3>
              <ion-list class="inset">
                <ion-item v-for="d in dockedHere" :key="d.i" button :detail="true" @click="select('', d.i)">
                  <ion-label>
                    <h3>{{ d.vehicle }}</h3>
                    <p>{{ d.port }}</p>
                  </ion-label>
                </ion-item>
              </ion-list>
            </template>
            <ion-list class="inset wiki">
              <ion-item :href="mod.wiki" target="_blank" :detail="false">
                <ion-icon slot="start" :icon="bookOutline" />
                <ion-label>Read more on Wikipedia</ion-label>
                <ion-icon slot="end" :icon="openOutline" />
              </ion-item>
            </ion-list>
          </template>
        </div>
      </ion-content>
    </ion-modal>
  </ion-page>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref, useTemplateRef, watch } from 'vue';
import * as THREE from 'three';
import { OrbitControls } from 'three/addons/controls/OrbitControls.js';
import { IonBackButton, IonButton, IonButtons, IonContent, IonHeader, IonIcon, IonItem, IonLabel, IonList, IonModal, IonPage, IonSpinner, IonTitle, IonToolbar } from '@ionic/vue';
import { bookOutline, openOutline } from 'ionicons/icons';
import { station, stationLoaded } from '@/data';
import { loadStationModel, modules } from '@/station/model';
import { buildVehicles, port, vehicleFamilies } from '@/station/vehicles';
import { useTelemetry } from '@/composables/useTelemetry';
import { cssVar, initials, toneFor } from '@/utils/format';

const renderer = new THREE.WebGLRenderer({ antialias: true });
renderer.setPixelRatio(Math.min(devicePixelRatio, 2));

const scene = new THREE.Scene();
scene.background = new THREE.Color(cssVar('--backdrop'));
const camera = new THREE.PerspectiveCamera(40, 1, 0.5, 1500);
camera.position.set(62, 38, 74);

scene.add(new THREE.HemisphereLight(0xeeeeee, new THREE.Color(cssVar('--backdrop-raised')), 1.4));
const sun = new THREE.DirectionalLight(0xffffff, 2.2);
sun.position.set(40, 60, 30);
scene.add(sun);

const starPos = new Float32Array(1200 * 3).map(() => (Math.random() - 0.5) * 1200);
const stars = new THREE.BufferGeometry();
stars.setAttribute('position', new THREE.BufferAttribute(starPos, 3));
scene.add(new THREE.Points(stars, new THREE.PointsMaterial({ color: new THREE.Color(cssVar('--backdrop-muted')), size: 0.8, sizeAttenuation: false })));

const controls = new OrbitControls(camera, renderer.domElement);
controls.enableDamping = true;
controls.minDistance = 15;
controls.maxDistance = 450;

// both are swapped for real content once the model and the station feed arrive
let model = new THREE.Group();
let vehicles = new THREE.Group();
scene.add(model, vehicles);
const modelLoaded = ref(false);
const modelError = ref('');
let unmounted = false;

loadStationModel()
  .then((loaded) => {
    if (unmounted) {
      dispose(loaded);
      return;
    }
    scene.remove(model);
    model = loaded;
    scene.add(model);
    modelLoaded.value = true;
  })
  .catch((e) => {
    modelError.value = "Couldn't load the station model";
    throw e;
  });

const selModule = ref('');
const selVehicle = ref(-1);
const hintHidden = ref(false);
const sheet = useTemplateRef('sheet');
const hint = computed(() => modelError.value || (modelLoaded.value ? 'Tap a module or a docked vehicle' : 'Loading the station…'));

const vehicle = computed(() => (selVehicle.value >= 0 ? station.value.docked[selVehicle.value] : undefined));
const mod = computed(() => modules.get(selModule.value));
const dockedHere = computed(() => station.value.docked.map((d, i) => ({ ...d, i })).filter((d) => port(d.port).module === selModule.value));
const sheetOpen = computed(() => selModule.value !== '' || selVehicle.value >= 0);

const glow = new THREE.Color(cssVar('--accent')).multiplyScalar(0.4);
const black = new THREE.Color(0x000000);

// meshes carry { kind, key } from loadStationModel / buildVehicles
function highlight(on: boolean) {
  scene.traverse((o) => {
    const { kind, key } = o.userData;
    const selected = (kind === 'module' && key === selModule.value) || (kind === 'vehicle' && key === selVehicle.value);
    if (selected && o instanceof THREE.Mesh && o.material instanceof THREE.MeshStandardMaterial) o.material.emissive.copy(on ? glow : black);
  });
}

// pass '' / -1 to clear either side
function select(moduleKey: string, vehicleIndex: number) {
  highlight(false);
  const wasOpen = sheetOpen.value;
  selModule.value = moduleKey;
  selVehicle.value = vehicleIndex;
  highlight(true);
  if (sheetOpen.value) hintHidden.value = true;
  if (wasOpen && sheetOpen.value) sheet.value!.$el.setCurrentBreakpoint(0.38);
}

// a short press, so orbiting never selects
const raycaster = new THREE.Raycaster();
const pointer = new THREE.Vector2();
let down = { x: 0, y: 0, t: 0 };
renderer.domElement.addEventListener('pointerdown', (e) => { down = { x: e.clientX, y: e.clientY, t: performance.now() }; });
renderer.domElement.addEventListener('pointerup', (e) => {
  if (Math.hypot(e.clientX - down.x, e.clientY - down.y) > 6 || performance.now() - down.t > 350) return;
  const rect = renderer.domElement.getBoundingClientRect();
  pointer.set(((e.clientX - rect.left) / rect.width) * 2 - 1, -((e.clientY - rect.top) / rect.height) * 2 + 1);
  raycaster.setFromCamera(pointer, camera);
  const hit = raycaster.intersectObjects([model, vehicles], true).find((i) => i.object.userData.kind);
  if (!hit) select('', -1);
  else if (hit.object.userData.kind === 'vehicle') select('', hit.object.userData.key);
  else select(hit.object.userData.key, -1);
});

// vehicles follow the station feed; indices shift when it changes, so drop any selection first
function placeVehicles() {
  if (!stationLoaded.value || !modelLoaded.value) return;
  select('', -1);
  scene.remove(vehicles);
  dispose(vehicles);
  vehicles = buildVehicles(model);
  scene.add(vehicles);
}
watch([station, modelLoaded], placeVehicles, { immediate: true });

function dockedAgo(iso: string) {
  const days = Math.round((Date.now() - new Date(iso).getTime()) / 86400e3);
  if (days === 0) return 'today';
  if (days === 1) return 'yesterday';
  return `${days} days ago`;
}

const teleOpen = ref(false);
const { rows: tele, status: teleStatus } = useTelemetry(() => teleOpen.value);

const stage = useTemplateRef('stage');
let framed = false;
const resizer = new ResizeObserver(() => {
  const { clientWidth: w, clientHeight: h } = stage.value!;
  renderer.setSize(w, h);
  camera.aspect = w / h;
  camera.updateProjectionMatrix();
  if (!framed && w) {
    // the model is centred and in metres: fit ~80 m across, so a portrait phone starts on the pressurised modules
    const halfW = Math.atan(Math.tan(THREE.MathUtils.degToRad(camera.fov / 2)) * camera.aspect);
    camera.position.setLength(Math.max(120, 40 / Math.tan(halfW)));
    framed = true;
  }
});
const timer = new THREE.Timer();

onMounted(() => {
  stage.value!.appendChild(renderer.domElement);
  resizer.observe(stage.value!);
  timer.connect(document);
  renderer.setAnimationLoop(() => {
    timer.update();
    controls.update(timer.getDelta());
    renderer.render(scene, camera);
  });
});

function dispose(root: THREE.Object3D) {
  root.traverse((o) => {
    if (o instanceof THREE.Mesh || o instanceof THREE.Points) {
      o.geometry.dispose();
      [o.material].flat().forEach((m) => {
        Object.values(m).forEach((v) => { if (v instanceof THREE.Texture) v.dispose(); });
        m.dispose();
      });
    }
  });
}

// iOS WebGL memory is tight: free GPU resources as soon as the page goes
onUnmounted(() => {
  unmounted = true;
  resizer.disconnect();
  timer.dispose();
  renderer.setAnimationLoop(null);
  controls.dispose();
  dispose(scene);
  renderer.dispose();
  // iOS caps live WebGL contexts and dispose() keeps this one; without this a later visit can't create a renderer and the page stays blank
  renderer.forceContextLoss();
});
</script>

<style scoped>
ion-toolbar { --background: color-mix(in srgb, var(--backdrop) 90%, transparent); --color: var(--backdrop-text); }
ion-back-button, ion-toolbar ion-button { --color: var(--accent); }
ion-content { --background: var(--backdrop); }
.stage { position: absolute; inset: 0; touch-action: none; }
.stage :deep(canvas) { display: block; }
.hint { position: absolute; left: 50%; top: 12px; transform: translateX(-50%); padding: 6px 12px; border-radius: 999px; background: color-mix(in srgb, var(--backdrop-raised) 90%, transparent); color: var(--backdrop-muted); font-size: 13px; white-space: nowrap; pointer-events: none; transition: opacity 0.4s; }
.hint.hidden { opacity: 0; }
.hint ion-spinner { width: 14px; height: 14px; margin-right: 8px; vertical-align: -2px; color: var(--accent); }
.telemetry { position: absolute; left: 12px; right: 12px; top: 8px; padding: 12px 14px; border-radius: 16px; background: color-mix(in srgb, var(--backdrop-raised) 94%, transparent); color: var(--backdrop-text); }
.telemetry .grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px 14px; margin: 0; }
.telemetry dt { font-size: 12px; color: var(--backdrop-muted); }
.telemetry dd { margin: 1px 0 0; font-family: var(--font-display); font-size: 20px; font-stretch: var(--display-stretch); font-weight: 700; font-variant-numeric: tabular-nums; }
.telemetry .live { display: flex; justify-content: space-between; margin-bottom: 10px; font-size: 13px; color: var(--backdrop-muted); }
.telemetry .live b { color: var(--accent); font-weight: 600; }
.telemetry .live b::before { content: ""; display: inline-block; width: 7px; height: 7px; border-radius: 50%; background: currentColor; margin-right: 6px; vertical-align: 1px; animation: blink 1.6s infinite; }
.telemetry .live b.lost { color: var(--backdrop-muted); }
.telemetry .live b.lost::before { animation: none; }
@keyframes blink { 50% { opacity: 0.25; } }
.sheet { padding: 6px 20px 24px; }
.sheet h2 { margin: 10px 0 2px; font-size: 24px; font-weight: 800; }
.sheet .meta { margin: 0 0 10px; color: var(--muted); font-size: 14px; }
.sheet .blurb { margin: 0; font-size: 16px; line-height: 1.5; max-width: 60ch; }
.sheet .sub { margin: 18px 0 6px; font-size: 15px; font-weight: 700; color: var(--muted); }
.sheet ion-list { margin: 0 -4px; border-radius: 12px; }
.sheet .wiki { margin-top: 14px; }
.sheet .uncrewed { margin-top: 14px; }
</style>
