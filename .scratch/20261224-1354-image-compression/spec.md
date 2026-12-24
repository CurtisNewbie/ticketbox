**Status:** done

## Problem Statement

Ticket Images are stored in SQLite as the raw uploaded bytes. PNG screenshots dominate the stored
bytes, so each upload grows the database quickly with no reduction in size. The user wants stored
images compressed losslessly: decoded pixels and metadata must stay unchanged, and existing images
must not be rewritten.

## Solution

Each upload that sniffs as PNG is losslessly recompressed before it is stored: the PNG IDAT stream
is recompressed with a better deflate implementation while every other chunk is kept byte-for-byte
and in its original order. The compressed bytes replace the upload bytes only when they are
strictly smaller and re-inflate to the exact original filtered scanlines; otherwise the original
bytes are stored. JPEG, GIF and WebP uploads are stored unchanged. Uploads behave as before:
metadata returned by the API, download, Ticket Image binding and error codes stay the same, except
a compressed PNG's stored size and downloaded bytes reflect the compressed bytes.

## Repos

- ticketbox — base `main`

## User Stories

1. As a ticketbox user, I want PNG uploads stored losslessly compressed so that my SQLite database
   grows more slowly without any loss of visual quality.
2. As a ticketbox user, I want every PNG upload path — ticket description images, comment images
   and Agent Chat staged images — to be compressed, so no upload bypasses the saving.
3. As a ticketbox user, I want all PNG metadata chunks and their order preserved, so tools that
   read colour profiles, text chunks, physical dimensions or other ancillary data still see the
   original metadata.
4. As a ticketbox user, I want the decoded PNG pixels to be identical to what I uploaded, so the
   displayed image does not change at all.
5. As a ticketbox user, I want an already-optimal PNG, a malformed PNG, or a JPEG/GIF/WebP upload
   to be accepted and stored byte-for-byte as uploaded, so compression never rejects or enlarges an
   upload.
6. As a ticketbox user, I want the upload response's `size` and the download's `Content-Length` to
   match the stored bytes, so the API reports the real stored size.
7. As a ticketbox user, I want existing Ticket Images already in SQLite left untouched, so this
   change only affects new uploads.
8. As a ticketbox user, I want no schema, API, config or frontend changes, so existing clients and
   the desktop app keep working unchanged.
9. As an opencode agent, I want Agent Chat staged images to remain valid PNG data URLs with
   unchanged pixels, so sending compressed staged images still works.
10. As a developer, I want compression isolated in the Ticket Image domain upload path, so the web
    handler, storage and download paths stay thin and unchanged.
11. As a developer, I want failure to compress to fall back silently to the original bytes, so an
    upload never fails because of optimisation.
12. As a developer, I want pure-Go dependencies only with no Go version upgrade, so the embedded
    desktop binary build stays simple.

## Implementation Decisions

- Lossless PNG optimisation runs synchronously inside the Ticket Image domain upload operation
  before the row is inserted. It applies to every upload accepted by the single Ticket Image upload
  endpoint, including ticket description, comment and Agent Chat staged images.
- Only bytes whose sniffed content type is `image/png` enter the PNG optimiser. JPEG, GIF and WebP
  uploads keep their current byte-for-byte storage behavior.
- The optimiser parses the PNG chunk sequence with a Go PNG chunk-parsing library rather than the
  standard `image/png` codec (which drops ancillary chunks) and rather than a hand-written parser.
  It concatenates the IDAT payloads, inflates the zlib stream to the original filtered scanline
  bytes, recompresses those exact bytes at the highest zlib compression level with
  `klauspost/compress/zlib`, and writes the result back as the IDAT sequence. Every non-IDAT chunk
  keeps its original bytes and relative order; the IDAT chunk split may differ.
- Before storing the optimised result, verify that inflating the new IDAT produces bytes equal to
  the original inflated scanline bytes, that the output still sniffs as `image/png`, and that the
  output is strictly smaller than the uploaded bytes. Only then store the optimised bytes and use
  their length as the stored size. Otherwise keep the exact uploaded bytes.
- A malformed PNG, unsupported PNG structure, inflate/deflate error or failed verification falls
  back to the original upload bytes. Compression never introduces a new upload error or failure
  code.
- Stored `content_type` remains `image/png`, filename sanitisation is unchanged, and `size` equals
  the length of the bytes actually stored. The download path already serves stored bytes and
  `Content-Length`; it is not changed. For compressed PNGs, downloaded bytes are the stored
  optimised bytes rather than the original upload bytes, while decoded pixels and all non-IDAT
  metadata remain unchanged.
- `klauspost/compress` is promoted from an indirect to a direct dependency for its zlib package.
  No cgo, external CLI tool, native library or Go version change is introduced.
- No schema change, migration, API contract change, configuration key, frontend change or new
  lock/cache is added. The upload operation owns orchestration: parse, recompress, verify, then
  insert one row. The existing image lifecycle lock and immutability-after-upload behaviour are
  unchanged; there is no cache or transaction ordering change.

## Testing Decisions

- Good tests assert observable behavior at the existing Ticket Image domain seam: upload metadata,
  stored size, downloaded bytes, lossless equivalence of decoded pixels, and preservation of
  non-IDAT chunk bytes/order. They do not assert internal helper functions or specific deflate
  internals.
- Seam: the Ticket Image domain service (`UploadImage` and `DownloadImage`) against a real
  temporary SQLite database, matching the existing domain seam and contract in the Ticket Image
  tests. The HTTP handler is a thin pass-through and existing endpoint tests keep covering its
  metadata contract.
- Test cases cover: a valid PNG with compressible IDAT and metadata chunks uploads smaller while
  preserving decoded pixels and all non-IDAT chunks; an already-small/optimal PNG and a malformed
  PNG keep exact uploaded bytes; JPEG, GIF and WebP keep exact uploaded bytes; stored size, download
  metadata and content length match stored bytes; existing oversize and type validation behavior is
  unchanged; existing tests whose fake PNG fixtures are not valid PNG continue to pass via the
  fallback path.

## Required Skills

- `miso` — Go/miso domain, database and web conventions; required by `AGENTS.md`.
- `tdd` — red → green implementation loop with red evidence per behavior.
- `code-review` — review pass before handover.

## Acceptance Criteria

- [x] Uploading a compressible PNG stores strictly fewer bytes and returns the compressed size.
- [x] The compressed PNG downloads with identical decoded pixels and every non-IDAT chunk
      byte-for-byte in its original order.
- [x] Already-optimal or malformed PNGs and all JPEG/GIF/WebP uploads are stored byte-for-byte
      unchanged.
- [x] Any parse/deflate/verification failure or non-smaller result falls back to the original
      bytes without failing the upload.
- [x] Every upload path through the Ticket Image upload operation gets the same compression
      behavior.
- [x] Existing Ticket Images, schema, API shape, config and frontend are unchanged.
- [x] The relevant Go test suite passes with new domain tests at the agreed seam.

## Out of Scope

- Recompressing or migrating existing Ticket Images already stored in SQLite.
- Lossless compression of JPEG, GIF or WebP, including cgo/native libraries, external CLI tools or
  a Go version upgrade.
- Lossy compression, resizing, re-filtering, palette reduction or stripping metadata.
- Async/background compression, progress UI or a configurable compression toggle.
- Frontend, schema, API contract or download-path changes.

## Further Notes

- No new `GLOSSARY.md` term and no ADR are needed: the change preserves Ticket Image meaning and
  its design is easy to revise later if other formats gain pure-Go metadata-preserving lossless
  optimisers.

## Contracts

### Data

`ticket_image` keeps its existing columns, types, indexes and uniqueness rules; no schema change.

| Column | Contract |
|---|---|
| `record_id` | Primary key; one row per Ticket Image id. Cardinality is exactly one row per id. |
| `data` | Stored image bytes: the original upload, or the verified lossless-compressed PNG when strictly smaller. Immutable after insert. |
| `size` | Byte length of `data`, not the original upload length when `data` was compressed. |
| `content_type` | Still the sniffed type, `image/png` for PNG uploads. |
| `filename` | Existing sanitised upload filename; unchanged by compression. |

### Interfaces

`POST /ticket/image` keeps its multipart contract and response shape `{id, filename, contentType,
size, url}`. `size` is the stored byte length. All existing failure codes and messages stay
unchanged; optimisation failure never produces an error response.

`GET /ticket/image?id=<id>` keeps its contract and returns the stored bytes with `Content-Type`,
`Content-Length` equal to the stored size, and inline `Content-Disposition`. For compressed PNGs,
the body is the stored optimized PNG, not the original upload bytes.

### Config

N/A — no new configuration keys or defaults; no existing setting changes.

## Invariants

- Every stored PNG decompresses to the exact same pixel content as the uploaded PNG, and every
  non-IDAT chunk's bytes and relative order are unchanged.
- A stored PNG is never larger than its uploaded bytes; replacement happens only when strictly
  smaller and verified.
- Ticket Image bytes remain immutable after upload; compression happens once before insertion.
- Every upload accepted by the Ticket Image upload path follows the same pipeline.
- JPEG, GIF and WebP bytes are stored unchanged.
- Existing rows are never rewritten by this feature.
- No upload is rejected because of compression.

## States and failure

No new state machine or transition is introduced; unbound, bound, detached and deleted Ticket
Image lifecycle states stay unchanged. On PNG parse, inflate, deflate or verification failure, or
when the result is not strictly smaller, the upload proceeds with the original bytes and the
existing behaviour applies. There is no retry. No new cleanup is needed. No new lock or cache is
introduced: the domain upload operation runs the transform synchronously before inserting the
unbound row, and existing lifecycle locking stays as it is.

## Boundaries

There are no new external systems. The HTTP client is the only boundary: it writes multipart file
bytes to the upload endpoint and receives metadata; it reads stored bytes from the download
endpoint. SQLite is owned and written only by ticketbox, with one row per image id. The opencode
agent boundary receives base64 data URLs of staged Ticket Images; those remain valid PNGs with
unchanged pixels and metadata.
