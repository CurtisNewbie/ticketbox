# 02: Tool-result image attachments

**What to build:** When an opencode assistant tool result carries a `file` content entry whose data is a supported image, the Agent Chat shows it in the assistant response thumbnail row alongside file-link images. The ticket box accepts both existing attachment shapes, detects the image type from bytes, ignores invalid or oversized entries quietly, orders tool-result images by assistant content part and entry order, and serves the bytes through the existing image endpoint without storing them.

**Blocked by:** 01: Assistant file-link image previews

**Repo:** ticketbox

**Status:** done

- [x] Tool-result file attachments in both accepted shapes produce response images on the assistant message.
- [x] Non-image files, unsupported image types, undecodable base64 and oversized entries are ignored without failing message history.
- [x] Tool-result images and markdown file-link images share one ordered response image list, ordered by assistant content part and source or entry order, capped at 20 per message.
- [x] Tool-result images still work when the opencode session workspace is unavailable; markdown file links are ignored in that case.
- [x] The image endpoint serves tool-result response images with the correct content type, length and inline filename, including messages listed from older page cursors.
- [x] Frontend response previews, preview click, live merge and pagination work for tool-result images without a separate UI path.
- [x] Existing user and queued message image behaviour stays unchanged.
- [x] Generated API registration and API documentation are updated; the full check script passes.
