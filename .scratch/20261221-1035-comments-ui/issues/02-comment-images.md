# 02: Comment images end to end

**What to build:** Comments can carry up to 20 attached images, with no `[imageN]` placeholders in comment text. A user can add images from the comment composer with the same picker, paste, drag-and-drop, staged thumbnail removal, and preview flow as a ticket description, and can post text only, images only, or both. Comment images are stored as Ticket Images owned by one comment, never appear in the ticket description's images, remain downloadable through the existing image endpoint, and are returned in the comment list as ordered metadata with download URLs so agents can fetch them. Abandoned unbound uploads stay with the existing sweep.

**Blocked by:** 01

**Repo:** ticketbox

**Status:** done

- [x] Comment entries can bind an ordered list of up to 20 existing unbound Ticket Images; image-only comments are accepted, while empty text with no images is rejected with `VALIDATION_FAILED`.
- [x] Unknown image ids return `TICKET_IMAGE_NOT_FOUND`; images already attached to another description or comment are rejected with `VALIDATION_FAILED`; failures are atomic and leave comments, image ownership, and counts unchanged.
- [x] Comment images are stored with exclusive comment ownership and position, are excluded from description images, are never deleted by unbound-image cleanup or unsaved-edit release, and download through the existing image endpoint.
- [x] The comment list returns each comment's ordered `images` array with `{id, filename, contentType, size, url}` metadata; agent reads see the images and can download their bytes.
- [x] The UI comment composer uploads selected, pasted, and dropped images like the description composer, shows removable staged thumbnails and preview, and submits their ids with the comment.
- [x] Posted comment images render as thumbnails beneath the comment and open in the existing image preview dialog.
- [x] Domain, HTTP, frontend logic, and browser verification cover text-only, image-only, text+images, limits, ownership isolation, and preview; the ticketbox agent skill and generated API docs describe comment images and their download URLs.
