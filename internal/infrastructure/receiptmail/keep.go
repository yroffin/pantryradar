package receiptmail

import (
	"bytes"
	"io"
	"mime"
	"mime/multipart"
	"net/mail"
	"strings"
)

// isReceipt tells whether a file, still encoded, is the receipt.
type isReceipt func(name string, encoded []byte) bool

func nothing(string, []byte) bool { return false }

// only recognises the file with this content.
func only(content []byte) isReceipt {
	return func(_ string, encoded []byte) bool {
		file, err := attachment{encoding: "base64", raw: encoded}.content()
		return err == nil && bytes.Equal(file, content)
	}
}

// stored returns the mail as kept to debug the reader: its headers, its texts and the
// receipt. Any other attachment keeps its headers but loses its content: the card slip holds
// payment data, and a new name must not let it in.
func stored(raw []byte, wanted isReceipt) []byte {
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	// The headers stay as received: they hold the verdict of Gmail on the sender.
	header := raw[:len(raw)-bodySize(raw)]
	body, err := io.ReadAll(msg.Body)
	if err != nil {
		return nil
	}
	return append(bytes.Clone(header), keep(msg.Header.Get("Content-Type"), "", body, wanted)...)
}

// bodySize is the number of bytes after the first empty line.
func bodySize(raw []byte) int {
	for i := 0; i < len(raw); {
		end := bytes.IndexByte(raw[i:], '\n')
		if end < 0 {
			return 0
		}
		line := raw[i : i+end]
		i += end + 1
		if len(bytes.TrimRight(line, "\r")) == 0 {
			return len(raw) - i
		}
	}
	return 0
}

// keep returns what may be stored of a part. A malformed mail keeps the parts read before
// the defect.
func keep(contentType, fileName string, body []byte, wanted isReceipt) []byte {
	media, params, err := mime.ParseMediaType(contentType)
	if contentType == "" {
		media, err = "text/plain", nil
	}
	if fileName == "" {
		fileName = params["name"]
	}
	switch {
	case err != nil:
		return nil
	case strings.HasPrefix(media, "multipart/"):
		return keepParts(params["boundary"], body, wanted)
	case fileName == "" && strings.HasPrefix(media, "text/"), wanted(fileName, body):
		return body
	}
	return nil
}

func keepParts(boundary string, body []byte, wanted isReceipt) []byte {
	var out bytes.Buffer
	writer := multipart.NewWriter(&out)
	if err := writer.SetBoundary(boundary); err != nil {
		return nil
	}
	parts := multipart.NewReader(bytes.NewReader(body), boundary)
	for {
		part, err := parts.NextRawPart()
		if err != nil {
			break
		}
		content, err := io.ReadAll(part)
		if err != nil {
			break
		}
		target, err := writer.CreatePart(part.Header)
		if err != nil {
			break
		}
		// A bytes.Buffer never fails.
		_, _ = target.Write(keep(part.Header.Get("Content-Type"), part.FileName(), content, wanted))
	}
	_ = writer.Close()
	return out.Bytes()
}
