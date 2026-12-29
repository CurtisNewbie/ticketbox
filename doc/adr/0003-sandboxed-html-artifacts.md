# HTML artifacts render in a sandboxed opaque origin with no network access

An HTML **Ticket Artifact** is arbitrary HTML with inline CSS and JavaScript produced by an agent. It
is served by the single HTTPS listener and shown inside Ticketbox screens that run with Local access
or a Remote Session cookie. Rendering it as an ordinary same-origin page would let its scripts call
Ticketbox APIs with loopback access or the Remote Session, so the artifact must never execute with
Ticketbox's origin or credentials, whether embedded or opened directly.

Ticket Artifacts may also be raster images (PNG, JPEG, GIF or WebP). An image artifact is inert bytes
served with its stored `Content-Type`, `X-Content-Type-Options: nosniff` and `Referrer-Policy:
no-referrer`, without the sandbox `Content-Security-Policy`, and displayed as an image rather than a
document; the isolation decision below applies to HTML artifacts only.

The HTML artifact response therefore carries a `Content-Security-Policy` header with `sandbox
allow-scripts` and a strict `default-src 'none'` policy that allows only inline scripts and styles
plus `data:`/`blob:` media. Preview iframes also set `sandbox="allow-scripts"` without
`allow-same-origin`. Both paths put the document in an opaque origin: scripts run, cookies and
same-origin API reads are unavailable, forms and top-level navigation are blocked, and external
network requests are refused. Direct navigation to the artifact URL is sandboxed by the response
header, so it cannot bypass the iframe isolation, and the existing Remote access gate still covers
the route.

Considered options: a separate artifact origin or port (rejected because cookies are host-scoped
rather than port-scoped, and it would add a listener and Remote access exposure for the same
isolation); serving the bytes only as a non-rendered download and loading previews through a
`srcdoc` iframe (rejected because direct navigation should still be safe without dropping the
server-side isolation guarantee and an extra frontend fetch path); allowing external HTTPS
resources (rejected because prototypes are self-contained single files and network access would
widen the attack surface and exfiltration paths); rendering without sandbox attributes (rejected
because the artifact could act as the user).

Consequences: prototypes cannot load CDN libraries, fonts, remote images or make network calls;
links within a prototype cannot open Ticketbox pages or new windows, and forms do not submit; a
prototype that relies on network resources renders incompletely; inline scripts and styles still
run, so interactive prototypes work; direct navigation shows the sandboxed artifact rather than a
download; and no Ticketbox credential is sent to or usable by the artifact origin.
