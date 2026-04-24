// Package playlist rewrites HLS manifests so every URI they contain routes
// back through the gateway.
//
// The worker produces playlists whose relative URIs assume serving from
// the MinIO bucket root. We need every variant playlist and every segment
// fetch to come through content-gateway so that:
//
//  1. The session token gates every request (no hotlinking a segment URL
//     outside the gateway).
//  2. Access decisions survive CDN fronting without bespoke CDN config.
//  3. Theta or any other delivery backend can be swapped in without
//     re-uploading objects — only the rewrite targets change.
//
// The rewriter is deliberately small — plain string scanning over the
// line-oriented m3u8 format. Full parsers exist but bring heavy deps; we
// only rewrite URI lines (lines that are not blank and do not start with
// '#'), plus URI="..." attributes inside certain tags (EXT-X-KEY, EXT-X-MAP).
package playlist

import (
	"bufio"
	"bytes"
	"io"
	"strings"
)

// URIRewriter decides the replacement for each URI encountered. Returning
// the input unchanged is fine (leaves absolute URLs alone, for example).
type URIRewriter func(originalURI string) string

// Rewrite reads an m3u8 stream and writes a transformed version where
// every URI has been replaced. Works on both master and variant playlists.
func Rewrite(r io.Reader, w io.Writer, rewrite URIRewriter) error {
	scan := bufio.NewScanner(r)
	// HLS segments can sit on long lines when tags stack (rare but valid).
	// Bump the buffer ceiling so we don't silently truncate.
	scan.Buffer(make([]byte, 64*1024), 1024*1024)

	bw := bufio.NewWriter(w)
	defer bw.Flush()

	for scan.Scan() {
		line := scan.Text()
		out := rewriteLine(line, rewrite)
		if _, err := bw.WriteString(out); err != nil {
			return err
		}
		if err := bw.WriteByte('\n'); err != nil {
			return err
		}
	}
	return scan.Err()
}

// rewriteLine is the core substitution logic for one m3u8 line.
func rewriteLine(line string, rewrite URIRewriter) string {
	trimmed := strings.TrimSpace(line)

	if trimmed == "" {
		return line
	}

	// Tag lines with URI="..." attributes — the value inside the quotes is
	// itself a URI the player will fetch.
	if strings.HasPrefix(trimmed, "#EXT-X-KEY") ||
		strings.HasPrefix(trimmed, "#EXT-X-MAP") ||
		strings.HasPrefix(trimmed, "#EXT-X-SESSION-KEY") {
		return rewriteURIAttribute(line, rewrite)
	}

	// Any other tag line passes through untouched.
	if strings.HasPrefix(trimmed, "#") {
		return line
	}

	// Plain URI line (segment or variant pointer).
	return rewrite(trimmed)
}

// rewriteURIAttribute replaces URI="..." payloads on tags that carry them.
// Multiple URI= attributes on one tag are handled; other quoted attributes
// (NAME=, GROUP-ID=, ...) pass through unchanged.
func rewriteURIAttribute(line string, rewrite URIRewriter) string {
	var out bytes.Buffer
	rest := line
	for {
		idx := strings.Index(rest, `URI="`)
		if idx < 0 {
			out.WriteString(rest)
			break
		}
		out.WriteString(rest[:idx])
		out.WriteString(`URI="`)
		rest = rest[idx+len(`URI="`):]
		end := strings.IndexByte(rest, '"')
		if end < 0 {
			// Malformed — emit the rest verbatim and stop.
			out.WriteString(rest)
			break
		}
		original := rest[:end]
		out.WriteString(rewrite(original))
		out.WriteByte('"')
		rest = rest[end+1:]
	}
	return out.String()
}
