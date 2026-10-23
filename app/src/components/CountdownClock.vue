<template>
  <div class="clock" role="timer" :aria-label="text">
    <span class="pfx" aria-hidden="true">{{ text.slice(0, 2) }}</span>
    <span class="digits" aria-hidden="true" :data-ghost="ghost">{{ digits }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue';
import { useNow } from '@/composables/useNow';
import { countdown } from '@/utils/format';

const props = defineProps({ net: { type: String, required: true } });

const now = useNow();
const text = computed(() => countdown(props.net, now.value));
const digits = computed(() => text.value.slice(2));
// unlit segments drawn behind the digits
const ghost = computed(() => digits.value.replace(/\d/g, '8'));
</script>
