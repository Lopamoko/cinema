package submission

import (
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/cinema/ingest-api/internal/arweave"
	"github.com/cinema/ingest-api/internal/auth"
	"github.com/cinema/ingest-api/internal/nonce"
	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

// Handler exposes the HTTP surface for nonce and submission endpoints.
type Handler struct {
	nonces     *nonce.Service
	submitter  *Submitter
	repo       *Repo
}

func NewHandler(nonces *nonce.Service, submitter *Submitter, repo *Repo) *Handler {
	return &Handler{nonces: nonces, submitter: submitter, repo: repo}
}

// Mount registers routes on the given chi router under the current prefix.
func (h *Handler) Mount(r chi.Router) {
	r.Post("/nonce", h.issueNonce)
	r.Post("/", h.createSubmission)
	r.Get("/{id}", h.getSubmission)
}

type nonceRequest struct {
	WalletAddress string `json:"walletAddress"`
}

type nonceResponse struct {
	Nonce     string    `json:"nonce"`
	ExpiresAt time.Time `json:"expiresAt"`
}

func (h *Handler) issueNonce(w http.ResponseWriter, r *http.Request) {
	var req nonceRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}
	if req.WalletAddress == "" {
		writeError(w, http.StatusBadRequest, "invalid_input", "walletAddress required")
		return
	}

	issued, err := h.nonces.Issue(r.Context(), req.WalletAddress)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "failed to issue nonce")
		return
	}
	writeJSON(w, http.StatusOK, nonceResponse{
		Nonce:     issued.Nonce,
		ExpiresAt: issued.ExpiresAt.UTC(),
	})
}

type createRequest struct {
	WalletAddress    string   `json:"walletAddress"`
	Signature        string   `json:"signature"`
	SIWEMessage      string   `json:"siweMessage"`
	Nonce            string   `json:"nonce"`
	ArweaveTxID      string   `json:"arweaveTxId"`
	ContentSHA256Hex string   `json:"contentSha256"`
	Title            string   `json:"title"`
	Description      string   `json:"description"`
	Tags             []string `json:"tags"`
}

type submissionResponse struct {
	ID            uuid.UUID `json:"id"`
	Status        Status    `json:"status"`
	WalletAddress string    `json:"walletAddress"`
	WalletChain   Chain     `json:"walletChain"`
	ArweaveTxID   string    `json:"arweaveTxId"`
	ContentSHA256 string    `json:"contentSha256"`
	Title         string    `json:"title"`
	Description   string    `json:"description"`
	Tags          []string  `json:"tags"`
	CreatedAt     time.Time `json:"createdAt"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

func toResponse(s Submission) submissionResponse {
	return submissionResponse{
		ID:            s.ID,
		Status:        s.Status,
		WalletAddress: s.WalletAddress,
		WalletChain:   s.WalletChain,
		ArweaveTxID:   s.ArweaveTxID,
		ContentSHA256: hex.EncodeToString(s.ContentSHA256),
		Title:         s.Title,
		Description:   s.Description,
		Tags:          s.Tags,
		CreatedAt:     s.CreatedAt.UTC(),
		UpdatedAt:     s.UpdatedAt.UTC(),
	}
}

func (h *Handler) createSubmission(w http.ResponseWriter, r *http.Request) {
	var req createRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json", err.Error())
		return
	}

	hashBytes, err := hex.DecodeString(strings.TrimPrefix(req.ContentSHA256Hex, "0x"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "contentSha256 must be hex")
		return
	}

	sub, err := h.submitter.Create(r.Context(), CreateCommand{
		WalletAddress: req.WalletAddress,
		Signature:     req.Signature,
		SIWEMessage:   req.SIWEMessage,
		Nonce:         req.Nonce,
		ArweaveTxID:   req.ArweaveTxID,
		ContentSHA256: hashBytes,
		Title:         req.Title,
		Description:   req.Description,
		Tags:          req.Tags,
	})
	if err != nil {
		mapSubmitError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, toResponse(sub))
}

func (h *Handler) getSubmission(w http.ResponseWriter, r *http.Request) {
	raw := chi.URLParam(r, "id")
	id, err := uuid.Parse(raw)
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid_input", "id must be uuid")
		return
	}
	sub, err := h.repo.Get(r.Context(), id)
	if errors.Is(err, ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "submission not found")
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal", "lookup failed")
		return
	}
	writeJSON(w, http.StatusOK, toResponse(sub))
}

func mapSubmitError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrInvalidInput):
		writeError(w, http.StatusBadRequest, "invalid_input", err.Error())
	case errors.Is(err, ErrSignature):
		writeError(w, http.StatusUnauthorized, "invalid_signature", err.Error())
	case errors.Is(err, ErrNonce):
		writeError(w, http.StatusUnauthorized, "invalid_nonce", err.Error())
	case errors.Is(err, ErrResourceMismatch):
		writeError(w, http.StatusBadRequest, "resource_mismatch", err.Error())
	case errors.Is(err, ErrHashMismatch):
		writeError(w, http.StatusBadRequest, "hash_mismatch", err.Error())
	case errors.Is(err, ErrArweave):
		// Distinguish "not confirmed yet" as retryable (409) from other gateway errors.
		switch {
		case errors.Is(err, arweave.ErrUnconfirmed):
			w.Header().Set("Retry-After", "15")
			writeError(w, http.StatusConflict, "arweave_unconfirmed", err.Error())
		case errors.Is(err, arweave.ErrNotFound):
			writeError(w, http.StatusNotFound, "arweave_tx_not_found", err.Error())
		default:
			writeError(w, http.StatusBadGateway, "arweave_error", err.Error())
		}
	default:
		writeError(w, http.StatusInternalServerError, "internal", "submission failed")
	}
	_ = auth.ErrBadSignature // keep import resolved when mapping grows
}

func decodeJSON(r *http.Request, out any) error {
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(out)
}

type errorBody struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}

func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, errorBody{Error: code, Message: message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
