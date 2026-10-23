import landUrl from "world-atlas/land-110m.json?url";
import { feature } from "topojson-client";

// Natural Earth 110m land, fetched as a file (not bundled into JS) so the service worker can cache it.
export const land = fetch(landUrl)
  .then((r) => r.json())
  .then((world) => feature(world, world.objects.land));
