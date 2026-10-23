import { onMounted, onUnmounted, ref } from "vue";

export function useNow() {
  const now = ref(Date.now());
  let timer = 0;
  onMounted(() => { timer = window.setInterval(() => { now.value = Date.now(); }, 1000); });
  onUnmounted(() => clearInterval(timer));
  return now;
}
