# 02: Agent Chat local HTML file link previews

**What to build:** Extend Agent Chat Local File Preview to local HTML files inside the opencode session workspace. Assistant messages keep visible links to accepted `.html`/`.htm` files, clicking opens the shared preview overlay with a sandboxed `allow-scripts` iframe without `allow-same-origin`, and the local-access-only endpoint serves exact bytes with the ADR-0003 isolation CSP on every response including direct navigation. Remote clients keep ordinary links.

**Blocked by:** 01 (Agent Chat local markdown file link previews) — shares link extraction, metadata, endpoint and overlay infrastructure.

**Repo:** ticketbox

**Status:** done

- [x] Assistant messages with accepted workspace `.html`/`.htm` links keep visible markdown links; clicking opens the shared preview overlay with a sandboxed `allow-scripts` iframe without `allow-same-origin` and with `referrerpolicy="no-referrer"`, filename header, close/Escape/backdrop/focus behavior.
- [x] HTML acceptance requires non-empty bytes sniffing as `text/html; charset=utf-8` within 10 MiB; non-HTML, oversized, binary and rejected paths stay ordinary markdown; ordering, 20-link cap and response-image separation hold.
- [x] `GET /ticket/agent-chats/file` serves HTML bytes with the exact artifact isolation `Content-Security-Policy`, content type, length, inline filename, nosniff and no-referrer on every response including direct navigation, and stays Local access only.
- [x] Markdown, image, artifact and comment behavior stays unchanged; generated API documentation covers HTML preview isolation, and the full repository check script passes.
