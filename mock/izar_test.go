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
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

func TestEPBSVersionIzar(t *testing.T) {
	ctx := context.Background()

	service, err := mock.New(ctx)
	require.NoError(t, err)

	service.EPBSVersion = spec.DataVersionIzar

	vrfReveal := &izar.VRFProof{}
	vrfReveal[0][0] = 0x01

	for _, includePayload := range []bool{true, false} {
		response, err := service.EPBSProposal(ctx, &api.EPBSProposalOpts{
			Slot:           123,
			VRFReveal:      vrfReveal,
			IncludePayload: &includePayload,
		})
		require.NoError(t, err)
		require.Equal(t, spec.DataVersionIzar, response.Data.Version)
		require.Equal(t, includePayload, response.Data.IzarContents != nil)
		require.Equal(t, !includePayload, response.Data.Izar != nil)
		require.Nil(t, response.Data.Heze)
		require.Nil(t, response.Data.Gloas)

		slot, err := response.Data.Slot()
		require.NoError(t, err)
		require.Equal(t, phase0.Slot(123), slot)

		reveal, err := response.Data.VRFReveal()
		require.NoError(t, err)
		require.Equal(t, *vrfReveal, reveal)

		_, err = json.Marshal(response.Data)
		require.NoError(t, err)
	}

	envelope, err := service.ExecutionPayloadEnvelope(ctx, &api.ExecutionPayloadEnvelopeOpts{
		BeaconBlockRoot: phase0.Root{0x02},
	})
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionIzar, envelope.Data.Version)
	require.NotNil(t, envelope.Data.Izar)
	require.Equal(t, phase0.Root{0x02}, envelope.Data.Izar.BeaconBlockRoot)

	signedEnvelope, err := service.SignedExecutionPayloadEnvelope(ctx, &api.SignedExecutionPayloadEnvelopeOpts{})
	require.NoError(t, err)
	require.NotNil(t, signedEnvelope.Data.Izar)
	require.NotNil(t, signedEnvelope.Data.Izar.Message.Payload.BaseFeePerGas)

	attestationData, err := service.PayloadAttestationData(ctx, &api.PayloadAttestationDataOpts{Slot: 123})
	require.NoError(t, err)
	require.NotNil(t, attestationData.Data.Izar)

	_, err = service.PayloadAttestationPool(ctx, &api.PayloadAttestationPoolOpts{})
	require.ErrorContains(t, err, "not available for version izar")
}
