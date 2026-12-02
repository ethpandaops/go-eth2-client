package spec_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

func TestVersionedSignedExecutionPayloadEnvelopeHeze(t *testing.T) {
	payload := &gloas.ExecutionPayload{BlockNumber: 42}
	requests := &gloas.ExecutionRequests{}
	root := phase0.Root{0x01}
	claims := []*heze.OmissionClaim{{TransactionHash: phase0.Hash32{0x02}, EvaluationIndex: 3}}

	envelope := &spec.VersionedSignedExecutionPayloadEnvelope{
		Version: spec.DataVersionHeze,
		Heze: &heze.SignedExecutionPayloadEnvelope{
			Message: &heze.ExecutionPayloadEnvelope{
				Payload:           payload,
				ExecutionRequests: requests,
				BuilderIndex:      7,
				BeaconBlockRoot:   root,
				OmissionClaims:    claims,
			},
		},
	}
	require.False(t, envelope.IsEmpty())

	message, err := envelope.Message()
	require.NoError(t, err)
	require.Equal(t, payload, message.Payload)
	require.Equal(t, gloas.BuilderIndex(7), message.BuilderIndex)

	gotClaims, err := envelope.OmissionClaims()
	require.NoError(t, err)
	require.Equal(t, claims, gotClaims)

	gotPayload, err := envelope.Payload()
	require.NoError(t, err)
	require.Equal(t, payload, gotPayload)

	gotRequests, err := envelope.ExecutionRequests()
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionHeze, gotRequests.Version)
	require.Equal(t, requests, gotRequests.Heze)

	builderIndex, err := envelope.BuilderIndex()
	require.NoError(t, err)
	require.Equal(t, gloas.BuilderIndex(7), builderIndex)

	blockRoot, err := envelope.BeaconBlockRoot()
	require.NoError(t, err)
	require.Equal(t, root, blockRoot)

	unsigned := &spec.VersionedExecutionPayloadEnvelope{
		Version: spec.DataVersionHeze,
		Heze:    envelope.Heze.Message,
	}

	gotPayload, err = unsigned.Payload()
	require.NoError(t, err)
	require.Equal(t, payload, gotPayload)

	gotRequests, err = unsigned.ExecutionRequests()
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionHeze, gotRequests.Version)
	require.Equal(t, requests, gotRequests.Heze)

	gotClaims, err = unsigned.OmissionClaims()
	require.NoError(t, err)
	require.Equal(t, claims, gotClaims)

	_, err = (&spec.VersionedExecutionPayloadEnvelope{Version: spec.DataVersionGloas, Gloas: &gloas.ExecutionPayloadEnvelope{}}).OmissionClaims()
	require.Error(t, err)
}
