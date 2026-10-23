import { computed, onUnmounted, reactive, ref, watch } from "vue";
import { LightstreamerClient, Subscription } from "lightstreamer-client-web";

// NASA's public ISSLIVE feed; symbol meanings and units from ISS Mimic's ISS_Public_Telemetry.xlsx
const SERVER = "https://push.lightstreamer.com";
const ADAPTER_SET = "ISSLIVE";

const SYMBOLS = {
  quaternion: ["USLAB000018", "USLAB000019", "USLAB000020", "USLAB000021"],
  cmgMomentum: "USLAB000010",
  cmgsOnline: "USLAB000005",
  portSarj: "S0000004",
  starboardSarj: "S0000003",
  cabinPressure: "USLAB000058",
  urineTank: "NODE3000005",
  cleanWater: "NODE3000009",
};
const ITEMS = [...SYMBOLS.quaternion, SYMBOLS.cmgMomentum, SYMBOLS.cmgsOnline, SYMBOLS.portSarj, SYMBOLS.starboardSarj, SYMBOLS.cabinPressure, SYMBOLS.urineTank, SYMBOLS.cleanWater];

// TIME_000001 Status.Class 24 means the ground has signal (AOS); anything else is loss of signal
const AOS = "24";

const deg = (rad: number) => (rad * 180) / Math.PI;

// LVLH attitude quaternion (component 0 is the scalar) -> yaw, pitch, roll in degrees
function attitude(q0: number, q1: number, q2: number, q3: number) {
  return {
    roll: deg(Math.atan2(2 * (q0 * q1 + q2 * q3), 1 - 2 * (q1 * q1 + q2 * q2))),
    // clamped: float rounding can push the argument just past ±1, where asin is NaN
    pitch: deg(Math.asin(Math.max(-1, Math.min(1, 2 * (q0 * q2 - q3 * q1))))),
    yaw: deg(Math.atan2(2 * (q0 * q3 + q1 * q2), 1 - 2 * (q2 * q2 + q3 * q3))),
  };
}

export function useTelemetry(isOpen: () => boolean) {
  const values = reactive(Object.fromEntries(ITEMS.map((item) => [item, ""])));
  const signal = ref("");

  const client = new LightstreamerClient(SERVER, ADAPTER_SET);
  const data = new Subscription("MERGE", ITEMS, ["Value"]);
  data.addListener({ onItemUpdate: (u) => { values[u.getItemName()] = u.getValue("Value"); } });
  const time = new Subscription("MERGE", ["TIME_000001"], ["Status.Class"]);
  time.addListener({ onItemUpdate: (u) => { signal.value = u.getValue("Status.Class"); } });
  client.subscribe(data);
  client.subscribe(time);

  // only connected while the panel is open
  watch(isOpen, (on) => (on ? client.connect() : client.disconnect()), { immediate: true });
  onUnmounted(() => client.disconnect());

  const num = (symbol: string, dp: number) => (values[symbol] === "" ? "—" : Number(values[symbol]).toFixed(dp));

  const rows = computed(() => {
    const [q0, q1, q2, q3] = SYMBOLS.quaternion.map((s) => Number(values[s]));
    const hasAttitude = SYMBOLS.quaternion.every((s) => values[s] !== "");
    const a = attitude(q0, q1, q2, q3);
    return [
      { label: "Attitude roll / pitch / yaw", value: hasAttitude ? `${a.roll.toFixed(1)}° / ${a.pitch.toFixed(1)}° / ${a.yaw.toFixed(1)}°` : "—" },
      { label: "Gyroscope momentum", value: `${num(SYMBOLS.cmgMomentum, 0)}%` },
      { label: "Gyroscopes online", value: num(SYMBOLS.cmgsOnline, 0) },
      { label: "Cabin pressure", value: `${num(SYMBOLS.cabinPressure, 2)} psi` },
      { label: "Port array angle", value: `${num(SYMBOLS.portSarj, 0)}°` },
      { label: "Starboard array angle", value: `${num(SYMBOLS.starboardSarj, 0)}°` },
      { label: "Urine tank", value: `${num(SYMBOLS.urineTank, 0)}%` },
      { label: "Clean water tank", value: `${num(SYMBOLS.cleanWater, 0)}%` },
    ];
  });

  const status = computed(() => {
    if (signal.value === "") return "Connecting";
    return signal.value === AOS ? "Live" : "Loss of signal";
  });

  return { rows, status };
}
