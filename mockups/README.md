# Mockups

Static HTML mockups of the app's v1 screens: Ionic web components (iOS mode) from a CDN, fake data, no build step.

## View them

The screens load shared ES modules, so serve the folder rather than opening files directly:

```bash
python3 -m http.server 4321 --directory mockups
```

Then open http://localhost:4321 for all screens side by side, or a single screen under `screens/`.

## Layout

- `index.html`: gallery of every screen in a phone frame
- `screens/`: one page per screen (launches, launch detail, news, ISS, station in 3D)
- `shared/theme.css`: colour and type tokens plus Ionic overrides, light and dark
- `shared/fake-data.js`: fixtures shaped like the trimmed LL2 / SNAPI responses the backend will serve
- `shared/ui.js`: countdown and date formatting helpers

## Not real yet

- All data is fake, including crew names. Times are relative to page load, so the countdown always runs.
- The 3D station is built from primitive shapes. The app will load the slimmed NASA IGOAL glTF, whose node names match the keys in `modules`.
- The ISS position comes from a made-up circular orbit, not a TLE.
- Buttons for webcasts, links, notifications and articles don't go anywhere.
