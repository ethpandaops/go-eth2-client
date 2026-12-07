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

package mock_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/mock"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// TestEPBSVersionHeze verifies that with EPBSVersion set to Heze every
// Gloas-onwards mock serves its data in the Heze field, readable through the
// accessors, and leaves the Gloas field empty.
func TestEPBSVersionHeze(t *testing.T) {
	ctx := context.Background()

	service, err := mock.New(ctx)
	require.NoError(t, err)

	service.EPBSVersion = spec.DataVersionHeze

	t.Run("ProposalWithPayload", func(t *testing.T) {
		includePayload := true

		response, err := service.EPBSProposal(ctx, &api.EPBSProposalOpts{
			Slot:           123,
			RandaoReveal:   phase0.BLSSignature{0x01, 0x02},
			IncludePayload: &includePayload,
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.NotNil(t, response.Data.HezeContents)
		require.Nil(t, response.Data.Heze)
		require.Nil(t, response.Data.Gloas)
		require.Nil(t, response.Data.GloasContents)

		slot, err := response.Data.Slot()
		require.NoError(t, err)
		require.Equal(t, phase0.Slot(123), slot)

		reveal, err := response.Data.RandaoReveal()
		require.NoError(t, err)
		require.Equal(t, phase0.BLSSignature{0x01, 0x02}, reveal)

		envelope, err := response.Data.ExecutionPayloadEnvelope()
		require.NoError(t, err)
		require.NotNil(t, envelope.Payload.BaseFeePerGas)

		bid, err := response.Data.SignedExecutionPayloadBid()
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, bid.Version)
		require.Len(t, bid.Heze.Message.InclusionListBits, 2)

		wantBodyRoot, err := response.Data.HezeContents.Block.Body.HashTreeRoot()
		require.NoError(t, err)
		bodyRoot, err := response.Data.BodyRoot()
		require.NoError(t, err)
		require.Equal(t, phase0.Root(wantBodyRoot), bodyRoot)

		marshaled, err := json.Marshal(response.Data.HezeContents)
		require.NoError(t, err)
		require.NotEmpty(t, marshaled)
	})

	t.Run("ProposalWithoutPayload", func(t *testing.T) {
		response, err := service.EPBSProposal(ctx, &api.EPBSProposalOpts{Slot: 123})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.NotNil(t, response.Data.Heze)
		require.Nil(t, response.Data.HezeContents)
		require.Nil(t, response.Data.Gloas)

		marshaled, err := json.Marshal(response.Data.Heze)
		require.NoError(t, err)
		require.NotEmpty(t, marshaled)
	})

	t.Run("ExecutionPayloadEnvelope", func(t *testing.T) {
		root := phase0.Root{0xaa}

		response, err := service.ExecutionPayloadEnvelope(ctx, &api.ExecutionPayloadEnvelopeOpts{
			Slot:            123,
			BeaconBlockRoot: root,
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Nil(t, response.Data.Gloas)

		got, err := response.Data.BeaconBlockRoot()
		require.NoError(t, err)
		require.Equal(t, root, got)
	})

	t.Run("SignedExecutionPayloadEnvelope", func(t *testing.T) {
		response, err := service.SignedExecutionPayloadEnvelope(ctx, &api.SignedExecutionPayloadEnvelopeOpts{Block: "head"})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Nil(t, response.Data.Gloas)
		require.NotNil(t, response.Data.Heze)
		require.False(t, response.Data.IsEmpty())
	})

	t.Run("AgnosticSignedExecutionPayloadEnvelope", func(t *testing.T) {
		response, err := service.AgnosticSignedExecutionPayloadEnvelope(ctx,
			&api.SignedExecutionPayloadEnvelopeOpts{Block: "head"})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Equal(t, spec.DataVersionHeze, response.Data.Message.Version)
		require.Equal(t, spec.DataVersionHeze, response.Data.Message.Payload.Version)
		require.Equal(t, spec.DataVersionHeze, response.Data.Message.ExecutionRequests.Version)
	})

	t.Run("PayloadAttestationData", func(t *testing.T) {
		response, err := service.PayloadAttestationData(ctx, &api.PayloadAttestationDataOpts{Slot: 123})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionHeze, response.Data.Version)
		require.Nil(t, response.Data.Gloas)

		slot, err := response.Data.Slot()
		require.NoError(t, err)
		require.Equal(t, phase0.Slot(123), slot)
	})

	t.Run("PayloadAttestationPool", func(t *testing.T) {
		slot := phase0.Slot(123)

		response, err := service.PayloadAttestationPool(ctx, &api.PayloadAttestationPoolOpts{Slot: &slot})
		require.NoError(t, err)
		require.NotEmpty(t, response.Data)

		for _, attestation := range response.Data {
			require.Equal(t, spec.DataVersionHeze, attestation.Version)
			require.Nil(t, attestation.Gloas)

			data, err := attestation.Data()
			require.NoError(t, err)
			require.Equal(t, slot, data.Slot)
		}
	})
}

// TestEPBSVersionUnsupported verifies that the mock refuses a fork that has no
// ePBS data rather than serving Gloas data under another fork's name.
func TestEPBSVersionUnsupported(t *testing.T) {
	ctx := context.Background()

	service, err := mock.New(ctx)
	require.NoError(t, err)

	service.EPBSVersion = spec.DataVersionFulu

	_, err = service.EPBSProposal(ctx, &api.EPBSProposalOpts{Slot: 123})
	require.ErrorContains(t, err, "mock does not serve ePBS data for version fulu")

	_, err = service.PayloadAttestationData(ctx, &api.PayloadAttestationDataOpts{Slot: 123})
	require.ErrorContains(t, err, "mock does not serve ePBS data for version fulu")
}
