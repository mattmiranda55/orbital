import { defineConfig, minimal2023Preset } from '@vite-pwa/assets-generator/config';

// icon.svg is full-bleed; the preset's default padding shrinks it onto a white frame on the iOS home screen
export default defineConfig({
  preset: {
    ...minimal2023Preset,
    maskable: { ...minimal2023Preset.maskable, padding: 0 },
    apple: { ...minimal2023Preset.apple, padding: 0 },
  },
  images: ['public/icon.svg'],
});
