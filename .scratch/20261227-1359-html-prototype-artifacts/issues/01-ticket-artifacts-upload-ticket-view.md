# 01: Ticket artifacts upload, ticket binding and Ticket View preview

**What to build:** An agent can upload a self-contained HTML prototype as an immutable Ticket Artifact and download it from Ticketbox with sandboxed isolation headers. A ticket can bind artifacts in order through `artifactIds`; Ticket View shows artifact cards with filename and inline 16:9 sandboxed iframe previews plus the shared full-screen Artifact Preview overlay, interactive inline on desktop and tap-to-full-screen on mobile. Abandoned unbound uploads are swept with their files. This slice also establishes the artifact storage model, lifecycle ordering, shared frontend card/preview, and Remote access coverage that comment and Agent Chat slices reuse.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] `POST /ticket/artifact` accepts one HTML file up to 10 MiB, rejects non-HTML, empty and oversized data, sanitizes the filename, and returns immutable `{id, filename, contentType, size, url}` metadata.
- [x] `GET /ticket/artifact?id=` returns the exact uploaded bytes with HTML content type, length, inline filename, nosniff, no-referrer and the sandbox CSP; missing or unknown ids fail with the standard error envelope and `TICKET_ARTIFACT_NOT_FOUND`.
- [x] Ticket create and update bind `artifactIds` in order up to 20 per ticket with blank, duplicate, unknown-id, ownership and already-attached validation and nil-keep/clear/replace semantics; ticket entries carry ordered `artifacts` arrays and empty arrays when none.
- [x] Ticket delete and restore preserve ticket artifacts; ticket update removal deletes removed artifact rows and files.
- [x] The hourly and startup sweep removes unbound artifacts older than the retention cutoff together with their files, keeping recent and attached artifacts.
- [x] Ticket View shows artifact cards after description and images with filename, expand control and inline 16:9 `sandbox="allow-scripts"` iframe in artifact order; desktop inline iframe is interactive and mobile inline preview is pointer-inert with tap/expand opening the full-screen preview.
- [x] The shared Artifact Preview overlay is near-full on desktop and edge-to-edge with safe-area header padding on mobile, sits above the calling dialog with background inert, and closes on close button, Escape or backdrop.
- [x] The artifact route works through the existing Remote access gate and direct navigation carries the same isolation headers as the iframe preview.
- [x] Storage order and cleanup follow the spec (file write before metadata insert with failure cleanup; commit then best-effort file unlink on deletion/sweep; lifecycle lock and transaction ownership).
- [x] `doc/api.md` and generated API registration cover the artifact endpoints and ticket `artifactIds`/`artifacts` fields; the ticketbox skill documents artifact upload, download and ticket binding; focused Go and frontend tests pass.
