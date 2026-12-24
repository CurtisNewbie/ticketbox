package ticket

import (
	"bytes"
	"compress/zlib"
	"io"
	"net/http"

	"github.com/curtisnewbie/miso/errs"
	"github.com/curtisnewbie/miso/miso"
	"github.com/dsoprea/go-png-image-structure"
	kzlib "github.com/klauspost/compress/zlib"
)

const (
	pngChunkIDAT = "IDAT"
	pngChunkIHDR = "IHDR"
	pngChunkIEND = "IEND"
)

func optimizePNG(rail miso.Rail, data []byte) []byte {
	compressed, err := recompressPNG(data)
	if err != nil {
		rail.Debugf("Ticket Image PNG optimization fell back to original bytes: %v", err)
		return data
	}
	return compressed
}

func recompressPNG(data []byte) ([]byte, error) {
	media, err := pngstructure.NewPngMediaParser().ParseBytes(data)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to parse PNG chunks")
	}
	chunkSlice, ok := media.(*pngstructure.ChunkSlice)
	if !ok {
		return nil, errs.NewErrf("parsed PNG is not a chunk slice")
	}
	chunks := chunkSlice.Chunks()
	if len(chunks) == 0 || chunks[0].Type != pngChunkIHDR || chunks[len(chunks)-1].Type != pngChunkIEND {
		return nil, errs.NewErrf("PNG chunk sequence is incomplete")
	}
	total := len(pngstructure.PngSignature)
	idatCount := 0
	idatEnded := false
	var idat []byte
	for _, chunk := range chunks {
		total += 12 + len(chunk.Data)
		if chunk.Type == pngChunkIDAT {
			if idatEnded {
				return nil, errs.NewErrf("PNG IDAT chunks are not consecutive")
			}
			idatCount++
			idat = append(idat, chunk.Data...)
		} else if idatCount > 0 {
			idatEnded = true
		}
	}
	if total != len(data) {
		return nil, errs.NewErrf("PNG chunk length does not match input length")
	}
	if idatCount == 0 {
		return nil, errs.NewErrf("PNG has no IDAT chunks")
	}

	scanlines, err := inflatePNGStream(idat)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to inflate PNG IDAT")
	}
	compressed, err := deflatePNGStream(scanlines)
	if err != nil {
		return nil, err
	}
	check, err := inflatePNGStream(compressed)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to verify recompressed PNG IDAT")
	}
	if !bytes.Equal(check, scanlines) {
		return nil, errs.NewErrf("recompressed PNG IDAT does not inflate to the original scanlines")
	}

	out, err := writeRecompressedPNG(chunks, compressed)
	if err != nil {
		return nil, err
	}
	contentType := http.DetectContentType(out)
	if contentType != ImageTypePNG {
		return nil, errs.NewErrf("recompressed PNG sniffs as %q", contentType)
	}
	if len(out) >= len(data) {
		return nil, errs.NewErrf("recompressed PNG is not strictly smaller")
	}
	return out, nil
}

func inflatePNGStream(data []byte) ([]byte, error) {
	reader, err := zlib.NewReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	defer reader.Close()
	return io.ReadAll(reader)
}

func deflatePNGStream(scanlines []byte) ([]byte, error) {
	var buf bytes.Buffer
	writer, err := kzlib.NewWriterLevel(&buf, kzlib.BestCompression)
	if err != nil {
		return nil, errs.Wrapf(err, "failed to create PNG zlib writer")
	}
	if _, err := writer.Write(scanlines); err != nil {
		return nil, errs.Wrapf(err, "failed to compress PNG Scanlines")
	}
	if err := writer.Close(); err != nil {
		return nil, errs.Wrapf(err, "failed to finish PNG zlib stream")
	}
	return buf.Bytes(), nil
}

func writeRecompressedPNG(chunks []*pngstructure.Chunk, compressed []byte) ([]byte, error) {
	var buf bytes.Buffer
	buf.Write(pngstructure.PngSignature[:])
	wroteIDAT := false
	for _, chunk := range chunks {
		if chunk.Type == pngChunkIDAT {
			if wroteIDAT {
				continue
			}
			wroteIDAT = true
			reencoded := &pngstructure.Chunk{
				Type:   pngChunkIDAT,
				Length: uint32(len(compressed)),
				Data:   compressed,
			}
			reencoded.UpdateCrc32()
			if _, err := reencoded.WriteTo(&buf); err != nil {
				return nil, errs.Wrapf(err, "failed to write PNG IDAT chunk")
			}
			continue
		}
		if _, err := chunk.WriteTo(&buf); err != nil {
			return nil, errs.Wrapf(err, "failed to write PNG %s chunk", chunk.Type)
		}
	}
	return buf.Bytes(), nil
}
