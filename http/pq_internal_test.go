// Copyright © 2026 Attestant Limited.
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package http

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/ethpandaops/go-eth2-client/api"
	apiv1pq "github.com/ethpandaops/go-eth2-client/api/v1/pq"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestCreateUnversionedSingleAttestations(t *testing.T) {
	pqAttestation := &spec.VersionedSingleAttestation{
		Version: spec.DataVersionPQ,
		PQ:      &pq.SingleAttestation{Data: &phase0.AttestationData{}, Signature: pq.XMSSSignature{0x01}},
	}
	electraAttestation := &spec.VersionedSingleAttestation{
		Version: spec.DataVersionElectra,
		Electra: &electra.SingleAttestation{Data: &phase0.AttestationData{}},
	}

	unversioned, version, err := createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{pqAttestation})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionPQ, version)
	require.Equal(t, []any{pqAttestation.PQ}, unversioned)

	_, _, err = createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{pqAttestation, electraAttestation})
	require.ErrorIs(t, err, client.ErrInvalidOptions)

	_, _, err = createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{{Version: spec.DataVersionPQ}})
	require.ErrorIs(t, err, client.ErrInvalidOptions)

	_, _, err = createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{nil})
	require.ErrorIs(t, err, client.ErrInvalidOptions)
}

func TestUnversionedAttestationsFromOptsNilAttestation(t *testing.T) {
	s := &Service{}

	_, _, err := s.unversionedAttestationsFromOpts(&api.SubmitAttestationsOpts{
		Attestations: []*spec.VersionedAttestation{nil},
	})
	require.ErrorIs(t, err, client.ErrInvalidOptions)
}

func TestCreateUnversionedProposerPreferences(t *testing.T) {
	pqPreferences := &spec.VersionedSignedProposerPreferences{
		Version: spec.DataVersionPQ,
		PQ:      &pq.SignedProposerPreferences{Message: &gloas.ProposerPreferences{}, Signature: pq.XMSSSignature{0x01}},
	}
	hezePreferences := &spec.VersionedSignedProposerPreferences{
		Version: spec.DataVersionHeze,
		Heze:    &gloas.SignedProposerPreferences{Message: &gloas.ProposerPreferences{}},
	}

	unversioned, version, err := createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{pqPreferences})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionPQ, version)

	encoded, err := unversioned.(interface{ MarshalSSZ() ([]byte, error) }).MarshalSSZ()
	require.NoError(t, err)

	expected, err := pqPreferences.PQ.MarshalSSZ()
	require.NoError(t, err)
	require.Equal(t, expected, encoded)

	_, version, err = createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{hezePreferences})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionHeze, version)

	_, _, err = createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{pqPreferences, hezePreferences})
	require.ErrorIs(t, err, client.ErrInvalidOptions)

	_, version, err = createUnversionedProposerPreferences(nil)
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionGloas, version)
}

func TestEPBSProposalVersionFromSpec(t *testing.T) {
	specData := map[string]any{
		"SLOTS_PER_EPOCH": uint64(32),
		"HEZE_FORK_EPOCH": uint64(2),
		"PQ_FORK_EPOCH":   uint64(4),
	}

	require.Equal(t, spec.DataVersionGloas, epbsProposalVersionFromSpec(specData, 32))
	require.Equal(t, spec.DataVersionHeze, epbsProposalVersionFromSpec(specData, 64))
	require.Equal(t, spec.DataVersionPQ, epbsProposalVersionFromSpec(specData, 128))
}

func TestPQEPBSProposalFromResponse(t *testing.T) {
	ctx := context.Background()
	s := &Service{}

	envelope := &pq.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(7)},
		ExecutionRequests: &pq.ExecutionRequests{},
		BuilderIndex:      12,
	}

	requestsRoot, err := envelope.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)

	block := &pq.BeaconBlock{
		Slot: 123,
		Body: &pq.BeaconBlockBody{
			ETH1Data: &phase0.ETH1Data{BlockHash: make([]byte, 32)},
			SignedExecutionPayloadBid: &pq.SignedExecutionPayloadBid{
				Message: &gloas.ExecutionPayloadBid{
					BuilderIndex:          12,
					Slot:                  123,
					ExecutionRequestsRoot: requestsRoot,
				},
				Signature: pq.XMSSSignature{0x01},
			},
			ParentExecutionRequests: &pq.ExecutionRequests{},
		},
	}
	block.Body.VRFReveal[0] = phase0.Root{0x09}

	blockRoot, err := block.HashTreeRoot()
	require.NoError(t, err)

	envelope.BeaconBlockRoot = blockRoot

	t.Run("Block", func(t *testing.T) {
		body, err := block.MarshalSSZ()
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeSSZ,
			consensusVersion: spec.DataVersionPQ,
			body:             body,
			headers:          map[string]string{"Eth-Execution-Payload-Included": "false"},
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionPQ, response.Data.Version)
		require.NotNil(t, response.Data.PQ)

		root, err := response.Data.Root()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(blockRoot), root)

		reveal, err := response.Data.VRFReveal()
		require.NoError(t, err)
		require.Equal(t, block.Body.VRFReveal, reveal)

		_, err = response.Data.RandaoReveal()
		require.Error(t, err)

		signedBid, err := response.Data.SignedExecutionPayloadBid()
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionPQ, signedBid.Version)

		includePayload := false
		opts := &api.EPBSProposalOpts{Slot: 123, VRFReveal: &block.Body.VRFReveal, IncludePayload: &includePayload}
		require.NoError(t, s.assertEPBSProposalMatchesRequest(response.Data, opts))

		opts.VRFReveal = &pq.VRFProof{}
		require.ErrorIs(t, s.assertEPBSProposalMatchesRequest(response.Data, opts), client.ErrInconsistentResult)
	})

	t.Run("Contents", func(t *testing.T) {
		contents, err := json.Marshal(&apiv1pq.BlockContents{
			Block:                    block,
			ExecutionPayloadEnvelope: envelope,
			KZGProofs:                []deneb.KZGProof{},
			Blobs:                    []deneb.Blob{},
		})
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeJSON,
			consensusVersion: spec.DataVersionPQ,
			body:             fmt.Appendf(nil, `{"version":"pq","execution_payload_included":true,"data":%s}`, contents),
			headers:          map[string]string{},
		})
		require.NoError(t, err)
		require.True(t, response.Data.ExecutionPayloadIncluded)
		require.NotNil(t, response.Data.PQContents)

		got, err := response.Data.ExecutionPayloadEnvelope()
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionPQ, got.Version)

		gotRoot, err := got.BeaconBlockRoot()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(blockRoot), gotRoot)
	})
}

func TestEPBSProposalQueryVRFReveal(t *testing.T) {
	includePayload := true
	reveal := &pq.VRFProof{}
	reveal[0] = phase0.Root{0xab}

	query, err := epbsProposalQuery(&api.EPBSProposalOpts{Slot: 1, VRFReveal: reveal, IncludePayload: &includePayload})
	require.NoError(t, err)
	require.Contains(t, query, "randao_reveal=0xab")
	require.Len(t, query, len("randao_reveal=0x")+2*pq.VRFProofLength*32+len("&graffiti=0x")+64+len("&include_payload=true"))
}
