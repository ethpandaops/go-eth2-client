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
	apiv1heze "github.com/ethpandaops/go-eth2-client/api/v1/heze"
	"github.com/ethpandaops/go-eth2-client/mock"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// hezeBlockJSON returns the JSON of a Heze beacon block for the given slot.
func hezeBlockJSON(t *testing.T, slot phase0.Slot) []byte {
	t.Helper()

	service, err := mock.New(context.Background())
	require.NoError(t, err)

	includePayload := false
	response, err := service.EPBSProposal(context.Background(), &api.EPBSProposalOpts{
		Slot:           slot,
		IncludePayload: &includePayload,
	})
	require.NoError(t, err)

	data, err := json.Marshal(response.Data.Gloas)
	require.NoError(t, err)

	block := make(map[string]any)
	require.NoError(t, json.Unmarshal(data, &block))

	body, ok := block["body"].(map[string]any)
	require.True(t, ok)
	delete(body, "eth1_data")
	delete(body, "deposits")

	parentReqs, ok := body["parent_execution_requests"].(map[string]any)
	require.True(t, ok)
	parentReqs["validator_pq_registrations"] = []any{}
	parentReqs["builder_pq_registrations"] = []any{}
	parentReqs["sweep_thresholds"] = []any{}

	data, err = json.Marshal(block)
	require.NoError(t, err)

	return data
}

func validHezeExecutionPayloadEnvelope() *heze.ExecutionPayloadEnvelope {
	base := validExecutionPayloadEnvelope()

	return &heze.ExecutionPayloadEnvelope{
		Payload: base.Payload,
		ExecutionRequests: &heze.ExecutionRequests{
			Deposits:                 base.ExecutionRequests.Deposits,
			Withdrawals:              base.ExecutionRequests.Withdrawals,
			Consolidations:           base.ExecutionRequests.Consolidations,
			BuilderDeposits:          base.ExecutionRequests.BuilderDeposits,
			BuilderExits:             base.ExecutionRequests.BuilderExits,
			ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{},
			BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{},
			SweepThresholds:          []*heze.SetSweepThresholdRequest{},
		},
		BuilderIndex:          base.BuilderIndex,
		BeaconBlockRoot:       base.BeaconBlockRoot,
		ParentBeaconBlockRoot: base.ParentBeaconBlockRoot,
	}
}

func TestHezeEnvelopeFromResponse(t *testing.T) {
	ctx := context.Background()
	s := &Service{}

	envelope := validHezeExecutionPayloadEnvelope()
	envelopeJSON, err := json.Marshal(envelope)
	require.NoError(t, err)
	envelopeSSZ, err := envelope.MarshalSSZ()
	require.NoError(t, err)

	tests := []struct {
		name        string
		contentType ContentType
		body        []byte
	}{
		{name: "JSON", contentType: ContentTypeJSON, body: fmt.Appendf(nil, `{"version":"heze","data":%s}`, envelopeJSON)},
		{name: "SSZ", contentType: ContentTypeSSZ, body: envelopeSSZ},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response, err := s.executionPayloadEnvelopeFromResponse(ctx, &httpResponse{
				statusCode:       http.StatusOK,
				contentType:      test.contentType,
				consensusVersion: spec.DataVersionHeze,
				body:             test.body,
				headers:          map[string]string{},
			})
			require.NoError(t, err)
			require.Equal(t, spec.DataVersionHeze, response.Data.Version)
			require.Nil(t, response.Data.Gloas)
			require.NotNil(t, response.Data.Heze)

			builderIndex, err := response.Data.BuilderIndex()
			require.NoError(t, err)
			require.Equal(t, gloas.BuilderIndex(12), builderIndex)
		})
	}
}

func TestHezePayloadAttestationsFromResponse(t *testing.T) {
	t.Run("Pool", func(t *testing.T) {
		response, err := payloadAttestationPoolFromResponse(&httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeJSON,
			consensusVersion: spec.DataVersionHeze,
			body:             []byte(`{"version":"heze","data":[` + poolAttestationJSON(60300) + `]}`),
			headers:          map[string]string{},
		})
		require.NoError(t, err)
		require.Len(t, response.Data, 1)
		require.Equal(t, spec.DataVersionHeze, response.Data[0].Version)
		require.Nil(t, response.Data[0].Gloas)

		data, err := response.Data[0].Data()
		require.NoError(t, err)
		require.Equal(t, phase0.Slot(60300), data.Slot)
	})

	t.Run("Data", func(t *testing.T) {
		datum := &gloas.PayloadAttestationData{Slot: 60300, PayloadPresent: true}
		body, err := datum.MarshalSSZ()
		require.NoError(t, err)

		response, err := payloadAttestationDataFromResponse(&httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeSSZ,
			consensusVersion: spec.DataVersionHeze,
			body:             body,
			headers:          map[string]string{},
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Nil(t, response.Data.Gloas)
		require.Equal(t, datum, response.Data.Heze)
	})

	t.Run("Messages", func(t *testing.T) {
		message := &gloas.PayloadAttestationMessage{ValidatorIndex: 8, Data: &gloas.PayloadAttestationData{Slot: 1}}

		unversioned, version, err := createUnversionedPayloadAttestationMessages(
			[]*spec.VersionedPayloadAttestationMessage{{Version: spec.DataVersionHeze, Heze: message}})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, version)
		require.Equal(t, []any{message}, unversioned)

		_, _, err = createUnversionedPayloadAttestationMessages(
			[]*spec.VersionedPayloadAttestationMessage{{Version: spec.DataVersionHeze, Gloas: message}})
		require.ErrorContains(t, err, "no heze payload attestation message supplied")
	})
}

func TestHezeEPBSProposalFromResponse(t *testing.T) {
	ctx := context.Background()
	s := &Service{}

	blockJSON := hezeBlockJSON(t, 123)
	block := &heze.BeaconBlock{}
	require.NoError(t, json.Unmarshal(blockJSON, block))

	blockRoot, err := block.HashTreeRoot()
	require.NoError(t, err)

	bid := block.Body.SignedExecutionPayloadBid.Message
	envelope := validHezeExecutionPayloadEnvelope()
	envelope.BeaconBlockRoot = blockRoot
	envelope.BuilderIndex = bid.BuilderIndex
	envelope.Payload.BlockHash = bid.BlockHash
	envelope.ParentBeaconBlockRoot = bid.ParentBlockRoot

	requestsRoot, err := envelope.ExecutionRequests.HashTreeRoot()
	require.NoError(t, err)
	bid.ExecutionRequestsRoot = requestsRoot

	blockRoot, err = block.HashTreeRoot()
	require.NoError(t, err)
	envelope.BeaconBlockRoot = blockRoot

	t.Run("Block", func(t *testing.T) {
		body, err := block.MarshalSSZ()
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeSSZ,
			consensusVersion: spec.DataVersionHeze,
			body:             body,
			headers:          map[string]string{"Eth-Execution-Payload-Included": "false"},
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Nil(t, response.Data.Gloas)
		require.NotNil(t, response.Data.Heze)

		slot, err := response.Data.Slot()
		require.NoError(t, err)
		require.Equal(t, phase0.Slot(123), slot)

		root, err := response.Data.Root()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(blockRoot), root)

		signedBid, err := response.Data.SignedExecutionPayloadBid()
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, signedBid.Version)
		require.NotNil(t, signedBid.Heze)
		require.Equal(t, phase0.Slot(123), signedBid.Heze.Message.Slot)
	})

	t.Run("Contents", func(t *testing.T) {
		contents, err := json.Marshal(&apiv1heze.BlockContents{
			Block:                    block,
			ExecutionPayloadEnvelope: envelope,
			KZGProofs:                []deneb.KZGProof{},
			Blobs:                    []deneb.Blob{},
		})
		require.NoError(t, err)

		response, err := s.epbsProposalFromResponse(ctx, &httpResponse{
			statusCode:       http.StatusOK,
			contentType:      ContentTypeJSON,
			consensusVersion: spec.DataVersionHeze,
			body:             fmt.Appendf(nil, `{"version":"heze","execution_payload_included":true,"data":%s}`, contents),
			headers:          map[string]string{},
		})
		require.NoError(t, err)
		require.True(t, response.Data.ExecutionPayloadIncluded)
		require.Nil(t, response.Data.GloasContents)
		require.NotNil(t, response.Data.HezeContents)

		got, err := response.Data.ExecutionPayloadEnvelope()
		require.NoError(t, err)
		gotRoot, err := got.BeaconBlockRoot()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(blockRoot), gotRoot)
	})
}
