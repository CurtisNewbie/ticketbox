# 02: Comment artifacts and comment card previews

**What to build:** A comment can bind artifacts in order through `artifactIds`, and comment cards show those artifacts with the shared artifact card and Artifact Preview overlay. Comment create/update follows the image binding rules, comments expose ordered `artifacts` arrays and the comments response exposes `maxArtifacts`, comment update detachment leaves removed artifacts unbound for the sweep, and comment deletion removes its artifacts and files. Existing UI comment editing preserves artifacts because it omits `artifactIds`.

**Blocked by:** 01 (Ticket artifacts upload, ticket binding and Ticket View preview)

**Repo:** ticketbox

**Status:** done

- [x] Comment create and update bind `artifactIds` in order up to 20 per comment with blank, duplicate, unknown-id, ownership and already-attached validation and nil-keep/clear/replace semantics.
- [x] Comments carry ordered `artifacts` arrays and empty arrays when none; the comments response carries `maxArtifacts` equal to 20; a comment may have empty content when it carries artifacts or images.
- [x] Comment update removal clears the comment owner and position and leaves the row and file unbound; comment deletion removes its artifact rows and files.
- [x] Comment cards show artifact cards under comment content and images in artifact order, using the shared card and Artifact Preview overlay from ticket 01; existing comment editing preserves artifacts.
- [x] Existing Ticket Image comment binding, comment edit/delete behaviour and ticket artifacts remain unchanged.
- [x] `doc/api.md` and generated API registration cover comment `artifactIds`/`artifacts`/`maxArtifacts`; the ticketbox skill documents comment artifact binding; focused Go and frontend tests pass.
