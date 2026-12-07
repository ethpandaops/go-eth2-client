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

package spec_test

import (
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

// TestVersionedHezeContainers confirms that the versioned types whose container
// Heze takes over from Gloas unchanged read their Heze field at Heze, as every
// other versioned type does, rather than the Gloas one.
func TestVersionedHezeContainers(t *testing.T) {
	root := phase0.Root{0x01}
	signature := phase0.BLSSignature{0x02}
	data := &gloas.PayloadAttestationData{BeaconBlockRoot: root, Slot: 7}
	envelope := &gloas.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1)},
		ExecutionRequests: &gloas.ExecutionRequests{},
		BuilderIndex:      3,
		BeaconBlockRoot:   root,
	}

	tests := []struct {
		name string
		// populated has its Heze field set, misplaced only its Gloas one.
		populated interface{ IsEmpty() bool }
		misplaced interface{ IsEmpty() bool }
		accessor  func(any) (any, error)
		want      any
		err       string
	}{
		{
			name: "SignedExecutionPayloadEnvelope",
			populated: &spec.VersionedSignedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Heze:    &gloas.SignedExecutionPayloadEnvelope{Message: envelope, Signature: signature},
			},
			misplaced: &spec.VersionedSignedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Gloas:   &gloas.SignedExecutionPayloadEnvelope{Message: envelope, Signature: signature},
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedSignedExecutionPayloadEnvelope).ExecutionRequests()
			},
			want: &spec.VersionedExecutionRequests{
				Version: spec.DataVersionHeze,
				Heze:    envelope.ExecutionRequests,
			},
			err: "no heze signed execution payload envelope",
		},
		{
			name: "ExecutionPayloadEnvelope",
			populated: &spec.VersionedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Heze:    envelope,
			},
			misplaced: &spec.VersionedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Gloas:   envelope,
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedExecutionPayloadEnvelope).BuilderIndex()
			},
			want: gloas.BuilderIndex(3),
			err:  "no heze execution payload envelope",
		},
		{
			name: "PayloadAttestation",
			populated: &spec.VersionedPayloadAttestation{
				Version: spec.DataVersionHeze,
				Heze:    &gloas.PayloadAttestation{Data: data, Signature: signature},
			},
			misplaced: &spec.VersionedPayloadAttestation{
				Version: spec.DataVersionHeze,
				Gloas:   &gloas.PayloadAttestation{Data: data, Signature: signature},
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedPayloadAttestation).Data()
			},
			want: data,
			err:  "no heze payload attestation",
		},
		{
			name: "PayloadAttestationData",
			populated: &spec.VersionedPayloadAttestationData{
				Version: spec.DataVersionHeze,
				Heze:    data,
			},
			misplaced: &spec.VersionedPayloadAttestationData{
				Version: spec.DataVersionHeze,
				Gloas:   data,
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedPayloadAttestationData).Slot()
			},
			want: phase0.Slot(7),
			err:  "no heze payload attestation data",
		},
		{
			name: "PayloadAttestationMessage",
			populated: &spec.VersionedPayloadAttestationMessage{
				Version: spec.DataVersionHeze,
				Heze:    &gloas.PayloadAttestationMessage{ValidatorIndex: 5, Data: data, Signature: signature},
			},
			misplaced: &spec.VersionedPayloadAttestationMessage{
				Version: spec.DataVersionHeze,
				Gloas:   &gloas.PayloadAttestationMessage{ValidatorIndex: 5, Data: data, Signature: signature},
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedPayloadAttestationMessage).ValidatorIndex()
			},
			want: phase0.ValidatorIndex(5),
			err:  "no heze payload attestation message",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.False(t, test.populated.IsEmpty())

			got, err := test.accessor(test.populated)
			require.NoError(t, err)
			require.Equal(t, test.want, got)
			require.NotEmpty(t, test.populated.(interface{ String() string }).String())

			_, err = test.accessor(test.misplaced)
			require.EqualError(t, err, test.err)
			require.Empty(t, test.misplaced.(interface{ String() string }).String())
		})
	}
}

// TestVersionedPayloadAttestationDataPQ confirms that payload attestation data,
// which PQ takes over from Gloas unchanged, is read from its PQ field at PQ.
func TestVersionedPayloadAttestationDataPQ(t *testing.T) {
	data := &gloas.PayloadAttestationData{Slot: 7}

	populated := &spec.VersionedPayloadAttestationData{Version: spec.DataVersionPQ, PQ: data}
	require.False(t, populated.IsEmpty())
	require.Equal(t, data.String(), populated.String())

	slot, err := populated.Slot()
	require.NoError(t, err)
	require.Equal(t, phase0.Slot(7), slot)

	misplaced := &spec.VersionedPayloadAttestationData{Version: spec.DataVersionPQ, Gloas: data}
	_, err = misplaced.Slot()
	require.ErrorContains(t, err, "no pq payload attestation data")
}
