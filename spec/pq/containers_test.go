// Copyright © 2023 Attestant Limited.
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
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/holiman/uint256"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func minimalSpecs() map[string]any {
	return map[string]any{
		"SLOTS_PER_HISTORICAL_ROOT":    uint64(64),
		"EPOCHS_PER_HISTORICAL_VECTOR": uint64(64),
		"EPOCHS_PER_SLASHINGS_VECTOR":  uint64(64),
		"SLOTS_PER_EPOCH":              uint64(8),
		"MIN_SEED_LOOKAHEAD":           uint64(1),
		"PTC_SIZE_PQ":                  uint64(8),
		"MAX_COMMITTEES_PER_SLOT_PQ":   uint64(4),
		"MAX_STARK_PROOF_SIZE":         uint64(1048576),
	}
}

func filled(value byte, size int) []byte {
	return bytes.Repeat([]byte{value}, size)
}

func testAttestation() *pq.Attestation {
	bits := bitfield.NewBitlist(3)
	bits.SetBitAt(0, true)
	bits.SetBitAt(2, true)

	return &pq.Attestation{
		AggregationBits: bits,
		Data: &phase0.AttestationData{
			Slot:   9,
			Source: &phase0.Checkpoint{},
			Target: &phase0.Checkpoint{},
		},
		CommitteeBits: bitfield.Bitvector64{0x02},
	}
}

func testExecutionRequests() *pq.ExecutionRequests {
	requests := &pq.ExecutionRequests{
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{}},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{{}},
		VoluntaryExits:           []*pq.VoluntaryExitRequest{{}},
		ValidatorPreregistrations: []*pq.ValidatorPreregistrationRequest{{
			WithdrawalCredentials: filled(9, 32),
		}},
	}
	copy(requests.VoluntaryExits[0].PublicKey[:], filled(7, pq.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].PublicKey[:], filled(8, pq.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].VRFRoot[:], filled(10, pq.VRFRootSize))
	copy(requests.ValidatorPQRegistrations[0].SourceAddress[:], filled(11, 20))
	copy(requests.ValidatorPQRegistrations[0].ValidatorPubkey[:], filled(12, 48))
	copy(requests.ValidatorPQRegistrations[0].PQData[:], filled(13, 72))
	copy(requests.BuilderPQRegistrations[0].SourceAddress[:], filled(14, 20))
	copy(requests.BuilderPQRegistrations[0].BuilderPubkey[:], filled(15, 48))
	copy(requests.BuilderPQRegistrations[0].PQData[:], filled(16, 36))

	return requests
}

func TestContainerRoots(t *testing.T) {
	ds := dynssz.NewDynSsz(minimalSpecs())

	tests := []struct {
		name  string
		value any
		fresh func() any
		root  string
	}{
		{
			name:  "Attestation",
			value: testAttestation(),
			fresh: func() any { return &pq.Attestation{} },
			root:  "b466724785ecd3e15d9cc9ba91b5e7ce4403e64d16b7a7d4292f173f0c0ae42c",
		},
		{
			name:  "ExecutionRequests",
			value: testExecutionRequests(),
			fresh: func() any { return &pq.ExecutionRequests{} },
			root:  "2700fd39415e25602c4f67d2e1c984b07518c18b49a8cefab5cfda91a5f7445d",
		},
		{
			name: "IndexedAttestation",
			value: &pq.IndexedAttestation{
				AttestingIndices: []uint64{1, 2, 3},
				Data:             &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
				Proof:            filled(5, pq.XMSSSignatureSize),
			},
			fresh: func() any { return &pq.IndexedAttestation{} },
			root:  "886cad0ee82a9ab811a6dc9dc8a87dc4fd89726770cffdc385cb05c650c9ee12",
		},
		{
			name: "SignedAggregateAndProof",
			value: &pq.SignedAggregateAndProof{
				Message: &pq.AggregateAndProof{
					AggregatorIndex: 4,
					Aggregate:       testAttestation(),
					Proof:           filled(6, 10),
				},
			},
			fresh: func() any { return &pq.SignedAggregateAndProof{} },
			root:  "bbe7c3ed3320e25268f776a5ab66840589a8e2463e9dfa35c45428e2a16ecbeb",
		},
		{
			name: "SignedExecutionPayloadEnvelope",
			value: &pq.SignedExecutionPayloadEnvelope{
				Message: &pq.ExecutionPayloadEnvelope{
					Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(0)},
					ExecutionRequests: testExecutionRequests(),
				},
			},
			fresh: func() any { return &pq.SignedExecutionPayloadEnvelope{} },
			root:  "bea73bcd82af41422e94f754e6254caf33e6f654bdc1d55f5523b862d0d8409e",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			root, err := ds.HashTreeRoot(test.value)
			require.NoError(t, err)
			require.Equal(t, test.root, hex.EncodeToString(root[:]))

			encoded, err := ds.MarshalSSZ(test.value)
			require.NoError(t, err)

			decoded := test.fresh()
			require.NoError(t, ds.UnmarshalSSZ(decoded, encoded))

			decodedRoot, err := ds.HashTreeRoot(decoded)
			require.NoError(t, err)
			require.Equal(t, root, decodedRoot)

			marshaled, err := json.Marshal(test.value)
			require.NoError(t, err)

			fromJSON := test.fresh()
			require.NoError(t, json.Unmarshal(marshaled, fromJSON))

			jsonRoot, err := ds.HashTreeRoot(fromJSON)
			require.NoError(t, err)
			require.Equal(t, root, jsonRoot)
		})
	}

	encoded, err := ds.MarshalSSZ(testAttestation())
	require.NoError(t, err)
	require.Equal(t, "850000000900000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000020d", hex.EncodeToString(encoded))
}
