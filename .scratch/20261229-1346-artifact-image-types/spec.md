**Status:** done

## Problem Statement

Ticket Artifacts accept only self-contained HTML prototypes. Agents cannot attach a raster image as an immutable, chat-attachable artifact through the artifact API, even though Ticket Images already show images and the artifact card/preview already exists for prototype HTML.

## Solution

Allow Ticket Artifacts to be either self-contained HTML or a raster image (PNG, JPEG, GIF or WebP), detected from bytes with the same allowlist Ticket Images use. Keep the existing upload/download endpoints, metadata shape, binding rules and immutability. HTML artifacts keep their sandboxed iframe preview; image artifacts render as an image in the shared artifact card, open in the Artifact Preview overlay as an image, and appear alongside HTML artifacts in the Agent Chat artifact list.

## Repos

- ticketbox — base `main`

## User Stories

1. As an agent, I want to upload a PNG, JPEG, GIF or WebP file to the Ticket Artifact API, so that I can attach a screenshot or diagram as an immutable artifact.
2. As an agent, I want HTML upload to keep working unchanged, so that existing prototype workflows are unaffected.
3. As an agent, I want unsupported files (PDF, plain text, SVG, unknown bytes, empty or over 10 MiB) rejected with a clear validation error, so that artifacts stay limited to safe HTML and raster images.
4. As a user, I want an image artifact attached to a ticket or comment to show an inline image preview in its artifact card, so that I can see it without leaving the ticket.
5. As a user, I want clicking an image artifact card or its expand button to open the Artifact Preview overlay showing the image and filename, so that I can inspect it at a larger size.
6. As a user, I want HTML artifact cards and the preview overlay to keep their sandboxed iframe rendering, so that HTML artifacts stay isolated from the ticket box.
7. As a user, I want the Agent Chat artifact list to include image artifacts with filename and upload time and open them in the Artifact Preview overlay, so that chat-uploaded images are discoverable like prototypes.
8. As a user, I want image artifacts to keep the same binding, ownership, deletion, chat-removal and unbound-sweep behavior as HTML artifacts, so that artifact lifecycle rules do not fork by type.
9. As a user, I want downloading an artifact URL to return the exact uploaded bytes with the stored content type, so that images load correctly from the inline card and overlay.
10. As an API consumer, I want the artifact metadata and download headers to state the actual detected content type, so that the frontend can choose image versus sandboxed HTML rendering from server data.
11. As a maintainer, I want the API docs, ticketbox skill docs and glossary to describe HTML and image artifacts, so that agents and readers see the current contract.

## Implementation Decisions

- Upload accepts `text/html; charset=utf-8` (unchanged HTML detection) or the Ticket Image allowlist: `image/png`, `image/jpeg`, `image/gif`, `image/webp`. Content type is detected from bytes with `http.DetectContentType`; filename extensions and client-provided MIME types are never trusted.
- Reuse the existing Ticket Image content-type allowlist and extension mapping instead of defining a second type table. SVG, PDF, text, AVIF, BMP and every other type are rejected with `VALIDATION_FAILED`.
- Keep the 10 MiB limit, non-empty rule, multipart shape, optional `sessionId` Agent Chat attachment, artifact metadata shape `{id, filename, contentType, size, url}`, 20-per-owner cap, ordering and explicit binding rules unchanged.
- Filename sanitization keeps the existing control/path stripping and 255-rune cap. The fallback when no usable filename remains is `artifact.<ext>` using the detected type (`html`, `png`, `jpg`, `gif`, `webp`), replacing the current `artifact.html`-only fallback.
- Artifact bytes stay exact and immutable on disk; image artifacts are not optimized or recompressed. Content type and size are stored in the existing artifact row without a schema change.
- `GET /ticket/artifact` returns the exact uploaded bytes with the stored `Content-Type`, `Content-Length`, inline `Content-Disposition` carrying the sanitized filename, `X-Content-Type-Options: nosniff` and `Referrer-Policy: no-referrer`. HTML artifacts additionally keep the existing sandbox `Content-Security-Policy`; image artifacts do not need the sandbox CSP because they are inert raster bytes, not active documents.
- Frontend rendering selects image preview when the artifact content type starts with `image/`; otherwise it uses the existing sandboxed iframe path. HTML sandbox attributes, referrer policy, filename header and expand button remain unchanged.
- The shared artifact card renders an image artifact's inline preview as an `<img>` (no iframe) inside the existing preview area, fitted with `object-fit: contain`; clicking the preview or expand button opens the Artifact Preview overlay.
- The Artifact Preview overlay keeps one overlay and title/close chrome, adds an image element alongside the iframe, and shows exactly one of them: iframe for HTML, image for images. Closing clears both iframe and image sources; Escape, backdrop click, focus restore and dialog-host handling stay unchanged.
- Agent Chat artifact listing keeps returning all artifacts newest first; the footer Prototypes button and picker copy stay unchanged, and picking an image row opens the image in the Artifact Preview overlay.
- Comment artifact cards reuse the same shared card and preview path; Ticket View and comment ordering between images and artifacts is unchanged.
- No artifact upload UI is added to the frontend; uploads remain through the API/agent flow. Ticket Images are unchanged.

## Testing Decisions

- Tests assert external behavior at existing public seams; no new seams are introduced.
- Domain seam (Ticket Artifact service): upload accepts HTML and each allowed image type sniffed from bytes, returns detected content type/size/URL, stores and downloads exact bytes, applies type-specific filename fallback, and rejects SVG, PDF, text, unknown, empty and over-limit data; existing binding and lifecycle tests still pass with image artifacts.
- HTTP seam (artifact handlers): multipart upload returns metadata for HTML and image artifacts; download returns stored content type and exact bytes with inline disposition, nosniff and no-referrer; HTML keeps the sandbox CSP while image responses omit it; validation errors use the standard JSON envelope; Agent Chat artifact list returns image artifacts with metadata.
- Frontend seam (embedded frontend logic/markup tests): shared card renders iframe for HTML and `<img>` for image artifacts; overlay branches between iframe and image, sets title, and clears both sources on close; expand/click behavior works for both types; Agent Chat artifact list includes image artifacts and opens the matching preview; existing HTML sandbox assertions remain green.
- Prior art: existing Ticket Artifact domain tests, artifact HTTP tests, Ticket Image type validation tests and frontend artifact harness tests.

## Required Skills

None — `AGENTS.md` requires `miso`, loaded by every task in this repo.

## Acceptance Criteria

- [x] `POST /ticket/artifact` accepts non-empty HTML and PNG/JPEG/GIF/WebP images up to 10 MiB, sniffed from bytes, and rejects all other types, SVG, empty input and oversized input with `VALIDATION_FAILED`.
- [x] Uploaded image artifacts return metadata with detected `contentType`, exact `size`, sanitized filename with type-based `artifact.<ext>` fallback and relative artifact URL.
- [x] Artifact bytes are stored and downloaded exactly; image artifacts are not recompressed; no database schema change is required.
- [x] `GET /ticket/artifact` returns exact bytes with stored content type, `Content-Length`, inline disposition, `nosniff` and `no-referrer`; HTML keeps the sandbox CSP and image responses omit it.
- [x] Ticket View and comment artifact cards render image artifacts as inline `<img>` previews and HTML artifacts as sandboxed iframes.
- [x] Artifact Preview overlay displays image artifacts as images and HTML artifacts as sandboxed iframes, with unchanged close, Escape, backdrop and focus behavior.
- [x] Agent Chat artifact list includes image artifacts newest first, keeps the Prototypes label, and opens image artifacts in the Artifact Preview overlay.
- [x] Existing artifact binding, ownership, deletion, chat-removal and unbound-sweep behavior works unchanged for both types.
- [x] API docs, ticketbox skill docs and glossary describe HTML and image Ticket Artifacts; `doc/api.md` is regenerated with no misoapi drift.
- [x] Full check suite passes, including Go tests, embedded frontend checks and frontend logic tests.

## Out of Scope

- Arbitrary file types (PDF, text, Markdown, JSON, ZIP, video, audio).
- SVG, AVIF, BMP, TIFF or other image types outside the Ticket Image allowlist.
- Inline or browser-tab viewers and file-download cards for non-image files.
- Frontend artifact upload controls.
- Image optimization, thumbnail generation or compression for artifacts.
- Changes to Ticket Images, Ticket Image upload/download behavior or image preview navigation.
- Renaming the Agent Chat Prototypes button or dialog.
- Schema changes.

## Further Notes

- Existing stored artifacts all have `contentType: text/html; charset=utf-8` and need no migration.
- The shipped HTML artifact spec remains frozen; this change has its own record under `.scratch/`.
