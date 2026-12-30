# 03: Update ticketbox skill and domain docs for the local-link preview path

**What to build:** Agents and maintainers are told to use **Agent Chat Local File Preview** instead
of **Ticket Artifact** uploads. The ticketbox skill removes artifact upload, attachment and download
guidance and tells the agent to write a workspace markdown or HTML file and link it in the assistant
reply. Glossary and ADRs describe the remaining sandboxed local HTML preview path only.

**Blocked by:** 01-remove-artifact-backend

**Repo:** ticketbox

**Status:** done

- [x] Ticketbox skill removes artifact endpoint, upload, attachment, comment-artifact and download instructions, and tells the agent to link a workspace markdown or HTML file in its assistant reply.
- [x] Glossary removes Ticket Artifact and Artifact Preview terms and keeps Agent Chat Local File Preview vocabulary accurate.
- [x] HTML sandbox ADR is rewritten for sandboxed local HTML file previews; ADR-0004's sandbox reference stays accurate.
- [x] Repo docs and comments no longer describe artifact upload or attachment behavior as current behavior.
