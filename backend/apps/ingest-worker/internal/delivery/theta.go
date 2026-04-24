package delivery

import (
	"context"
	"errors"
)

// ThetaPublisher is a stub. Real Theta EdgeStore integration is deferred
// until we have production credentials (see ADR-0005). Until then the
// worker should be configured with Backend=minio; selecting Backend=theta
// surfaces this clearly at startup rather than silently doing nothing.
type ThetaPublisher struct{}

func NewThetaPublisher() *ThetaPublisher { return &ThetaPublisher{} }

func (ThetaPublisher) Backend() string { return "theta" }

func (ThetaPublisher) PublishFile(context.Context, string, string, string, ArtifactKind) (PublishedFile, error) {
	return PublishedFile{}, errors.New(
		"delivery.theta: not implemented yet — set DELIVERY_BACKEND=minio for now, " +
			"or plug in a real Theta EdgeStore client when credentials are provisioned")
}
