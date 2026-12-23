**Status:** done

## Problem Statement

The Ticketbox app icon looks dated on macOS. Its blue gradient tile with a ticket stub rising out of
an open box tray uses skeuomorphic shading and the tray shape that no longer matches the modern
macOS icon style. The same SVG also serves as the embedded web page favicon, so the outdated mark
appears in both Finder/Dock and the browser.

## Solution

Redraw the single Ticketbox icon SVG in a modern layer-based style with a new motif: three fanned
ticket stubs, with one crisp white front ticket carrying a notched perforation and two translucent
ticket cards behind it, on a deep Ticketbox-blue rounded-square background with soft highlights and
depth. The transparent outer margin and inset macOS-style rounded square stay inside the standard
macOS icon grid. The redesigned SVG replaces the current icon source, so the macOS app bundle
(`AppIcon.icns`) and the embedded web page favicon automatically share the new mark through the
existing build and embed path. No build flags, plist keys, install behavior, API, config or database
change.

## Repos

- ticketbox — base `main`

## User Stories

1. As a Ticketbox user, I want the app icon to look modern in the macOS Dock and Finder, so that it
   fits alongside current macOS app icons.
2. As a Ticketbox user, I want a fresh stacked-ticket mark instead of the old open tray, so that the
   icon reads as the ticket box product at a glance.
3. As a Ticketbox user, I want the icon to keep the Ticketbox blue identity, so that the app stays
   recognizable.
4. As a Ticketbox user, I want the icon to remain legible at 16px and 32px, so that small Dock,
   list and browser-tab sizes stay clear.
5. As a Ticketbox user, I want the same icon used as the page favicon, so that browser and desktop
   app show one consistent mark.
6. As a Ticketbox user, I want the app build to produce the `.icns` representations from the single
   SVG source, so that the bundle icon is generated consistently.
7. As a Ticketbox user, I want the bundle `Info.plist` and signing checks to keep passing, so that
   the installed app shows the new icon without breaking the build.
8. As a Ticketbox user, I want the install script to install the new icon, so that the app in
   `/Applications` updates on the next install.
9. As a maintainer, I want no API, database or config changes, so that existing data and behavior
   stay untouched.

## Implementation Decisions

- The icon artwork is the chosen prototype concept **A — Stacked stubs**: three fanned rounded ticket
  cards; the front card is crisp white with a soft light gradient, a horizontal perforation
  row with a circular side notch at each end, and a subtle shadow beneath it; the two rear cards are
  translucent white/light-blue cards offset and rotated behind it; all sit on a deep blue diagonal
  gradient rounded square with radial top-light, bottom-shade, corner sheen and vignette layers.
- The artwork stays a single 1024×1024 SVG with a transparent outer margin and an inset rounded
  square at the standard macOS icon grid (824×824 block with a large corner radius), so the system
  icon mask and the favicon both read correctly.
- The new SVG replaces the existing icon source used today by both the app build and the embedded
  page favicon; the build and favicon embedding paths do not change.
- The artwork uses only plain SVG shapes, masks, clip paths and gradients that `rsvg-convert`
  renders reliably; no filters, external fonts, images or scripts.
- The existing dark/light adaptive page styling is untouched; the favicon link continues to point
  at the embedded SVG asset with no inline data URI.
- Build and install scripts keep rendering the SVG at all ten macOS iconset sizes through
  `rsvg-convert`, assembling with `iconutil`, copying `AppIcon.icns` before ad-hoc signing, and
  declaring `CFBundleIconFile` as before.
- No runtime Dock-icon API, Go handler, config key, schema change or API payload change is added.

## Contracts

### Data

None — no database tables, rows or payload shapes change.

### Interfaces

App bundle contract (unchanged):

| Path/Key | Value |
|---|---|
| `Ticketbox.app/Contents/Resources/AppIcon.icns` | Icon containing 16, 32, 128, 256, 512 and 1024 pixel representations (with @2x counterparts) |
| `Info.plist` `CFBundleIconFile` | `AppIcon` |

Web contract (unchanged): the embedded page's `<link rel="icon">` resolves to the embedded SVG icon
asset served under the static path, and the asset returns valid SVG markup from the binary.

Build tool dependency (unchanged): `rsvg-convert` and macOS `iconutil` remain required by the app
build; a missing tool fails the build with a clear error naming the tool.

### Config

None — no application config keys change.

## Invariants

- The single SVG icon source is the only artwork definition for both the app bundle icon and the web
  favicon.
- The SVG stays a valid standalone 1024×1024 document that renders under `rsvg-convert` at every
  iconset size.
- The generated `.icns` contains every required representation and is placed in the bundle before
  ad-hoc signing.
- The bundle `Info.plist` names `AppIcon`, and every built and installed bundle contains the new
  icon.
- The favicon remains embedded in the Go binary and works offline without external URLs.
- Existing bundle/install checks, app name, signing verification and all other app behavior stay
  intact.

## States and failure

- Icon generation is a build-time step with no runtime state.
- A missing `rsvg-convert` or `iconutil` fails the build with a non-zero exit naming the tool before
  signing an incomplete bundle.
- An SVG rendering or `iconutil` failure stops the build before `codesign` and does not leave a
  partially built bundle as success.
- Reinstalling replaces the installed bundle wholesale, including the new icon resource.

## Boundaries

No external services or network access. The build script owns SVG rendering, iconset assembly,
icon copy, plist writing and signing in that order; the embedded static filesystem serves the SVG
at runtime. No cache or lock changes are introduced.

## Testing Decisions

- Tests verify observable build artifacts and embedded markup, not SVG implementation details or
  exact pixel art.
- Existing seams are reused; no new seam is added:
  1. App build seam (`scripts/build-app-test.sh` running the app build): asserts `AppIcon.icns`
     exists with every required representation and pixel size, `Info.plist` declares `AppIcon`, and
     ad-hoc `codesign --verify --deep --strict` passes. Catches missing or invalid icon resource,
     plist drift and signing-order regressions.
  2. Install seam (`scripts/install-test.sh` bundle assertion): asserts the installed and
     reinstalled bundle carries the same icon resource, plist key and valid signature. Catches
     install copy or rewrite omissions.
  3. Embedded frontend/markup seam (`scripts/frontend-test.js`): asserts the page links a favicon to
     the embedded SVG asset instead of an inline data URI, exactly one SVG icon source exists in the
     embedded static assets, and the build script references that single icon source. Catches
     favicon drift and a second competing icon source.
- Prior art: the existing shell build/install assertions and Node static/markup checks in the
  repo check script.
- Visual quality (legibility at 16px and 32px, modern look) is reviewed by rendering the SVG and
  extracted iconset representations at small sizes before handover; no pixel-exact test is written.

## Required Skills

None — `AGENTS.md` already requires `miso` for every ticketbox task.

## Acceptance Criteria

- [x] The embedded icon SVG is redrawn as the chosen Stacked stubs modern mark and remains the only SVG icon source in the embedded static assets.
- [x] The SVG has a transparent outer margin and inset macOS-style rounded square, uses only `rsvg-convert`-safe SVG features, and renders cleanly at 16–1024px.
- [x] The built Ticketbox.app contains a valid `AppIcon.icns` generated from the new SVG with all required representations, its plist declares `AppIcon`, and ad-hoc signing verifies.
- [x] The installed Ticketbox.app carries the new icon and passes the install bundle assertions.
- [x] The embedded web page favicon links to the embedded SVG asset with no inline data URI and serves the new icon.
- [x] The full repository check script passes with no unrelated behavior changes.

## Out of Scope

- Native macOS 26 Icon Composer / Liquid Glass `.icon` / `Assets.car` artwork with light, dark and
  tinted variants.
- Any change to the desktop app's window chrome, menu bar icon, or other branding.
- Backend API, database schema, config or frontend behavior changes.

## Further Notes

- Prototype: throwaway branch `prototype-app-icon`, file
  `internal/static/static/prototype-app-icon.htm`, variant A — Stacked stubs (chosen by the user).
  The prototype is not part of `main`; the chosen SVG artwork is folded into the real icon source by
  this change.
- Shipped spec `.scratch/20261217-1708-app-icon/spec.md` stays frozen; this change has its own
  record.
