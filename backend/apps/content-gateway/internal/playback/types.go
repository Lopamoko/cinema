package playback

// PlayableSubmission is the minimum the gateway needs to serve HLS for a
// submission: id, status (for the entitlement check), and the artifact
// pointers that tell us where bytes live.
type PlayableSubmission struct {
	ID     string
	Status string
	Master ArtifactRef
	// Renditions are keyed by label ("360p", "720p", ...). The workflow
	// produces one artifact per rung; entries here mirror that.
	Renditions map[string]ArtifactRef
}

// ArtifactRef is a bucket+key tuple. storage_backend would diverge this
// for Theta support; Phase 4a only handles minio.
type ArtifactRef struct {
	Backend string
	Bucket  string
	Key     string
}
