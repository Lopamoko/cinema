// Package ladder decides which HLS renditions to produce for a given source.
//
// The cinema product never upscales — a 720p master does not get a fake 1080p
// rendition. Doing so inflates storage cost, makes the player pick a lower
// quality that looks identical, and is a well-known anti-pattern in adaptive
// streaming. Instead we produce only renditions at or below the source
// resolution plus a 360p floor for bandwidth-constrained clients.
package ladder

// Rendition describes one target quality level we produce for a master.
//
// Heights are canonical — widths are derived from the source aspect ratio at
// transcode time (ffmpeg `scale=-2:H`) which avoids letterboxing/pillarboxing
// on non-16:9 content.
type Rendition struct {
	// Label is a short machine-friendly name used in storage keys and
	// HLS variant URIs ("360p", "720p", ...).
	Label string
	// Height in pixels.
	Height int
	// VideoBitrate target, in bits per second. Chosen for visual parity
	// with typical OTT encodes.
	VideoBitrate int
	// AudioBitrate in bits per second.
	AudioBitrate int
	// MaxRate and BufSize follow the h.264 two-pass / HLS conventions:
	// MaxRate ≈ 1.07 × VideoBitrate, BufSize ≈ 2 × MaxRate.
	MaxRate int
	BufSize int
}

// Canonical renditions. Kept in ascending order so the master playlist is
// sorted sensibly for players that prefer low-to-high variants.
var (
	R360p = Rendition{
		Label: "360p", Height: 360,
		VideoBitrate: 800_000, AudioBitrate: 96_000,
		MaxRate: 856_000, BufSize: 1_712_000,
	}
	R720p = Rendition{
		Label: "720p", Height: 720,
		VideoBitrate: 2_500_000, AudioBitrate: 128_000,
		MaxRate: 2_675_000, BufSize: 5_350_000,
	}
	R1080p = Rendition{
		Label: "1080p", Height: 1080,
		VideoBitrate: 5_000_000, AudioBitrate: 160_000,
		MaxRate: 5_350_000, BufSize: 10_700_000,
	}
	R2160p = Rendition{
		Label: "2160p", Height: 2160,
		VideoBitrate: 18_000_000, AudioBitrate: 192_000,
		MaxRate: 19_260_000, BufSize: 38_520_000,
	}
)

// Compute returns the set of renditions to produce for a master of the given
// source height. The lowest-quality rung (360p) is always included as a
// bandwidth floor, even for sources shorter than 360 pixels (rare but
// possible for stylized verticals); in that case we clamp to the source
// height to avoid upscaling.
//
// Example:
//
//	Compute(1080) → [360p, 720p, 1080p]
//	Compute(2160) → [360p, 720p, 1080p, 2160p]
//	Compute(540)  → [360p]  (540 is between 360 and 720; we only ship one rung)
//	Compute(240)  → [240p-custom]  (source smaller than 360 — clamp)
func Compute(sourceHeight int) []Rendition {
	if sourceHeight <= 0 {
		return nil
	}

	if sourceHeight < R360p.Height {
		clamped := R360p
		clamped.Label = "source"
		clamped.Height = sourceHeight
		return []Rendition{clamped}
	}

	candidates := []Rendition{R360p, R720p, R1080p, R2160p}
	out := make([]Rendition, 0, len(candidates))
	for _, r := range candidates {
		if r.Height <= sourceHeight {
			out = append(out, r)
		}
	}
	return out
}
