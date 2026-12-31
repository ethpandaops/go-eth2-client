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
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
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
		ValidatorDeposits:        []*izar.ValidatorDepositRequest{{PublicKey: izar.XMSSPubKey{1}, Amount: 32}},
		IzarBuilderDeposits:      []*izar.BuilderDepositRequest{{PublicKey: izar.XMSSPubKey{2}, Amount: 64}},
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{}},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{{}},
	}
	copy(requests.ValidatorPQRegistrations[0].SourceAddress[:], filled(11, 20))
	copy(requests.ValidatorPQRegistrations[0].ValidatorPubkey[:], filled(12, 48))
	copy(requests.ValidatorPQRegistrations[0].PQData[:], filled(13, 80))
	requests.ValidatorPQRegistrations[0].SweepThreshold = 258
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
			root:  "7888079b7b36e710e79c241f9e8cb30b01a061c4e323e61a19ce418ec24da6b6",
		},
		{
			name: "IndexedAttestation",
			value: &izar.IndexedAttestation{
				AttestingIndices: []uint64{1, 2, 3},
				Data:             &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
				Signatures:       []izar.XMSSSignature{testSignature(5), testSignature(5), testSignature(5)},
			},
			fresh: func() any { return &izar.IndexedAttestation{} },
			root:  "3b00e803053c7dcf1a937ce39d7210c6b8bb8f0ce82891099ba8e69fa70dc31e",
		},
		{
			name: "AttestingSet",
			value: &izar.AttestingSet{
				Epoch:               7,
				Core:                []phase0.ValidatorIndex{3, 1, 2},
				Orbit:               []phase0.ValidatorIndex{4, 9},
				OrbitCandidateCount: 11,
			},
			fresh: func() any { return &izar.AttestingSet{} },
			root:  "c8cbdabf9bfb6fdd4f6dfd19452347bc0b4568b33e11f77924647b9bb9f7a04f",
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
			root:  "b6964291b563c634cfe905f5f48a964cee1b85590646fb0ed1978ed0a9c5596e",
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

func TestIzarDepositYAML(t *testing.T) {
	requests := testExecutionRequests()
	encoded, err := yaml.Marshal(requests)
	require.NoError(t, err)

	var decoded izar.ExecutionRequests
	require.NoError(t, yaml.Unmarshal(encoded, &decoded))
	root, err := requests.HashTreeRoot()
	require.NoError(t, err)
	decodedRoot, err := decoded.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, root, decodedRoot)

	deposit := &izar.PendingValidatorDeposit{
		PublicKey: izar.XMSSPubKey{1}, VRFRoot: izar.VRFRoot{2}, Amount: 32, MaxEffectiveBalance: 64, Slot: 57,
	}
	encoded, err = yaml.Marshal(deposit)
	require.NoError(t, err)

	var pending izar.PendingValidatorDeposit
	require.NoError(t, yaml.Unmarshal(encoded, &pending))
	require.Equal(t, *deposit, pending)
}
