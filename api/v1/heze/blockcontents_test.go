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
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/goccy/go-yaml"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestBlockContentsRoundTrip(t *testing.T) {
	contents := &apiv1heze.BlockContents{
		Block: &heze.BeaconBlock{
			Slot: 12,
			Body: &heze.BeaconBlockBody{
				SyncAggregate: nil,
				SignedExecutionPayloadBid: &gloas.SignedExecutionPayloadBid{
					Message: &gloas.ExecutionPayloadBid{
						BuilderIndex:       3,
						BlobKZGCommitments: []deneb.KZGCommitment{},
					},
				},
				ParentExecutionRequests: &heze.ExecutionRequests{
					ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{PQData: [64]byte{0x07}}},
				},
			},
		},
		ExecutionPayloadEnvelope: &heze.ExecutionPayloadEnvelope{
			Payload: &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(7)},
			ExecutionRequests: &heze.ExecutionRequests{
				BuilderPQRegistrations: []*heze.BuilderPQRegistrationRequest{{PQData: [32]byte{0x09}}},
			},
			BuilderIndex: 3,
		},
		KZGProofs: []deneb.KZGProof{{0x01}},
		Blobs:     []deneb.Blob{{0x02}},
	}

	want, err := contents.HashTreeRoot()
	require.NoError(t, err)

	t.Run("SSZ", func(t *testing.T) {
		encoded, err := contents.MarshalSSZ()
		require.NoError(t, err)

		decoded := &apiv1heze.BlockContents{}
		require.NoError(t, decoded.UnmarshalSSZ(encoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
		require.Len(t, decoded.Block.Body.ParentExecutionRequests.ValidatorPQRegistrations, 1)
		require.Len(t, decoded.ExecutionPayloadEnvelope.ExecutionRequests.BuilderPQRegistrations, 1)
	})

	t.Run("JSON", func(t *testing.T) {
		encoded, err := json.Marshal(contents)
		require.NoError(t, err)

		decoded := &apiv1heze.BlockContents{}
		require.NoError(t, json.Unmarshal(encoded, decoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
	})

	t.Run("YAML", func(t *testing.T) {
		encoded, err := yaml.Marshal(contents)
		require.NoError(t, err)

		decoded := &apiv1heze.BlockContents{}
		require.NoError(t, yaml.Unmarshal(encoded, decoded))

		got, err := decoded.HashTreeRoot()
		require.NoError(t, err)
		require.Equal(t, want, got)
	})
}
