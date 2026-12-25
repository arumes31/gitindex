# README visuals

All images are hand-written SVG files without external fonts, images or scripts.

| Files | Used for |
|-------|----------|
| `banner-light.svg`, `banner-dark.svg` | Hero banner, 1280x320 |
| `features-light.svg`, `features-dark.svg` | Feature cards |
| `how-it-works-light.svg`, `how-it-works-dark.svg` | Four-step diagram |

## Change an image

The light and dark file of a pair differ in one line: the `:root{--...}` palette at the top of
`<style>`. Edit the dark file, then rebuild the light one with its own palette line:

```bash
cd .github/assets
for name in banner features how-it-works; do
  palette=$(grep '^:root{' $name-light.svg)
  awk -v p="$palette" '/^:root\{/ { print p; next } { print }' $name-dark.svg > tmp.svg
  mv tmp.svg $name-light.svg
done
```

Rules:

- Animate only `opacity`, `transform` and `stroke-dashoffset`.
- The resting state of every element is the finished picture. Keyframes only describe where an
  element comes from, so the image is complete when animations are off.
- Keep the `prefers-reduced-motion` rule as the last line of `<style>`.
- The banner tagline has a fixed `textLength` of 850. The `type` and `hold` keyframes, the `line`
  clip path and the caret position use the same number.
- Keep text at 32 px or more, or it is unreadable on a phone.
- SVGO is not used: it saves about 2 % and removes `role="img"`.

Check a change in a real browser at 1012 px and 360 px width, in light and dark mode. To test
reduced motion in Chromium, start it with `--force-prefers-reduced-motion`. DevTools emulation
does not reach SVG files inside `<img>`.
