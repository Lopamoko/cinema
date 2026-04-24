package playlist_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/cinema/content-gateway/internal/playlist"
)

func rewriteAll(t *testing.T, in string, rw playlist.URIRewriter) string {
	t.Helper()
	var out bytes.Buffer
	if err := playlist.Rewrite(strings.NewReader(in), &out, rw); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	return out.String()
}

func TestRewrite_MasterPlaylist_ReplacesVariantURIs(t *testing.T) {
	master := "#EXTM3U\n" +
		"#EXT-X-VERSION:6\n" +
		"#EXT-X-STREAM-INF:BANDWIDTH=896000,NAME=\"360p\"\n" +
		"360p/playlist.m3u8\n" +
		"#EXT-X-STREAM-INF:BANDWIDTH=2628000,NAME=\"720p\"\n" +
		"720p/playlist.m3u8\n"

	out := rewriteAll(t, master, func(uri string) string { return "REWRITTEN(" + uri + ")" })
	if !strings.Contains(out, "REWRITTEN(360p/playlist.m3u8)") {
		t.Fatalf("360p variant not rewritten: %s", out)
	}
	if !strings.Contains(out, "REWRITTEN(720p/playlist.m3u8)") {
		t.Fatalf("720p variant not rewritten: %s", out)
	}
	if !strings.Contains(out, "#EXT-X-STREAM-INF:BANDWIDTH=2628000,NAME=\"720p\"") {
		t.Fatalf("tag line should pass through untouched: %s", out)
	}
}

func TestRewrite_VariantPlaylist_ReplacesSegmentURIs(t *testing.T) {
	variant := "#EXTM3U\n" +
		"#EXT-X-VERSION:6\n" +
		"#EXT-X-TARGETDURATION:6\n" +
		"#EXTINF:6.000,\n" +
		"segment_00001.ts\n" +
		"#EXTINF:6.000,\n" +
		"segment_00002.ts\n" +
		"#EXT-X-ENDLIST\n"

	out := rewriteAll(t, variant, func(uri string) string {
		return "https://cdn.example/" + uri + "?t=abc"
	})
	if !strings.Contains(out, "https://cdn.example/segment_00001.ts?t=abc") {
		t.Fatalf("segment 1 not rewritten: %s", out)
	}
	if !strings.Contains(out, "https://cdn.example/segment_00002.ts?t=abc") {
		t.Fatalf("segment 2 not rewritten: %s", out)
	}
	if !strings.Contains(out, "#EXT-X-ENDLIST") {
		t.Fatalf("endlist tag lost: %s", out)
	}
}

func TestRewrite_PreservesBlankLines(t *testing.T) {
	in := "#EXTM3U\n\n#EXT-X-VERSION:6\n"
	out := rewriteAll(t, in, func(u string) string { return "X" })
	if out != "#EXTM3U\n\n#EXT-X-VERSION:6\n" {
		t.Fatalf("blank line changed: %q", out)
	}
}

func TestRewrite_RewritesURIAttributeOnKeyTag(t *testing.T) {
	// EXT-X-KEY's URI attribute points at a license/key file — also must
	// route through our gateway for access control.
	in := "#EXTM3U\n" +
		"#EXT-X-KEY:METHOD=AES-128,URI=\"keys/key.bin\",IV=0x00\n" +
		"segment.ts\n"
	calls := []string{}
	out := rewriteAll(t, in, func(u string) string {
		calls = append(calls, u)
		return "REWRITE(" + u + ")"
	})
	wantRewritten := []string{"keys/key.bin", "segment.ts"}
	for _, w := range wantRewritten {
		if !strings.Contains(out, "REWRITE("+w+")") {
			t.Fatalf("expected %q to be rewritten: %s", w, out)
		}
	}
	if len(calls) != 2 {
		t.Fatalf("expected 2 rewrite calls, got %d: %v", len(calls), calls)
	}
}

func TestRewrite_UntouchedForAbsoluteUrlsViaRewriter(t *testing.T) {
	// Identity rewriter leaves absolute URIs alone.
	in := "#EXTM3U\nhttps://other.example/segment.ts\n"
	out := rewriteAll(t, in, func(u string) string { return u })
	if !strings.Contains(out, "https://other.example/segment.ts") {
		t.Fatalf("absolute URI dropped: %s", out)
	}
}

func TestRewrite_HandlesCRLF(t *testing.T) {
	in := "#EXTM3U\r\nsegment.ts\r\n"
	out := rewriteAll(t, in, func(u string) string { return "X" })
	// bufio.Scanner strips CR; output uses \n. What matters is the segment
	// line got through the rewriter.
	if !strings.Contains(out, "X\n") {
		t.Fatalf("CRLF input not handled: %q", out)
	}
}
