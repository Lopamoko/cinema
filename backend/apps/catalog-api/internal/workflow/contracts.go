package workflow

// Canonical identifiers for the catalog sync workflow + its schedule.
// Kept in this package (rather than a shared contracts module) because
// catalog-api is self-contained — nothing else in the repo needs to
// start or signal these flows.
const (
	TaskQueue           = "catalog-sync-v1"
	SyncWorkflowName    = "CatalogSyncWorkflow"
	SyncScheduleID      = "catalog-sync-daily"
)

// SyncAniListInput is the argument to the sync workflow. Empty defaults
// let the activities fall back to their configured values; operators
// override to force a bigger or smaller batch for ad-hoc runs.
type SyncAniListInput struct {
	MaxPages int `json:"maxPages,omitempty"`
}

type SyncReport struct {
	Pages        int `json:"pages"`
	TitlesUpsert int `json:"titlesUpsert"`
	IndexErrors  int `json:"indexErrors"`
}
