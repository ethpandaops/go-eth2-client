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

package heze_test

import (
	"encoding/json"
	"testing"

	apiv1heze "github.com/ethpandaops/go-eth2-client/api/v1/heze"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestSignedExecutionPayloadEnvelopeContentsRoundTrip(t *testing.T) {
	contents := &apiv1heze.SignedExecutionPayloadEnvelopeContents{
		SignedExecutionPayloadEnvelope: &heze.SignedExecutionPayloadEnvelope{
			Message: &heze.ExecutionPayloadEnvelope{
				Payload: &gloas.ExecutionPayload{
					BaseFeePerGas:   uint256.NewInt(7),
					ExtraData:       []byte{0x01},
					Transactions:    []bellatrix.Transaction{{0x02}},
					Withdrawals:     []*capella.Withdrawal{},
					BlockAccessList: gloas.BlockAccessList{0x03},
					SlotNumber:      12,
				},
				ExecutionRequests: &heze.ExecutionRequests{
					Deposits:        []*electra.DepositRequest{},
					Withdrawals:     []*electra.WithdrawalRequest{},
					Consolidations:  []*electra.ConsolidationRequest{},
					BuilderDeposits: []*gloas.BuilderDepositRequest{},
					BuilderExits:    []*gloas.BuilderExitRequest{},
					ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{
						{
							SourceAddress:   bellatrix.ExecutionAddress{0x11},
							ValidatorPubkey: phase0.BLSPubKey{0x22},
							PQData:          [72]byte{0x33},
						},
					},
					BuilderPQRegistrations: []*heze.BuilderPQRegistrationRequest{
						{
							SourceAddress: bellatrix.ExecutionAddress{0x44},
							BuilderPubkey: phase0.BLSPubKey{0x55},
							PQData:        [36]byte{0x66},
						},
					},
				},
				BuilderIndex:          3,
				BeaconBlockRoot:       phase0.Root{0x77},
				ParentBeaconBlockRoot: phase0.Root{0x88},
			},
			Signature: phase0.BLSSignature{0x99},
		},
		KZGProofs: []deneb.KZGProof{{0x01}},
		Blobs:     []deneb.Blob{{0x02}},
	}

	want, err := contents.HashTreeRoot()
	require.NoError(t, err)

	t.Run("SSZ", func(t *testing.T) {
		encoded, err := contents.MarshalSSZ()
		require.NoError(t, err)

		decoded := &apiv1heze.SignedExecutionPayloadEnvelopeContents{}
		require.NoError(t, decoded.UnmarshalSSZ(encoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Len(t, decoded.SignedExecutionPayloadEnvelope.Message.ExecutionRequests.ValidatorPQRegistrations, 1)
		require.Len(t, decoded.SignedExecutionPayloadEnvelope.Message.ExecutionRequests.BuilderPQRegistrations, 1)
	})

	t.Run("JSON", func(t *testing.T) {
		encoded, err := json.Marshal(contents)
		require.NoError(t, err)

		decoded := &apiv1heze.SignedExecutionPayloadEnvelopeContents{}
		require.NoError(t, json.Unmarshal(encoded, decoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("YAML", func(t *testing.T) {
		encoded, err := yaml.Marshal(contents)
		require.NoError(t, err)

		decoded := &apiv1heze.SignedExecutionPayloadEnvelopeContents{}
		require.NoError(t, yaml.Unmarshal(encoded, decoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
	})
}
