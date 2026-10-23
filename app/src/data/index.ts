import { ref } from "vue";
import * as fixtures from "./fixtures";

// Pages read data only from here. API-backed values start as fixtures for their type; check the *Loaded flag before showing them.
export const launches = ref(fixtures.launches.slice(0, 0));
export const launchesLoaded = ref(false);
export const station = ref(fixtures.station);
export const stationLoaded = ref(false);
export const news = ref(fixtures.news.slice(0, 0));
export const newsLoaded = ref(false);
export const tle = ref(fixtures.tle);
export const tleLoaded = ref(false);

export { modules, vehicleFamilies } from "./fixtures";

async function getJson(path: string) {
  const res = await fetch(path);
  if (!res.ok) throw new Error(`GET ${path} failed: ${res.status}`);
  return res.json();
}

export async function loadLaunches() {
  launches.value = await getJson("/api/launches");
  launchesLoaded.value = true;
}

export async function loadStation() {
  station.value = await getJson("/api/station");
  stationLoaded.value = true;
}

export async function loadNews() {
  news.value = await getJson("/api/news");
  newsLoaded.value = true;
}

export async function loadTle() {
  tle.value = await getJson("/api/tle");
  tleLoaded.value = true;
}

export function loadAll() {
  return Promise.all([loadLaunches(), loadStation(), loadNews(), loadTle()]);
}
