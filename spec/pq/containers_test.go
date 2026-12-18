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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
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
		"PTC_SIZE_IZAR":                uint64(8),
		"MAX_COMMITTEES_PER_SLOT":      uint64(4),
		"MAX_ATTESTER_SLASHINGS_PQ":    uint64(32),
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
		Signatures:    []izar.XMSSSignature{testSignature(5), testSignature(6)},
		CommitteeBits: bitfield.Bitvector64{0x02},
	}
}

func testSignature(value byte) izar.XMSSSignature {
	var signature izar.XMSSSignature
	copy(signature[:], filled(value, izar.XMSSSignatureSize))

	return signature
}

func testExecutionRequests() *izar.ExecutionRequests {
	requests := &izar.ExecutionRequests{
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{}},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{{}},
		VoluntaryExits:           []*izar.VoluntaryExitRequest{{}},
		SweepThresholds:          []*izar.SetSweepThresholdRequest{{Threshold: 64000000000}},
		ValidatorPreregistrations: []*izar.ValidatorPreregistrationRequest{{
			WithdrawalCredentials: filled(9, 32),
		}},
	}
	copy(requests.VoluntaryExits[0].PublicKey[:], filled(7, izar.XMSSPubKeySize))
	copy(requests.SweepThresholds[0].SourceAddress[:], filled(17, 20))
	copy(requests.SweepThresholds[0].ValidatorPubkey[:], filled(18, izar.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].PublicKey[:], filled(8, izar.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].VRFRoot[:], filled(10, izar.VRFRootSize))
	copy(requests.ValidatorPQRegistrations[0].SourceAddress[:], filled(11, 20))
	copy(requests.ValidatorPQRegistrations[0].ValidatorPubkey[:], filled(12, 48))
	copy(requests.ValidatorPQRegistrations[0].PQData[:], filled(13, 80))
	copy(requests.BuilderPQRegistrations[0].SourceAddress[:], filled(14, 20))
	copy(requests.BuilderPQRegistrations[0].BuilderPubkey[:], filled(15, 48))
	copy(requests.BuilderPQRegistrations[0].PQData[:], filled(16, 40))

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
			root:  "7888079b7b36e710e79c241f9e8cb30b01a061c4e323e61a19ce418ec24da6b6",
		},
		{
			name:  "ExecutionRequests",
			value: testExecutionRequests(),
			fresh: func() any { return &izar.ExecutionRequests{} },
			root:  "01bf972b8bc7fdb994c2d19ff5b6266698eea3ac0d1c88914f5566093e33f0cc",
		},
		{
			name: "IndexedAttestation",
			value: &pq.IndexedAttestation{
				AttestingIndices: []uint64{1, 2, 3},
				Data:             &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
				Signatures:       []izar.XMSSSignature{testSignature(5), testSignature(5), testSignature(5)},
			},
			fresh: func() any { return &pq.IndexedAttestation{} },
			root:  "3b00e803053c7dcf1a937ce39d7210c6b8bb8f0ce82891099ba8e69fa70dc31e",
		},
		{
			name: "AttestingSet",
			value: &pq.AttestingSet{
				Epoch:               7,
				Core:                []phase0.ValidatorIndex{3, 1, 2},
				Orbit:               []phase0.ValidatorIndex{4, 9},
				OrbitCandidateCount: 11,
			},
			fresh: func() any { return &pq.AttestingSet{} },
			root:  "c8cbdabf9bfb6fdd4f6dfd19452347bc0b4568b33e11f77924647b9bb9f7a04f",
		},
		{
			name: "SignedExecutionPayloadEnvelope",
			value: &izar.SignedExecutionPayloadEnvelope{
				Message: &izar.ExecutionPayloadEnvelope{
					Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(0)},
					ExecutionRequests: testExecutionRequests(),
				},
			},
			fresh: func() any { return &izar.SignedExecutionPayloadEnvelope{} },
			root:  "be7260d31ac4da54c69054065f5bcd3b1fd6d6ec0f351b7e8b6a6c90c2928fae",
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
	require.Len(t, encoded, 4666)
	require.Equal(t, "8900000009000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000000008a000000020d", hex.EncodeToString(encoded[:138]))
	encodedHash := sha256.Sum256(encoded)
	require.Equal(t, "115e1dbaaed9f0545d53322b0a345cbcbe7cb724ccd79dae78127e8a9e202932", hex.EncodeToString(encodedHash[:]))
}
