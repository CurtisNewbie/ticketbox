# Agent Chat local file previews are local-only and reuse the sandboxed HTML preview policy

Agent Chat assistant messages can link local markdown and HTML files inside the opencode session
workspace, and previewing them exposes files from the user's local repository. The ticket box
therefore serves these previews only to **Local access** requests, accepts only regular markdown and
HTML files inside the real session workspace, stores no copy, and re-reads the file on demand;
remote clients keep ordinary markdown links. HTML previews reuse the ADR-0003 opaque-origin sandbox
and network-free policy, while markdown previews render through the existing sanitized markdown
renderer.

Considered options: allowing the Home Option absolute path as a second root (rejected because a
Worker's ticket worktree may sit outside it and it widens file access); serving previews through
Remote access under the Remote Session gate (rejected because a remote device could then read
arbitrary repository files); disabling scripts in HTML previews (rejected because the sandboxed
HTML preview policy already isolates inline scripts and local HTML previews need them); storing a
copy in the ticket box (rejected because the linked file should reflect local edits and previews
re-read the file on demand).

Consequences: remote clients see local links as ordinary markdown and the preview endpoint rejects
non-loopback peers even with a Remote Session cookie; local markdown previews may load images like
existing chat markdown; a file that disappears or leaves the workspace between message listing and
click fails that preview; and local HTML previews cannot reach the network or Ticketbox APIs.
