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

package izar_test

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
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
	}
}

func filled(value byte, size int) []byte {
	return bytes.Repeat([]byte{value}, size)
}

func testAttestation() *izar.Attestation {
	bits := bitfield.NewBitlist(3)
	bits.SetBitAt(0, true)
	bits.SetBitAt(2, true)

	return &izar.Attestation{
		AggregationBits: bits,
		Data: &phase0.AttestationData{
			Slot:   9,
			Source: &phase0.Checkpoint{},
			Target: &phase0.Checkpoint{},
		},
		CommitteeBits: bitfield.Bitvector64{0x02},
	}
}

func testExecutionRequests() *izar.ExecutionRequests {
	requests := &izar.ExecutionRequests{
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{}},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{{}},
		VoluntaryExits:           []*izar.VoluntaryExitRequest{{}},
		ValidatorPreregistrations: []*izar.ValidatorPreregistrationRequest{{
			WithdrawalCredentials: filled(9, 32),
		}},
		SweepThresholds: []*izar.SetSweepThresholdRequest{{Threshold: 33000000000}},
	}
	copy(requests.VoluntaryExits[0].PublicKey[:], filled(7, izar.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].PublicKey[:], filled(8, izar.XMSSPubKeySize))
	copy(requests.ValidatorPreregistrations[0].VRFRoot[:], filled(10, izar.VRFRootSize))
	copy(requests.ValidatorPQRegistrations[0].SourceAddress[:], filled(11, 20))
	copy(requests.ValidatorPQRegistrations[0].ValidatorPubkey[:], filled(12, 48))
	copy(requests.ValidatorPQRegistrations[0].PQData[:], filled(13, 80))
	requests.ValidatorPQRegistrations[0].SweepThreshold = 258
	copy(requests.SweepThresholds[0].SourceAddress[:], filled(17, 20))
	copy(requests.SweepThresholds[0].ValidatorPubkey[:], filled(18, izar.XMSSPubKeySize))
	copy(requests.BuilderPQRegistrations[0].SourceAddress[:], filled(14, 20))
	copy(requests.BuilderPQRegistrations[0].BuilderPubkey[:], filled(15, 48))
	copy(requests.BuilderPQRegistrations[0].PQData[:], filled(16, 40))

	return requests
}

func testValidator() *izar.Validator {
	validator := &izar.Validator{
		ValidatorVersion:           1,
		MaxEffectiveBalance:        2048000000000,
		EffectiveBalance:           32000000000,
		Slashed:                    true,
		ActivationEligibilityEpoch: 3,
		ActivationEpoch:            4,
		ExitEpoch:                  5,
		WithdrawableEpoch:          6,
	}
	copy(validator.PublicKey[:], filled(19, izar.XMSSPubKeySize))
	copy(validator.VRFRoot[:], filled(20, izar.VRFRootSize))
	copy(validator.ExecutionAddress[:], filled(21, 20))

	return validator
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
			fresh: func() any { return &izar.Attestation{} },
			root:  "b466724785ecd3e15d9cc9ba91b5e7ce4403e64d16b7a7d4292f173f0c0ae42c",
		},
		{
			name:  "ExecutionRequests",
			value: testExecutionRequests(),
			fresh: func() any { return &izar.ExecutionRequests{} },
			root:  "9319a50c9b7d521e8ace3b9e05cbbf4443f083781c738052673d334ad0f05937",
		},
		{
			name: "IndexedAttestation",
			value: &izar.IndexedAttestation{
				AttestingIndices: []uint64{1, 2, 3},
				Data:             &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
			},
			fresh: func() any { return &izar.IndexedAttestation{} },
			root:  "651b02b5341e65a627651d9a95729fb9c872c7001f2328ee507e42f19ea4c36f",
		},
		{
			name:  "Validator",
			value: testValidator(),
			fresh: func() any { return &izar.Validator{} },
			root:  "5c3a1a93815654d923630476532422356848cee6121e408156f8184511e5f630",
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
			root:  "aa1aa5552e3c04cf89d6e23f1e7892b09ea8d8dba7b979ae96ae9987e28e5997",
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
