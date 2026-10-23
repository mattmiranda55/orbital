import { computed } from "vue";
import { degreesLat, degreesLong, eciToGeodetic, gstime, json2satrec, propagate, type SatRec } from "satellite.js";
import { tle } from "@/data";
import { useNow } from "./useNow";

// SGP4 sub-satellite point; ECI speed is close enough to ground-relative for a readout
export function issAt(satrec: SatRec, ms: number) {
  const date = new Date(ms);
  const state = propagate(satrec, date);
  if (!state) throw new Error(`SGP4 could not propagate the ISS to ${date.toISOString()}`);
  const geo = eciToGeodetic(state.position, gstime(date));
  const { x, y, z } = state.velocity;
  return {
    lat: degreesLat(geo.latitude),
    lon: degreesLong(geo.longitude),
    altitudeKm: geo.height,
    speedKmh: Math.hypot(x, y, z) * 3600,
  };
}

export function useIss() {
  const now = useNow();
  const satrec = computed(() => json2satrec(tle.value));
  const position = computed(() => issAt(satrec.value, now.value));
  const periodMin = computed(() => 1440 / Number(tle.value.MEAN_MOTION));
  return { now, satrec, position, periodMin };
}
