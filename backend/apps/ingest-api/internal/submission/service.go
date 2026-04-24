package submission

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"

	"github.com/cinema/contracts"
	"github.com/cinema/ingest-api/internal/arweave"
	"github.com/cinema/ingest-api/internal/auth"
	"github.com/cinema/ingest-api/internal/nonce"
)

// Domain-level errors. HTTP layer maps these to status codes.
var (
	ErrInvalidInput       = errors.New("submission: invalid input")
	ErrSignature          = errors.New("submission: signature verification failed")
	ErrNonce              = errors.New("submission: nonce invalid")
	ErrArweave            = errors.New("submission: arweave validation failed")
	ErrHashMismatch       = errors.New("submission: content hash does not match arweave tag")
	ErrResourceMismatch   = errors.New("submission: signed resources do not match request")
)

// Tag names we look for on the Arweave tx. These are set by the upload client
// at write time via Irys and pinned at submit time.
const (
	TagContentSHA256 = "Content-SHA256"
	TagContentType   = "Content-Type"
)

// Submitter orchestrates the submission creation flow.
type Submitter struct {
	repo            *Repo
	nonces          *nonce.Service
	siwe            *auth.Verifier
	arweave         *arweave.Client
	workflow        WorkflowStarter
	log             *zap.Logger
	deliveryBackend string
}

func NewSubmitter(
	repo *Repo,
	nonces *nonce.Service,
	siwe *auth.Verifier,
	ar *arweave.Client,
	workflow WorkflowStarter,
	log *zap.Logger,
	deliveryBackend string,
) *Submitter {
	if workflow == nil {
		workflow = NoopStarter{}
	}
	if log == nil {
		log = zap.NewNop()
	}
	if deliveryBackend == "" {
		deliveryBackend = "minio"
	}
	return &Submitter{
		repo: repo, nonces: nonces, siwe: siwe, arweave: ar,
		workflow: workflow, log: log, deliveryBackend: deliveryBackend,
	}
}

// CreateCommand bundles the signed submission payload.
type CreateCommand struct {
	WalletAddress string
	Signature     string
	SIWEMessage   string
	Nonce         string
	ArweaveTxID   string
	ContentSHA256 []byte
	Title         string
	Description   string
	Tags          []string
}

// Create validates the request end-to-end and persists it. Validation order:
//  1. Shape / normalization.
//  2. SIWE parse + signature + timestamp + domain.
//  3. Nonce consumption (atomic; binds the signature to this one submit).
//  4. Resource binding: the signed message must reference this Arweave tx and
//     content hash; otherwise the user could replay a signature for a
//     different submission.
//  5. Arweave probe: tx exists, confirmed, tag Content-SHA256 matches.
//  6. Persist.
//
// Steps 1-4 are free; 5 hits the network. If the user passes everything
// through 4 and then Arweave says "not yet confirmed", we return a retryable
// error so the client can backoff and try again later without re-signing.
func (s *Submitter) Create(ctx context.Context, cmd CreateCommand) (Submission, error) {
	if err := validateCreate(cmd); err != nil {
		return Submission{}, err
	}
	wallet := strings.ToLower(strings.TrimSpace(cmd.WalletAddress))

	msg, err := s.siwe.Verify(cmd.SIWEMessage, cmd.Signature, cmd.Nonce)
	if err != nil {
		return Submission{}, fmt.Errorf("%w: %v", ErrSignature, err)
	}
	if !strings.EqualFold(msg.Address, wallet) {
		return Submission{}, fmt.Errorf("%w: signer != declared wallet", ErrSignature)
	}

	if err := s.nonces.Consume(ctx, cmd.Nonce, wallet); err != nil {
		return Submission{}, fmt.Errorf("%w: %v", ErrNonce, err)
	}

	hashHex := hex.EncodeToString(cmd.ContentSHA256)
	if !msg.HasResource("arweave:"+cmd.ArweaveTxID) ||
		!msg.HasResource("sha256:"+hashHex) {
		return Submission{}, ErrResourceMismatch
	}

	info, err := s.arweave.FetchTx(ctx, cmd.ArweaveTxID)
	if err != nil {
		return Submission{}, fmt.Errorf("%w: %v", ErrArweave, err)
	}
	tagHashHex, ok := info.Tags[TagContentSHA256]
	if !ok {
		return Submission{}, fmt.Errorf("%w: %s tag missing on arweave tx", ErrArweave, TagContentSHA256)
	}
	if !strings.EqualFold(strings.TrimSpace(tagHashHex), hashHex) {
		return Submission{}, ErrHashMismatch
	}

	sub, err := s.repo.Create(ctx, CreateInput{
		WalletChain:   ChainEIP155,
		WalletAddress: wallet,
		ArweaveTxID:   cmd.ArweaveTxID,
		ContentSHA256: cmd.ContentSHA256,
		Title:         strings.TrimSpace(cmd.Title),
		Description:   strings.TrimSpace(cmd.Description),
		Tags:          normalizeTags(cmd.Tags),
	})
	var duplicate bool
	if err != nil {
		var dup *ErrDuplicate
		if errors.As(err, &dup) {
			sub = dup.Existing
			duplicate = true
		} else {
			return Submission{}, err
		}
	}

	// Kick off the ingest workflow. Workflow ID is deterministic per
	// submission, so a duplicate client retry (which reuses the same submission
	// id) re-sends a no-op request that Temporal recognizes as already-started.
	// Failures here are logged + recorded as an event, but do not fail the
	// client — the record exists, a reconciler can pick it up.
	wfErr := s.workflow.Start(ctx, contracts.IngestSubmissionInput{
		SubmissionID:    sub.ID.String(),
		ArweaveTxID:     sub.ArweaveTxID,
		DeliveryBackend: s.deliveryBackend,
	})
	if wfErr != nil {
		s.log.Warn("workflow start failed; submission persisted, will be picked up by reconciler",
			zap.String("submission_id", sub.ID.String()),
			zap.Error(wfErr),
		)
		// Best-effort audit. If this event write fails too, we swallow — the
		// reconciler's source of truth is still `status = pending_download`.
		if evErr := s.repo.RecordEvent(ctx, sub.ID, Event{
			Type:    "workflow.start_failed",
			Payload: map[string]any{"error": wfErr.Error()},
		}); evErr != nil {
			s.log.Warn("failed to record workflow.start_failed event",
				zap.String("submission_id", sub.ID.String()),
				zap.Error(evErr),
			)
		}
	} else if !duplicate {
		// Only record a started event when the submission itself is fresh.
		// Duplicates did not change DB state, so logging is enough.
		if evErr := s.repo.RecordEvent(ctx, sub.ID, Event{
			Type: "workflow.started",
			Payload: map[string]any{
				"workflow_id": contracts.WorkflowIDFor(sub.ID.String()),
				"task_queue":  contracts.IngestTaskQueue,
			},
		}); evErr != nil {
			s.log.Warn("failed to record workflow.started event",
				zap.String("submission_id", sub.ID.String()),
				zap.Error(evErr),
			)
		}
	}

	return sub, nil
}

func validateCreate(cmd CreateCommand) error {
	if !isEthAddress(cmd.WalletAddress) {
		return fmt.Errorf("%w: walletAddress", ErrInvalidInput)
	}
	if !strings.HasPrefix(cmd.Signature, "0x") || len(cmd.Signature) != 132 {
		return fmt.Errorf("%w: signature", ErrInvalidInput)
	}
	if cmd.SIWEMessage == "" {
		return fmt.Errorf("%w: siweMessage", ErrInvalidInput)
	}
	if cmd.Nonce == "" {
		return fmt.Errorf("%w: nonce", ErrInvalidInput)
	}
	if len(cmd.ContentSHA256) != 32 {
		return fmt.Errorf("%w: contentSha256 must be 32 bytes", ErrInvalidInput)
	}
	if strings.TrimSpace(cmd.Title) == "" {
		return fmt.Errorf("%w: title", ErrInvalidInput)
	}
	if len(cmd.Title) > 200 {
		return fmt.Errorf("%w: title too long", ErrInvalidInput)
	}
	if len(cmd.Description) > 10_000 {
		return fmt.Errorf("%w: description too long", ErrInvalidInput)
	}
	if len(cmd.Tags) > 20 {
		return fmt.Errorf("%w: too many tags", ErrInvalidInput)
	}
	for _, t := range cmd.Tags {
		if len(t) == 0 || len(t) > 40 {
			return fmt.Errorf("%w: tag length", ErrInvalidInput)
		}
	}
	if len(cmd.ArweaveTxID) != 43 {
		return fmt.Errorf("%w: arweaveTxId length", ErrInvalidInput)
	}
	_ = time.Time{} // keep stdlib import honest if future validation grows
	return nil
}

func normalizeTags(in []string) []string {
	out := make([]string, 0, len(in))
	seen := make(map[string]struct{}, len(in))
	for _, t := range in {
		t = strings.ToLower(strings.TrimSpace(t))
		if t == "" {
			continue
		}
		if _, ok := seen[t]; ok {
			continue
		}
		seen[t] = struct{}{}
		out = append(out, t)
	}
	return out
}

func isEthAddress(s string) bool {
	if len(s) != 42 || !strings.HasPrefix(s, "0x") {
		return false
	}
	for _, r := range s[2:] {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return false
		}
	}
	return true
}
