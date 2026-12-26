# Rose

A red rose that grows out of the words “I love you” in 138 languages. One static page, no server. It is not part of Caller Whale and
nothing in the rest of this repository uses it.

```bash
npm install
npm run dev      # while changing it
npm run build    # writes dist/
```

**Vercel.** Import the repository and set **Root Directory** to `sites/rose`; Vercel recognises Vite and needs no other setting. Or, without
Git, run `npx vercel --prod` in this folder.

| File | What is in it |
| --- | --- |
| `src/rose.js` | The petals, leaves and stem, when each appears, and which phrase sits where. |
| `src/shaders.js` | The shapes and colours, computed on the graphics card. |
| `src/main.js` | The scene, the camera's path (`SHOTS`) and the controls. |
| `atlas/phrases.json` | The phrases. After changing one, run `npm install && npm run bake` in `atlas/` (needs Playwright), and correct “138” in `index.html`. |
| `public/rose.jpg` | The picture shown when someone shares the link. |

All phrases are drawn into one image beforehand (`src/atlas.webp`), so every device shows every script, whatever fonts it has.
Fonts: Lora and Noto, under the SIL Open Font License. The idea of a flower made of “I love you” comes from a reel by @animate.py; the
code here is new.
