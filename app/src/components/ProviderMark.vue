<template>
  <!-- initials until the logo has actually loaded; the logo is a square avatar with its own background, so it fills the tile -->
  <div class="mark" aria-hidden="true">
    <span v-if="!loaded">{{ abbrev }}</span>
    <img v-if="logo" :class="{ loaded }" :src="logo" alt="" loading="lazy" @load="loaded = true">
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue';

defineProps({
  abbrev: { type: String, required: true },
  logo: { type: String },
});

const loaded = ref(false);
</script>

<style scoped>
.mark { position: relative; overflow: hidden; }
img { position: absolute; inset: 0; width: 100%; height: 100%; object-fit: cover; opacity: 0; }
img.loaded { opacity: 1; }
</style>
