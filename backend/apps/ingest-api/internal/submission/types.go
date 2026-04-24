package submission

import (
	"time"

	"github.com/google/uuid"
)

type Status string

const (
	StatusPendingDownload Status = "pending_download"
	StatusDownloading     Status = "downloading"
	StatusProbing         Status = "probing"
	StatusInvalidMedia    Status = "invalid_media"
	StatusAwaitingReview  Status = "awaiting_review"
	StatusRejected        Status = "rejected"
	StatusApproved        Status = "approved"
	StatusPublishing      Status = "publishing"
	StatusPublished       Status = "published"
	StatusFailed          Status = "failed"
)

type Chain string

const (
	ChainEIP155  Chain = "eip155"
	ChainArweave Chain = "arweave"
)

// Submission mirrors a row of the submissions table joined with its wallet.
type Submission struct {
	ID             uuid.UUID
	WalletID       uuid.UUID
	WalletAddress  string
	WalletChain    Chain
	ArweaveTxID    string
	ContentSHA256  []byte
	Title          string
	Description    string
	Tags           []string
	Status         Status
	ErrorReason    *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
}

// CreateInput carries the validated data needed to persist a new submission.
type CreateInput struct {
	WalletChain   Chain
	WalletAddress string
	ArweaveTxID   string
	ContentSHA256 []byte
	Title         string
	Description   string
	Tags          []string
}

// Event is an append-only audit log record.
type Event struct {
	Type    string
	Payload map[string]any
}
