# 01: Assistant file-link image previews

**What to build:** When the opencode agent presents a workspace image with a markdown image or link in its assistant response, the Agent Chat shows a thumbnail row below that response and clicking opens the existing image preview dialog. The ticket box extracts the workspace file link, removes the raw link from displayed assistant text, returns metadata with a relative image URL, proxies the bytes through the existing Agent Chat image endpoint, and keeps no stored copy. This slice also adds the shared assistant response image metadata, endpoint support, and frontend rendering that later tool-result images reuse.

**Blocked by:** None (can start immediately)

**Repo:** ticketbox

**Status:** done

- [x] Assistant messages in Agent Chat with an accepted workspace markdown image or link image show an ordered row of thumbnails below the response.
- [x] Clicking an assistant response thumbnail opens the existing image preview dialog with the full image.
- [x] Accepted markdown image and link nodes are removed from displayed assistant text; other markdown stays unchanged.
- [x] Relative, absolute-inside-workspace and `file:` URI destinations resolve against the opencode session workspace.
- [x] Out-of-workspace paths, `..` traversal, symlink escapes, missing files, directories, non-images, unsupported image types and oversized files are ignored and leave markdown unchanged.
- [x] Response images are ordered by source order, capped at 20 per message, and an image-only assistant message still appears.
- [x] Message history responses carry response image metadata and relative ticket box URLs only, never image bytes.
- [x] The image endpoint serves assistant response images with the correct content type, length and inline filename, including messages listed from older page cursors.
- [x] Existing user and queued message image previews, URL shapes, error codes and tests stay unchanged.
- [x] Assistant response previews survive history reload, pagination and live assistant text updates; they appear after the existing completion refresh.
- [x] Response images work through Remote access using the existing same-origin session cookie gate.
- [x] No ticket box table, column or disk storage is added for Agent Chat Response Images.
- [x] Generated API registration and API documentation are updated; the full check script passes.
