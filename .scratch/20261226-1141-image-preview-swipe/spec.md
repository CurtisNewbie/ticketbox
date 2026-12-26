**Status:** done

## Problem Statement

On iPhone Safari, tapping an image thumbnail sometimes opens an **Image Preview** as a blank white card: the preview controls exist and can be tapped, but the title, image, and buttons are not painted. Closing the preview can also fail or leave the underlying **Agent Chat** messages blank. This happens when the preview is opened as a second native modal dialog over an already modal dialog, and it is not caused by slow network or external CSS.

A message or ticket row that carries several images only shows one image in the preview, with no way to reach the next or previous image without closing the preview and tapping another thumbnail.

Older **Agent Chat Response Image** URLs also stop working after new messages push their source message off the latest opencode message page. Downloading such an image returns `AGENT_CHAT_IMAGE_NOT_FOUND` even though the message still exists in opencode and the chat history still shows its thumbnail.

## Solution

Render **Image Preview** as a centered overlay inside the dialog that opened it, instead of opening a second native modal dialog. The preview keeps its current centered-card look on phone and desktop, and closing it restores the underlying dialog without losing its painted content.

When the clicked thumbnail belongs to a row with more than one image, let the user move through that row in order with a horizontal swipe, visible Previous and Next buttons, or the Left and Right arrow keys, with a `current / total` counter. Navigation stops at the first and last image and never crosses into images from another row or message.

Resolve non-queued **Agent Chat Image** downloads by message id directly from opencode. The existing public image URL keeps serving the image bytes even after the message is no longer on the latest opencode page.

## Repos

- ticketbox — base `main`

## User Stories

1. As an iPhone Safari user, I want the **Image Preview** to paint its title, image, and controls every time, so that I can view and close an image reliably.
2. As an iPhone Safari user, I want closing an **Image Preview** to leave the **Agent Chat** content intact, so that I do not lose the conversation I was reading.
3. As a user, I want to tap an image thumbnail to open it in a centered preview card, so that the preview stays familiar on phone and desktop.
4. As a user with several images in one row, I want to swipe left to see the next image, so that I can browse them without closing the preview.
5. As a user with several images in one row, I want to swipe right to see the previous image, so that I can go back in the row.
6. As a desktop user, I want Previous and Next buttons and Left/Right arrow keys in the preview, so that I can move through a multi-image row without touch.
7. As a user in a multi-image preview, I want a `current / total` counter, so that I know which image I am viewing and how many remain.
8. As a user at the first image, I want Previous and right-swipe to do nothing, so that navigation stops at the start of the row.
9. As a user at the last image, I want Next and left-swipe to do nothing, so that navigation stops at the end of the row.
10. As a user viewing a single-image preview, I want no navigation buttons or counter, so that the preview stays uncluttered.
11. As an **Agent Chat** user, I want swipe navigation to cover the images of the message whose thumbnail I tapped, so that another message's images are never mixed in.
12. As a **Ticket** or **Comment** user, I want the same multi-image preview navigation for ticket images, comment images, and staged images, so that every thumbnail row behaves the same way.
13. As a user, I want Escape and the Close button to close the preview before the underlying dialog, so that I can dismiss the preview without losing the ticket or chat dialog.
14. As a user, I want a short or mostly vertical touch movement to be ignored, so that normal tapping and scrolling do not accidentally change the image.
15. As a user opening a preview from a keyboard, I want focus to move into the preview and return to the thumbnail on close, so that keyboard use stays predictable.
16. As an **Agent Chat** user, I want older response-image thumbnails to keep loading after new messages arrive, so that history stays viewable.
17. As an **Agent Chat** user, I want an old image URL that points to a message still present in opencode to download its bytes, so that reloading chat history does not break older images.
18. As an **Agent Chat** user, I want a genuinely missing message or image index to keep returning `AGENT_CHAT_IMAGE_NOT_FOUND`, so that existing failure behavior stays clear.
19. As an **Agent Chat** user, I want queued-message images to behave as they do now, so that queued uploads are not affected by the lookup change.
20. As the ticket box, I want to keep proxying image bytes without storing copies, so that existing storage and size/type limits stay unchanged.
21. As a user, I want opening the preview to avoid creating a second native modal dialog, so that iOS Safari's nested-dialog paint failure cannot occur.
22. As a developer, I want frontend behavior and backend image lookup covered by tests, so that preview navigation and old-image downloads stay working after future changes.

## Implementation Decisions

- **Image Preview container.** Replace the preview's native modal dialog layer with a non-modal overlay rendered inside the currently topmost open native dialog; use the document body only when no dialog is open. The overlay keeps the existing centered-card presentation, backdrop, filename title, image body, and Close button on all viewport sizes. No fullscreen preview layout is introduced on phone.
- **Overlay lifecycle.** Only one **Image Preview** is open at a time. Opening it moves/renders the overlay inside the active dialog host, blocks interaction with the host content, and remembers the triggering thumbnail for focus restore. Closing the preview hides/removes the overlay and restores focus. Closing or removing the host dialog also closes the preview.
- **Escape ordering.** When **Image Preview** is open, Escape closes the preview first and does not close the underlying dialog. The existing Escape handling then applies to the underlying dialog once the preview is closed.
- **Preview image source.** A preview receives the ordered image list from the thumbnail row that was clicked and the clicked image's index. The title and alt text continue to use the selected image's filename and fallback label. Moving to another image updates the image source, alt text, title, counter, and button disabled states in place.
- **Swipe gesture.** Touch navigation acts on the preview image/body. A horizontal swipe counts only when its horizontal movement is at least 40 CSS pixels and is greater than its vertical movement. Swipe left goes to the next image; swipe right goes to the previous image. Shorter or mostly vertical gestures are ignored.
- **Navigation controls.** When the preview row has more than one image, show Previous and Next buttons and a `current / total` counter in the preview footer alongside Close. Previous is disabled on the first image; Next is disabled on the last image. When the row has one image, hide the counter and both navigation buttons. Button labels use existing UI phrasing (`Prev`/`Next` or equivalent Title Case labels) with accessible names for previous and next image.
- **Keyboard navigation.** With the preview open and more than one image, Left Arrow moves to the previous image and Right Arrow moves to the next image, stopping at the ends. Escape closes the preview as above.
- **App-wide preview rows.** Every thumbnail row that opens **Image Preview** passes its full displayed image list in row order: **Agent Chat** message images (user, queued, and assistant response images), **Ticket** description images, **Comment** images, and staged images in create, edit, and **Agent Chat** composer flows. Single-image rows pass a one-image list. Removing a staged image continues to affect only staged state; the preview does not mutate the row.
- **Existing preview behavior.** Backdrop click keeps its current behavior (the preview closes only through Close or Escape, matching the current preview dialog). Broken or slow image loads keep the existing browser image behavior; no spinner or error card is added.
- **Stable image lookup.** For non-queued messages, the Agent Chat image endpoint resolves the message directly by session id and message id through opencode's single-message API instead of searching a page. The existing `cursor` query field remains accepted for compatibility, but message resolution no longer depends on the cursor or on the message being present on the latest page.
- **Lookup failure mapping.** OpenCode `SessionNotFoundError` and `LocationNotFoundError` keep mapping to `AGENT_SESSION_NOT_FOUND` and `AGENT_SESSION_LOCATION_NOT_FOUND`. OpenCode `MessageNotFoundError` maps to `AGENT_CHAT_IMAGE_NOT_FOUND`. Existing validation, unavailable-service, image-index, allowed-type, size, workspace, and cap behavior stays unchanged.
- **Queued images.** Queued user-message image download continues to use the opencode inbox path and does not use the single-message lookup.
- **No storage or schema change.** Image bytes are still proxied from opencode or the session workspace on each request; no image cache, database column, file copy, or new endpoint is added.
- **Orchestration.** The web image endpoint stays the orchestration entry point: validate parameters, confirm the Agent Chat is known, read the opencode endpoint, fetch the one message (or queue items for queued images), decode allowed images with existing limits, then write the selected image. There is no lock or cache in this read path.

## Testing Decisions

- Tests assert observable behavior at public boundaries, not private helpers or CSS implementation details.
- **Frontend preview/navigation seam (existing embedded frontend VM/fake-DOM tests).** Cover: opening from each row type passes the full row list and clicked index; overlay renders inside the active dialog rather than as a nested native modal; title/image/counter update on navigation; Previous/Next buttons disabled at first/last; swipe direction and threshold; Left/Right arrow keys; Escape closes preview before host; single image hides navigation/counter; focus restore/cleanup hooks where the harness models them. This catches preview state, context, and label regressions; it misses actual iOS Safari paint behavior, which is verified manually.
- **Go image endpoint seam (existing fake-OpenCode HTTP tests and web handler tests).** Cover: an assistant image message absent from the latest opencode page still downloads through the single-message lookup; a message with an image on an older page returns `200` with expected bytes and headers; `MessageNotFoundError` returns `AGENT_CHAT_IMAGE_NOT_FOUND`; unknown session keeps `AGENT_SESSION_NOT_FOUND`; queued images still use inbox behavior; validation and out-of-range index behavior stay unchanged. This catches stale-page regressions and error mapping.
- Prior art: existing Agent Chat response-image frontend tests, spawn OpenCode-boundary tests, and web image endpoint tests. Reuse their fake OpenCode fixtures and fake DOM harness instead of creating a new test framework.
- Manual acceptance on iPhone Safari after installing the build: open a thumbnail from an **Agent Chat** with multiple images, confirm the centered preview paints, swipe and use buttons/counter, close the preview, confirm the **Agent Chat** remains visible, and reload an older chat to confirm its response images still load.

## Required Skills

- `miso` — backend web/OpenCode boundary changes.

## Acceptance Criteria

- [ ] Tapping an image thumbnail opens a centered **Image Preview** that paints its title, image, and controls correctly on iPhone Safari.
- [x] Closing the preview does not blank or corrupt the underlying dialog, and Escape closes the preview before the host dialog.
- [x] The preview is rendered within the active dialog layer, not as a second native modal dialog.
- [x] A row with more than one image navigates in row order with left/right swipe, Previous/Next buttons, Left/Right arrow keys, and a `current / total` counter.
- [x] First/last navigation stops at the ends; single-image rows hide navigation buttons and counter.
- [x] Swipe navigation works for Agent Chat message images, ticket images, comment images, and staged images, and never mixes images from another row or message.
- [x] Existing `data:`/remote markdown and image storage/type/size/cap behavior is unchanged.
- [x] Older Agent Chat Response Image messages still download through the image endpoint when absent from the latest opencode page.
- [x] OpenCode message/session/location not-found and unavailable-service errors keep their specified mappings; queued images keep inbox behavior.
- [x] Frontend and Go regression tests pass, and `./scripts/check.sh` passes.
- [ ] Manual iPhone Safari verification passes.

## Out of Scope

- Fullscreen image viewer on phone.
- Cross-message or all-chat image browsing.
- Pinch zoom, download, share, delete, or image rotation controls.
- Image caching, persistent storage, thumbnails generated on the server, or schema changes.
- Changing Agent Chat image upload, markdown parsing, workspace safety rules, or OpenCode agent prompts/tools.
- Browser-driven iOS Safari automation; the Safari paint check stays manual.

## Further Notes

- The iPhone Safari failure is a paint/layering problem, not a slow image fetch or missing external stylesheet: the embedded page carries its CSS inline and scripts locally, and the image endpoint returns the image bytes.
- Remove the two untracked live-test PNGs used for earlier testing from the starting checkout when implementation starts; they are not part of this change.
