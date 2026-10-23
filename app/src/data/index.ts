import { ref } from "vue";
import * as fixtures from "./fixtures";

// Pages read data only from here. Launches come from the API; the fixture only gives the array its type.
export const launches = ref(fixtures.launches.slice(0, 0));
export const launchesLoaded = ref(false);
export const news = ref(fixtures.news);
export const iss = ref(fixtures.iss);

export { modules, vehicleFamilies } from "./fixtures";

export async function loadLaunches() {
  const res = await fetch("/api/launches");
  if (!res.ok) throw new Error(`GET /api/launches failed: ${res.status}`);
  launches.value = await res.json();
  launchesLoaded.value = true;
}
