# 01: Remove Ticket Artifact backend API, storage and attachments

**What to build:** Ticketbox no longer accepts or serves **Ticket Artifact** data. Artifact endpoints
are gone, ticket/comment/Agent Chat payloads no longer carry artifacts, artifact cleanup is removed
from chat deletion and unsaved-edit sweeping, and startup removes legacy artifact storage idempotently.
**Agent Chat Local File Preview** keeps its endpoint, limits and sandboxed HTML response with its own
constants and download writer.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Artifact upload, download and Agent Chat artifact-removal routes and handlers are removed; generated API registration and API docs match.
- [x] Ticket/comment create, update, list, get, delete and restore flows no longer accept or return artifact identifiers/lists or artifact caps; Agent Chat messages and chat deletion no longer reference artifacts.
- [x] Unsaved-edit sweep no longer touches artifacts; image behavior is unchanged.
- [x] Startup cleanup drops legacy artifact table and removes legacy artifact files directory idempotently, with tests.
- [x] Agent Chat local file endpoint still serves markdown and sandboxed HTML with its 10 MiB limit, loopback-only gate and CSP headers, covered by updated tests.
- [x] Removed artifact tests are deleted and remaining Go tests pass.
