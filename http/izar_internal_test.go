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
	apiv1izar "github.com/ethpandaops/go-eth2-client/api/v1/izar"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestCreateUnversionedSingleAttestations(t *testing.T) {
	izarAttestation := &spec.VersionedSingleAttestation{
		Version: spec.DataVersionIzar,
		Izar:    &izar.SingleAttestation{Data: &phase0.AttestationData{}, Signature: izar.XMSSSignature{0x01}},
	}
	electraAttestation := &spec.VersionedSingleAttestation{
		Version: spec.DataVersionElectra,
		Electra: &electra.SingleAttestation{Data: &phase0.AttestationData{}},
	}

	unversioned, version, err := createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{izarAttestation})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionIzar, version)
	require.Equal(t, []any{izarAttestation.Izar}, unversioned)

	_, _, err = createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{izarAttestation, electraAttestation})
	require.ErrorIs(t, err, client.ErrInvalidOptions)

	_, _, err = createUnversionedSingleAttestations([]*spec.VersionedSingleAttestation{{Version: spec.DataVersionIzar}})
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
	izarPreferences := &spec.VersionedSignedProposerPreferences{
		Version: spec.DataVersionIzar,
		Izar:    &izar.SignedProposerPreferences{Message: &gloas.ProposerPreferences{}, Signature: izar.XMSSSignature{0x01}},
	}
	hezePreferences := &spec.VersionedSignedProposerPreferences{
		Version: spec.DataVersionHeze,
		Heze:    &gloas.SignedProposerPreferences{Message: &gloas.ProposerPreferences{}},
	}

	unversioned, version, err := createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{izarPreferences})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionIzar, version)

	encoded, err := unversioned.(interface{ MarshalSSZ() ([]byte, error) }).MarshalSSZ()
	require.NoError(t, err)

	expected, err := izarPreferences.Izar.MarshalSSZ()
	require.NoError(t, err)
	require.Equal(t, expected, encoded)

	_, version, err = createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{hezePreferences})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionHeze, version)

	_, _, err = createUnversionedProposerPreferences([]*spec.VersionedSignedProposerPreferences{izarPreferences, hezePreferences})
	require.ErrorIs(t, err, client.ErrInvalidOptions)

	_, version, err = createUnversionedProposerPreferences(nil)
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionGloas, version)
}

func TestEPBSProposalVersionFromSpec(t *testing.T) {
	specData := map[string]any{
		"SLOTS_PER_EPOCH": uint64(32),
		"HEZE_FORK_EPOCH": uint64(2),
		"IZAR_FORK_EPOCH": uint64(4),
		"PQ_FORK_EPOCH":   uint64(6),
	}

	require.Equal(t, spec.DataVersionGloas, epbsProposalVersionFromSpec(specData, 32))
	require.Equal(t, spec.DataVersionHeze, epbsProposalVersionFromSpec(specData, 64))
	require.Equal(t, spec.DataVersionIzar, epbsProposalVersionFromSpec(specData, 128))
	require.Equal(t, spec.DataVersionPQ, epbsProposalVersionFromSpec(specData, 192))

	// A devnet that upgrades Heze to PQ through Izar activates both at the same epoch.
	specData["PQ_FORK_EPOCH"] = uint64(4)
	require.Equal(t, spec.DataVersionPQ, epbsProposalVersionFromSpec(specData, 128))
}

func TestIzarEPBSProposalFromResponse(t *testing.T) {
	ctx := context.Background()
	s := &Service{}

	envelope := &izar.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(7)},
		ExecutionRequests: &izar.ExecutionRequests{},
		BuilderIndex:      12,
	}

	requestsRoot, err := envelope.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)

	block := &izar.BeaconBlock{
		Slot: 123,
		Body: &izar.BeaconBlockBody{
			SignedExecutionPayloadBid: &izar.SignedExecutionPayloadBid{
				Message: &gloas.ExecutionPayloadBid{
					BuilderIndex:          12,
					Slot:                  123,
					ExecutionRequestsRoot: requestsRoot,
				},
				Signature: izar.XMSSSignature{0x01},
			},
			ParentExecutionRequests: &izar.ExecutionRequests{},
		},
	}
	block.Body.VRFReveal[0] = [izar.VRFRootSize]byte{0x09}

	blockRoot, err := block.HashTreeRoot()
	require.NoError(t, err)

	envelope.BeaconBlockRoot = blockRoot

	t.Run("Block", func(t *testing.T) {
		body, err := block.MarshalSSZ()
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeSSZ,
			consensusVersion: spec.DataVersionIzar,
			body:             body,
			headers:          map[string]string{"Eth-Execution-Payload-Included": "false"},
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionIzar, response.Data.Version)
		require.NotNil(t, response.Data.Izar)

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
		require.Equal(t, spec.DataVersionIzar, signedBid.Version)

		includePayload := false
		opts := &api.EPBSProposalOpts{Slot: 123, VRFReveal: &block.Body.VRFReveal, IncludePayload: &includePayload}
		require.NoError(t, s.assertEPBSProposalMatchesRequest(response.Data, opts))

		opts.VRFReveal = &izar.VRFProof{}
		require.ErrorIs(t, s.assertEPBSProposalMatchesRequest(response.Data, opts), client.ErrInconsistentResult)
	})

	t.Run("Contents", func(t *testing.T) {
		contents, err := json.Marshal(&apiv1izar.BlockContents{
			Block:                    block,
			ExecutionPayloadEnvelope: envelope,
			KZGProofs:                []deneb.KZGProof{},
			Blobs:                    []deneb.Blob{},
		})
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeJSON,
			consensusVersion: spec.DataVersionIzar,
			body:             fmt.Appendf(nil, `{"version":"izar","execution_payload_included":true,"data":%s}`, contents),
			headers:          map[string]string{},
		})
		require.NoError(t, err)
		require.True(t, response.Data.ExecutionPayloadIncluded)
		require.NotNil(t, response.Data.IzarContents)

		got, err := response.Data.ExecutionPayloadEnvelope()
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionIzar, got.Version)

		gotRoot, err := got.BeaconBlockRoot()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(blockRoot), gotRoot)
	})
}

func TestEPBSProposalQueryVRFReveal(t *testing.T) {
	includePayload := true
	reveal := &izar.VRFProof{}
	reveal[0] = [izar.VRFRootSize]byte{0xab}

	query, err := epbsProposalQuery(&api.EPBSProposalOpts{Slot: 1, VRFReveal: reveal, IncludePayload: &includePayload})
	require.NoError(t, err)
	require.Contains(t, query, "randao_reveal=0xab")
	require.Len(t, query, len("randao_reveal=0x")+2*izar.VRFProofLength*izar.VRFRootSize+len("&graffiti=0x")+64+len("&include_payload=true"))
}
