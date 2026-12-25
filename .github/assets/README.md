# README visuals

The SVG files are hand-written, without external fonts, images or scripts. Keep every file under 1 MB.

| Files | Used for |
|-------|----------|
| `banner-light.svg`, `banner-dark.svg` | Hero banner, 1280x320 |
| `features-light.svg`, `features-dark.svg` | Feature cards |
| `how-it-works-light.svg`, `how-it-works-dark.svg` | Four-step diagram |
| `demo.webp` | Capture of the running app |

## Change an SVG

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

## Record the demo

Start the app on port 6541 and open the repository page once, so its README and images are
cached. Work in an empty folder. Install Playwright with
`npm i playwright && npx playwright install chromium`, then save this as `demo.js`:

```js
const { chromium } = require('playwright');
const fs = require('fs');

(async () => {
  const browser = await chromium.launch();
  const page = await browser.newPage({ viewport: { width: 960, height: 600 } });
  const list = [];
  const frame = async (seconds) => {
    const file = `f${String(list.length).padStart(3, '0')}.png`;
    await page.screenshot({ path: file });
    list.push(`file '${file}'\nduration ${seconds}`);
  };

  await page.goto('http://localhost:6541/');
  await page.waitForTimeout(3000); // card entrance animation
  await frame(1.6);
  await page.click('#search-input');
  for (const key of 'dns') {
    await page.keyboard.type(key);
    await frame(0.12);
  }
  await frame(1.2);
  await page.click('a[href="/repo/resolix"]');
  await page.waitForLoadState('networkidle');
  await frame(1.6);
  for (let y = 60; y <= 900; y += 60) {
    await page.evaluate((top) => window.scrollTo({ top, behavior: 'instant' }), y);
    await frame(0.08);
  }
  await frame(1.8);
  fs.writeFileSync('list.txt', list.join('\n') + '\n');
  await browser.close();
})();
```

Run it and encode the frames. The WebP plays three times and stops, so it does not move forever:

```bash
node demo.js
ffmpeg -f concat -i list.txt -vf fps=12.5 -c:v libwebp_anim -quality 70 -loop 3 demo.webp
```

If a viewer cannot show animated WebP, make a GIF from the same frames:

```bash
ffmpeg -f concat -i list.txt -vf "fps=10,scale=720:-2,split[a][b];[a]palettegen[p];[b][p]paletteuse" demo.gif
```
