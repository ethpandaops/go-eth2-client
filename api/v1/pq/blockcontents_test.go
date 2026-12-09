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

func validPQBlock() *pq.BeaconBlock {
	return &pq.BeaconBlock{
		Body: &pq.BeaconBlockBody{
			ETH1Data: &phase0.ETH1Data{BlockHash: make([]byte, phase0.Hash32Length)},
			SignedExecutionPayloadBid: &pq.SignedExecutionPayloadBid{
				Message: &gloas.ExecutionPayloadBid{},
			},
			ParentExecutionRequests: &pq.ExecutionRequests{},
		},
	}
}

func validPQEnvelope() *pq.ExecutionPayloadEnvelope {
	return &pq.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(0)},
		ExecutionRequests: &pq.ExecutionRequests{},
	}
}

func TestBlockContentsJSONNilSlices(t *testing.T) {
	contents := &apiv1pq.BlockContents{
		Block:                    validPQBlock(),
		ExecutionPayloadEnvelope: validPQEnvelope(),
	}

	data, err := json.Marshal(contents)
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))
	require.Equal(t, "[]", string(doc["kzg_proofs"]))
	require.Equal(t, "[]", string(doc["blobs"]))
	require.Nil(t, contents.KZGProofs)
	require.Nil(t, contents.Blobs)

	var decoded apiv1pq.BlockContents
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}

func TestSignedExecutionPayloadEnvelopeContentsJSONNilSlices(t *testing.T) {
	input := &apiv1pq.SignedExecutionPayloadEnvelopeContents{
		SignedExecutionPayloadEnvelope: &pq.SignedExecutionPayloadEnvelope{
			Message: validPQEnvelope(),
		},
	}

	data, err := json.Marshal(input)
	require.NoError(t, err)

	var doc map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(data, &doc))
	require.Equal(t, "[]", string(doc["kzg_proofs"]))
	require.Equal(t, "[]", string(doc["blobs"]))
	require.Nil(t, input.KZGProofs)
	require.Nil(t, input.Blobs)

	var decoded apiv1pq.SignedExecutionPayloadEnvelopeContents
	require.NoError(t, json.Unmarshal(data, &decoded))

	reencoded, err := json.Marshal(&decoded)
	require.NoError(t, err)
	require.Equal(t, string(data), string(reencoded))
}
