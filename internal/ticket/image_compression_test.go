// Seam: Ticket Image domain service — UploadImage and DownloadImage against a temporary
// SQLite database.
package ticket

import (
	"bytes"
	"compress/zlib"
	"encoding/binary"
	"hash/crc32"
	"image"
	"image/color"
	"image/png"
	"io"
	"testing"

	"github.com/curtisnewbie/miso/miso"
)

func encodeTestPNG(t *testing.T, img image.Image, level png.CompressionLevel) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: level}).Encode(&buf, img); err != nil {
		t.Fatalf("encode PNG: %v", err)
	}
	return buf.Bytes()
}

func makeRawPNGChunk(typ string, data []byte) []byte {
	chunk := make([]byte, 0, 12+len(data))
	var length [4]byte
	binary.BigEndian.PutUint32(length[:], uint32(len(data)))
	chunk = append(chunk, length[:]...)
	chunk = append(chunk, typ...)
	chunk = append(chunk, data...)
	crc := crc32.NewIEEE()
	crc.Write([]byte(typ))
	crc.Write(data)
	var checksum [4]byte
	binary.BigEndian.PutUint32(checksum[:], crc.Sum32())
	return append(chunk, checksum[:]...)
}

func splitRawPNGChunks(t *testing.T, data []byte) [][]byte {
	t.Helper()
	signature := []byte("\x89PNG\r\n\x1a\n")
	if !bytes.HasPrefix(data, signature) {
		t.Fatalf("data does not start with PNG signature: % x", data[:min(len(data), 8)])
	}
	chunks := make([][]byte, 0)
	for offset := len(signature); offset < len(data); {
		if len(data)-offset < 12 {
			t.Fatalf("truncated PNG chunk at offset %d", offset)
		}
		length := int(binary.BigEndian.Uint32(data[offset : offset+4]))
		end := offset + 12 + length
		if end > len(data) {
			t.Fatalf("PNG chunk at offset %d length %d exceeds data", offset, length)
		}
		chunks = append(chunks, data[offset:end])
		offset = end
	}
	return chunks
}

func joinRawPNGChunks(chunks [][]byte) []byte {
	data := append([]byte{}, []byte("\x89PNG\r\n\x1a\n")...)
	for _, chunk := range chunks {
		data = append(data, chunk...)
	}
	return data
}

func rawPNGChunkType(chunk []byte) string {
	return string(chunk[4:8])
}

func compressibleTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x / 4) % 2 * 255),
				G: uint8((y / 4) % 2 * 255),
				B: uint8(x % 8 * 32),
				A: 255,
			})
		}
	}
	raw := encodeTestPNG(t, img, png.NoCompression)
	chunks := splitRawPNGChunks(t, raw)
	idatCount := 0
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) == "IDAT" {
			idatCount++
		}
	}
	if idatCount != 1 {
		t.Fatalf("fixture IDAT chunks = %d, want 1", idatCount)
	}
	withMetadata := make([][]byte, 0, len(chunks)+3)
	for _, chunk := range chunks {
		switch rawPNGChunkType(chunk) {
		case "IHDR":
			withMetadata = append(withMetadata, chunk,
				makeRawPNGChunk("tEXt", []byte("Software\x00ticketbox-test")),
				makeRawPNGChunk("pHYs", []byte{0, 0, 0x0b, 0x13, 0, 0, 0x0b, 0x13, 1}))
		case "IDAT":
			withMetadata = append(withMetadata, chunk,
				makeRawPNGChunk("tEXt", []byte("Comment\x00after-idat")))
		default:
			withMetadata = append(withMetadata, chunk)
		}
	}
	return joinRawPNGChunks(withMetadata)
}

func splitIDATTestPNG(t *testing.T, data []byte, sizes ...int) []byte {
	t.Helper()
	chunks := splitRawPNGChunks(t, data)
	split := make([][]byte, 0, len(chunks)+len(sizes))
	idatChunks := 0
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) != "IDAT" {
			split = append(split, chunk)
			continue
		}
		payload := chunk[8 : len(chunk)-4]
		offset := 0
		for _, size := range sizes {
			if offset >= len(payload) {
				break
			}
			end := offset + size
			if end > len(payload) {
				end = len(payload)
			}
			split = append(split, makeRawPNGChunk("IDAT", payload[offset:end]))
			idatChunks++
			offset = end
		}
		if offset < len(payload) {
			split = append(split, makeRawPNGChunk("IDAT", payload[offset:]))
			idatChunks++
		}
	}
	if idatChunks < 2 {
		t.Fatalf("split IDAT fixture has %d IDAT chunks, want at least 2", idatChunks)
	}
	return joinRawPNGChunks(split)
}

func optimalTestPNG(t *testing.T) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, 3, 3))
	for y := 0; y < 3; y++ {
		for x := 0; x < 3; x++ {
			img.SetNRGBA(x, y, color.NRGBA{
				R: uint8((x / 4) % 2 * 255),
				G: uint8((y / 4) % 2 * 255),
				B: uint8(x % 16),
				A: 255,
			})
		}
	}
	raw := encodeTestPNG(t, img, png.NoCompression)
	chunks := splitRawPNGChunks(t, raw)
	var idat []byte
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) == "IDAT" {
			idat = append(idat, chunk[8:len(chunk)-4]...)
		}
	}
	reader, err := zlib.NewReader(bytes.NewReader(idat))
	if err != nil {
		t.Fatalf("inflate fixture IDAT: %v", err)
	}
	scanlines, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("read fixture scanlines: %v", err)
	}
	reader.Close()
	var buf bytes.Buffer
	writer, err := zlib.NewWriterLevel(&buf, 2)
	if err != nil {
		t.Fatalf("create fixture zlib writer: %v", err)
	}
	if _, err := writer.Write(scanlines); err != nil {
		t.Fatalf("write fixture scanlines: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close fixture zlib writer: %v", err)
	}
	optimal := make([][]byte, 0, len(chunks))
	wroteIDAT := false
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) == "IDAT" {
			if wroteIDAT {
				continue
			}
			wroteIDAT = true
			optimal = append(optimal, makeRawPNGChunk("IDAT", buf.Bytes()))
			continue
		}
		optimal = append(optimal, chunk)
	}
	return joinRawPNGChunks(optimal)
}

func nonIDATRawChunks(chunks [][]byte) [][]byte {
	nonIDAT := make([][]byte, 0, len(chunks))
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) != "IDAT" {
			nonIDAT = append(nonIDAT, chunk)
		}
	}
	return nonIDAT
}

func collapsedPNGChunkTypes(chunks [][]byte) []string {
	types := make([]string, 0, len(chunks))
	for _, chunk := range chunks {
		typ := rawPNGChunkType(chunk)
		if typ == "IDAT" && len(types) > 0 && types[len(types)-1] == "IDAT" {
			continue
		}
		types = append(types, typ)
	}
	return types
}

func assertPNGDecodedPixelsEqual(t *testing.T, original, got []byte) {
	t.Helper()
	originalImg, err := png.Decode(bytes.NewReader(original))
	if err != nil {
		t.Fatalf("decode original PNG: %v", err)
	}
	gotImg, err := png.Decode(bytes.NewReader(got))
	if err != nil {
		t.Fatalf("decode downloaded PNG: %v", err)
	}
	if originalImg.Bounds() != gotImg.Bounds() {
		t.Fatalf("downloaded bounds = %v, want %v", gotImg.Bounds(), originalImg.Bounds())
	}
	for y := originalImg.Bounds().Min.Y; y < originalImg.Bounds().Max.Y; y++ {
		for x := originalImg.Bounds().Min.X; x < originalImg.Bounds().Max.X; x++ {
			want := color.NRGBA64Model.Convert(originalImg.At(x, y))
			have := color.NRGBA64Model.Convert(gotImg.At(x, y))
			if have != want {
				t.Fatalf("downloaded pixel (%d,%d) = %v, want %v", x, y, have, want)
			}
		}
	}
}

func assertPNGNonIDATChunksPreserved(t *testing.T, original, got []byte) {
	t.Helper()
	originalChunks := splitRawPNGChunks(t, original)
	gotChunks := splitRawPNGChunks(t, got)
	originalNonIDAT := nonIDATRawChunks(originalChunks)
	gotNonIDAT := nonIDATRawChunks(gotChunks)
	if len(gotNonIDAT) != len(originalNonIDAT) {
		t.Fatalf("non-IDAT chunk count = %d, want %d", len(gotNonIDAT), len(originalNonIDAT))
	}
	for i := range originalNonIDAT {
		if !bytes.Equal(gotNonIDAT[i], originalNonIDAT[i]) {
			t.Fatalf("non-IDAT chunk %d = % x, want exact % x", i, gotNonIDAT[i], originalNonIDAT[i])
		}
	}
	originalTypes := collapsedPNGChunkTypes(originalChunks)
	gotTypes := collapsedPNGChunkTypes(gotChunks)
	if len(gotTypes) != len(originalTypes) {
		t.Fatalf("chunk type sequence = %v, want %v", gotTypes, originalTypes)
	}
	for i := range originalTypes {
		if gotTypes[i] != originalTypes[i] {
			t.Fatalf("chunk type sequence = %v, want %v", gotTypes, originalTypes)
		}
	}
}

func TestUploadImageCompressesPNGKeepingPixelsAndNonIDATChunks(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	original := compressibleTestPNG(t)

	img := uploadDomainImage(t, rail, db, "  screenshot.png  ", original)
	if img.ContentType != ImageTypePNG {
		t.Fatalf("contentType = %q, want %q", img.ContentType, ImageTypePNG)
	}
	if img.Filename != "screenshot.png" {
		t.Fatalf("filename = %q, want %q", img.Filename, "screenshot.png")
	}
	if img.Size >= int64(len(original)) {
		t.Fatalf("stored size = %d, want strictly smaller than uploaded %d", img.Size, len(original))
	}

	got, err := DownloadImage(rail, db, img.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage: %v", err)
	}
	if got.Size != img.Size {
		t.Fatalf("download size = %d, want stored %d", got.Size, img.Size)
	}
	if int64(len(got.Data)) != img.Size {
		t.Fatalf("downloaded bytes = %d, want stored size %d", len(got.Data), img.Size)
	}
	assertPNGDecodedPixelsEqual(t, original, got.Data)
	assertPNGNonIDATChunksPreserved(t, original, got.Data)
}

func TestUploadImageCompressesPNGWithSplitIDATChunks(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	original := splitIDATTestPNG(t, compressibleTestPNG(t), 7, 101)

	img := uploadDomainImage(t, rail, db, "split-idat.png", original)
	if img.Size >= int64(len(original)) {
		t.Fatalf("stored size = %d, want strictly smaller than uploaded %d", img.Size, len(original))
	}

	got, err := DownloadImage(rail, db, img.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage: %v", err)
	}
	if int64(len(got.Data)) != img.Size {
		t.Fatalf("downloaded bytes = %d, want stored size %d", len(got.Data), img.Size)
	}
	assertPNGDecodedPixelsEqual(t, original, got.Data)
	assertPNGNonIDATChunksPreserved(t, original, got.Data)
}

func invalidIDATTestPNG(t *testing.T) []byte {
	t.Helper()
	chunks := splitRawPNGChunks(t, compressibleTestPNG(t))
	invalid := make([][]byte, 0, len(chunks))
	wroteIDAT := false
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) == "IDAT" {
			if wroteIDAT {
				continue
			}
			wroteIDAT = true
			invalid = append(invalid, makeRawPNGChunk("IDAT", []byte("not-a-zlib-stream")))
			continue
		}
		invalid = append(invalid, chunk)
	}
	return joinRawPNGChunks(invalid)
}

func nonConsecutiveIDATTestPNG(t *testing.T) []byte {
	t.Helper()
	chunks := splitRawPNGChunks(t, compressibleTestPNG(t))
	mixed := make([][]byte, 0, len(chunks)+2)
	for _, chunk := range chunks {
		if rawPNGChunkType(chunk) != "IDAT" {
			mixed = append(mixed, chunk)
			continue
		}
		payload := chunk[8 : len(chunk)-4]
		mid := len(payload) / 2
		mixed = append(mixed,
			makeRawPNGChunk("IDAT", payload[:mid]),
			makeRawPNGChunk("tEXt", []byte("Comment\x00between-idat")),
			makeRawPNGChunk("IDAT", payload[mid:]))
	}
	return joinRawPNGChunks(mixed)
}

func corruptLastByte(data []byte) []byte {
	corrupt := append([]byte{}, data...)
	corrupt[len(corrupt)-1] ^= 0xff
	return corrupt
}

func TestUploadImageKeepsMalformedAndNonPNGExactBytes(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	compressible := compressibleTestPNG(t)
	cases := []struct {
		name        string
		filename    string
		data        []byte
		contentType string
	}{
		{"fake png body", "fake.png", imageTestPNG(), ImageTypePNG},
		{"truncated png", "truncated.png", compressible[:len(compressible)-5], ImageTypePNG},
		{"bad crc png", "bad-crc.png", corruptLastByte(compressible), ImageTypePNG},
		{"bad idat zlib", "bad-zlib.png", invalidIDATTestPNG(t), ImageTypePNG},
		{"non-consecutive idat", "split-idat-metadata.png", nonConsecutiveIDATTestPNG(t), ImageTypePNG},
		{"jpeg", "photo.jpg", imageTestJPEG(), ImageTypeJPEG},
		{"gif", "anim.gif", imageTestGIF(), ImageTypeGIF},
		{"webp", "pic.webp", imageTestWebP(), ImageTypeWebP},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			img := uploadDomainImage(t, rail, db, c.filename, c.data)
			if img.ContentType != c.contentType {
				t.Fatalf("contentType = %q, want %q", img.ContentType, c.contentType)
			}
			if img.Size != int64(len(c.data)) {
				t.Fatalf("stored size = %d, want original %d", img.Size, len(c.data))
			}
			got, err := DownloadImage(rail, db, img.RecordId)
			if err != nil {
				t.Fatalf("DownloadImage: %v", err)
			}
			if got.Size != img.Size || int64(len(got.Data)) != img.Size {
				t.Fatalf("download size = %d/%d, want stored %d", got.Size, len(got.Data), img.Size)
			}
			if !bytes.Equal(got.Data, c.data) {
				t.Fatalf("downloaded bytes changed; got % x, want exact % x", got.Data, c.data)
			}
		})
	}
}

func TestUploadImageKeepsOptimalPNGExactBytes(t *testing.T) {
	db := newDB(t)
	rail := miso.EmptyRail()
	original := optimalTestPNG(t)

	img := uploadDomainImage(t, rail, db, "optimal.png", original)
	if img.Size != int64(len(original)) {
		t.Fatalf("stored size = %d, want original %d", img.Size, len(original))
	}
	got, err := DownloadImage(rail, db, img.RecordId)
	if err != nil {
		t.Fatalf("DownloadImage: %v", err)
	}
	if int64(len(got.Data)) != img.Size {
		t.Fatalf("downloaded bytes = %d, want stored size %d", len(got.Data), img.Size)
	}
	if !bytes.Equal(got.Data, original) {
		t.Fatalf("stored PNG bytes changed; downloaded %d bytes differ from uploaded %d bytes", len(got.Data), len(original))
	}
}
