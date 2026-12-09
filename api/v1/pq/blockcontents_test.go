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

package pq_test

import (
	"encoding/json"
	"testing"

	apiv1pq "github.com/ethpandaops/go-eth2-client/api/v1/pq"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/holiman/uint256"
	require "github.com/stretchr/testify/require"
)

func assertNilBlobSlicesRoundTrip(t *testing.T, input, target any) {
	t.Helper()

	data, err := json.Marshal(input)
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))
	require.Equal(t, "[]", string(doc["kzg_proofs"]))
	require.Equal(t, "[]", string(doc["blobs"]))

	require.NoError(t, json.Unmarshal(data, target))

	reencoded, err := json.Marshal(target)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}

func TestPQContentsJSONNilSlices(t *testing.T) {
	envelope := &pq.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(0)},
		ExecutionRequests: &pq.ExecutionRequests{},
	}

	contents := &apiv1pq.BlockContents{
		Block: &pq.BeaconBlock{
			Body: &pq.BeaconBlockBody{
				ETH1Data:                  &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
				SignedExecutionPayloadBid: &pq.SignedExecutionPayloadBid{Message: &gloas.ExecutionPayloadBid{}},
				ParentExecutionRequests:   &pq.ExecutionRequests{},
			},
		},
		ExecutionPayloadEnvelope: envelope,
	}
	assertNilBlobSlicesRoundTrip(t, contents, &apiv1pq.BlockContents{})
	require.Nil(t, contents.KZGProofs)
	require.Nil(t, contents.Blobs)

	signed := &apiv1pq.SignedExecutionPayloadEnvelopeContents{
		SignedExecutionPayloadEnvelope: &pq.SignedExecutionPayloadEnvelope{Message: envelope},
	}
	assertNilBlobSlicesRoundTrip(t, signed, &apiv1pq.SignedExecutionPayloadEnvelopeContents{})
	require.Nil(t, signed.KZGProofs)
	require.Nil(t, signed.Blobs)
}
