import { ref } from "vue";
import * as fixtures from "./fixtures";

// Pages read data only from here, so fixtures swap to the Laravel API in this one file.
export const launches = ref(fixtures.launches);
export const news = ref(fixtures.news);
export const iss = ref(fixtures.iss);

export { modules, vehicleFamilies } from "./fixtures";
