# Agent Chat local file previews are served to Local access and authenticated Remote Sessions and reuse the sandboxed HTML preview policy

Agent Chat assistant messages can link local markdown and HTML files inside the opencode session
workspace, and previewing them exposes files from the user's local repository. The ticket box
therefore serves these previews to **Local access** requests and **Remote access** requests with a
valid **Remote Session**, accepts only regular markdown and HTML files inside the real session
workspace, stores no copy, and re-reads the file on demand. HTML previews reuse the ADR-0003
opaque-origin sandbox and network-free policy, while markdown previews render through the existing
sanitized markdown renderer.

Considered options: allowing the Home Option absolute path as a second root (rejected because a
Worker's ticket worktree may sit outside it and it widens file access); serving previews to
non-loopback requests without a Remote Session (rejected because it would expose workspace files to
the LAN); disabling scripts in HTML previews (rejected because the sandboxed HTML preview policy
already isolates inline scripts and local HTML previews need them); storing a copy in the ticket
box (rejected because the linked file should reflect local edits and previews re-read the file on
demand).

Consequences: remote clients with a valid Remote Session receive the same `localFiles` metadata and
previews, while non-loopback requests without a valid Remote Session or while Remote access is off
are rejected with `401` before the preview endpoint runs; local markdown previews may load images
like existing chat markdown; a file that disappears or leaves the workspace between message listing
and click fails that preview; and HTML previews cannot reach the network or Ticketbox APIs.
