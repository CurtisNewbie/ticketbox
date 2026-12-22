# 02: Agent Chat composer image upload

**What to build:** The Agent Chat composer accepts images by paste, file picker (`Add Images`), and drag and drop, using the existing upload-first flow and Ticket Image limits. Staged images appear as removable thumbnails with preview; the UI enforces the `maxImages` cap from the Agent Chat history response. Sending supports text only, text plus images, or images only, blocks while staged uploads are pending, sends ordered `imageIds` with the message, and treats slash text with images as a normal prompt through the existing API. Send failure keeps the text and clears staged images; success, closing, or switching chats clears staged images and cancels pending uploads. Image controls are disabled whenever the composer is disabled.

**Blocked by:** 01

**Repo:** ticketbox

**Status:** done

- [x] The Agent Chat composer shows an `Add Images` button with a hidden multiple-image input, supports paste and drag and drop on the textarea, and reuses staged thumbnail preview/removal and focus restoration without inserting text placeholders.
- [x] Staged uploads use the existing upload endpoint and Ticket Image limits (PNG/JPEG/GIF/WebP, 10 MiB each, max 20); the UI applies the server `maxImages` cap and reports upload/limit errors in the Agent Chat error area.
- [x] The composer sends text only, text plus images, or images only with ordered `imageIds`; an image-only message sends empty text; slash text with images is sent with `imageIds` and reaches opencode as a normal prompt.
- [x] Sending is blocked while uploads are pending with `Wait for image uploads to finish.`; send failure keeps text and clears staged images; success, close, or chat switch clears staged images and cancels pending uploads.
- [x] Add Images, file input, and staged remove controls are disabled when the composer is disabled.
- [x] History shows the backend `Images sent` placeholder for image-only messages and the text for text-plus-image messages; frontend logic and embedded-page tests cover these behaviors.
