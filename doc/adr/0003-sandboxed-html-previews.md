# Sandboxed local HTML previews render in an opaque origin with no network access

An Agent Chat Local File Preview may show an HTML file from the opencode session workspace. The file
is arbitrary HTML with inline CSS and JavaScript written by an agent, served by the single HTTPS
listener to Local access and authenticated Remote Session requests and shown in the shared preview
overlay. Rendering it as an ordinary same-origin page would let its scripts call Ticketbox APIs
with loopback access, so the preview must never execute with Ticketbox's origin or credentials,
whether embedded or opened directly. Non-loopback requests without a valid Remote Session are
rejected before the preview is served.

The local HTML preview response therefore carries a `Content-Security-Policy` header with `sandbox
allow-scripts` and a strict `default-src 'none'` policy that allows only inline scripts and styles
plus `data:`/`blob:` media. The preview iframe also sets `sandbox="allow-scripts"` without
`allow-same-origin`. Both paths put the document in an opaque origin: scripts run, cookies and
same-origin API reads are unavailable, forms and top-level navigation are blocked, and external
network requests are refused. The response also sends `X-Content-Type-Options: nosniff` and
`Referrer-Policy: no-referrer`. Direct navigation to the preview URL is sandboxed by the response
header, so it cannot bypass the iframe isolation, and the route serves only Local access and
authenticated Remote Session requests.

The rejected options are a separate preview origin or port (rejected because cookies are host-scoped
rather than port-scoped, and it would add a listener and exposure for the same isolation), serving
the file only as a non-rendered download and loading previews through a `srcdoc` iframe (rejected
because direct navigation should still be safe without dropping the server-side isolation guarantee
and an extra frontend fetch path), allowing external HTTPS resources (rejected because local HTML
previews are self-contained single files and network access would widen the attack surface and
exfiltration paths), and rendering without sandbox attributes (rejected because the preview could
act as the user).

The consequences are that local HTML previews cannot load CDN libraries, fonts, remote images or
make network calls, links within a preview cannot open Ticketbox pages or new windows, and forms do
not submit. A preview that relies on network resources renders incompletely, inline scripts and
styles still run so interactive previews work, direct navigation shows the sandboxed preview rather
than a download, and no Ticketbox credential is sent to or usable by the preview origin. Markdown
previews are unaffected and render through the existing sanitized markdown renderer.
