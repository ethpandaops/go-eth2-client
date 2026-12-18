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
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func TestVersionedHezeContainers(t *testing.T) {
	root := phase0.Root{0x01}
	signature := phase0.BLSSignature{0x02}
	data := &gloas.PayloadAttestationData{BeaconBlockRoot: root, Slot: 7}
	gloasEnvelope := &gloas.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1)},
		ExecutionRequests: &gloas.ExecutionRequests{},
		BuilderIndex:      3,
		BeaconBlockRoot:   root,
	}
	hezeEnvelope := &heze.ExecutionPayloadEnvelope{
		Payload:           &gloas.ExecutionPayload{BaseFeePerGas: uint256.NewInt(1)},
		ExecutionRequests: &heze.ExecutionRequests{},
		BuilderIndex:      3,
		BeaconBlockRoot:   root,
	}

	tests := []struct {
		name      string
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
				Heze:    &heze.SignedExecutionPayloadEnvelope{Message: hezeEnvelope, Signature: signature},
			},
			misplaced: &spec.VersionedSignedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Gloas:   &gloas.SignedExecutionPayloadEnvelope{Message: gloasEnvelope, Signature: signature},
			},
			accessor: func(v any) (any, error) {
				return v.(*spec.VersionedSignedExecutionPayloadEnvelope).ExecutionRequests()
			},
			want: &spec.VersionedExecutionRequests{
				Version: spec.DataVersionHeze,
				Heze:    hezeEnvelope.ExecutionRequests,
			},
			err: "no heze signed execution payload envelope",
		},
		{
			name: "ExecutionPayloadEnvelope",
			populated: &spec.VersionedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Heze:    hezeEnvelope,
			},
			misplaced: &spec.VersionedExecutionPayloadEnvelope{
				Version: spec.DataVersionHeze,
				Gloas:   gloasEnvelope,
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

func TestVersionedPayloadAttestationDataIzar(t *testing.T) {
	data := &gloas.PayloadAttestationData{Slot: 7}

	populated := &spec.VersionedPayloadAttestationData{Version: spec.DataVersionIzar, Izar: data}
	require.False(t, populated.IsEmpty())
	require.Equal(t, data.String(), populated.String())

	slot, err := populated.Slot()
	require.NoError(t, err)
	require.Equal(t, phase0.Slot(7), slot)

	misplaced := &spec.VersionedPayloadAttestationData{Version: spec.DataVersionIzar, Gloas: data}
	_, err = misplaced.Slot()
	require.ErrorContains(t, err, "no izar payload attestation data")
}

func TestVersionedHezePQRegistrations(t *testing.T) {
	valReq := &heze.ValidatorPQRegistrationRequest{PQData: [80]byte{0x01}}
	bldReq := &heze.BuilderPQRegistrationRequest{PQData: [40]byte{0x02}}
	reqs := &spec.VersionedExecutionRequests{
		Version: spec.DataVersionHeze,
		Heze: &heze.ExecutionRequests{
			ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{valReq},
			BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{bldReq},
		},
	}

	gotValReqs, err := reqs.ValidatorPQRegistrations()
	require.NoError(t, err)
	require.Equal(t, []*heze.ValidatorPQRegistrationRequest{valReq}, gotValReqs)

	gotBldReqs, err := reqs.BuilderPQRegistrations()
	require.NoError(t, err)
	require.Equal(t, []*heze.BuilderPQRegistrationRequest{bldReq}, gotBldReqs)

	gloasReqs := &spec.VersionedExecutionRequests{Version: spec.DataVersionGloas, Gloas: &gloas.ExecutionRequests{}}
	_, err = gloasReqs.ValidatorPQRegistrations()
	require.ErrorContains(t, err, "not present before heze")
	_, err = gloasReqs.BuilderPQRegistrations()
	require.ErrorContains(t, err, "not present before heze")

	valReg := &heze.ValidatorPQRegistration{ValidatorIndex: 9, PQData: [80]byte{0x03}}
	bldReg := &heze.BuilderPQRegistration{PQData: [40]byte{0x04}}
	state := &spec.VersionedBeaconState{
		Version: spec.DataVersionHeze,
		Heze: &heze.BeaconState{
			ValidatorPQRegistrations: []*heze.ValidatorPQRegistration{valReg},
			BuilderPQRegistrations:   []*heze.BuilderPQRegistration{bldReg},
		},
	}

	gotValRegs, err := state.ValidatorPQRegistrations()
	require.NoError(t, err)
	require.Equal(t, []*heze.ValidatorPQRegistration{valReg}, gotValRegs)

	gotBldRegs, err := state.BuilderPQRegistrations()
	require.NoError(t, err)
	require.Equal(t, []*heze.BuilderPQRegistration{bldReg}, gotBldRegs)

	gloasState := &spec.VersionedBeaconState{Version: spec.DataVersionGloas, Gloas: &gloas.BeaconState{}}
	_, err = gloasState.ValidatorPQRegistrations()
	require.ErrorContains(t, err, "not present before heze")
	_, err = gloasState.BuilderPQRegistrations()
	require.ErrorContains(t, err, "not present before heze")
}

func TestVersionedParentExecutionRequests(t *testing.T) {
	valReq := &heze.ValidatorPQRegistrationRequest{PQData: [80]byte{0x01}}
	hezeReqs := &heze.ExecutionRequests{
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{valReq},
	}
	gloasReqs := &gloas.ExecutionRequests{}
	pqReqs := &izar.ExecutionRequests{}

	hezeBlock := &heze.BeaconBlock{Body: &heze.BeaconBlockBody{ParentExecutionRequests: hezeReqs}}
	gloasBlock := &gloas.BeaconBlock{Body: &gloas.BeaconBlockBody{ParentExecutionRequests: gloasReqs}}
	izarBlock := &izar.BeaconBlock{Body: &izar.BeaconBlockBody{ParentExecutionRequests: pqReqs}}

	tests := []struct {
		name   string
		block  *spec.VersionedBeaconBlock
		signed *spec.VersionedSignedBeaconBlock
		want   *spec.VersionedExecutionRequests
		err    string
	}{
		{
			name:   "Fulu",
			block:  &spec.VersionedBeaconBlock{Version: spec.DataVersionFulu},
			signed: &spec.VersionedSignedBeaconBlock{Version: spec.DataVersionFulu},
			err:    "no parent execution requests in fulu",
		},
		{
			name:  "Gloas",
			block: &spec.VersionedBeaconBlock{Version: spec.DataVersionGloas, Gloas: gloasBlock},
			signed: &spec.VersionedSignedBeaconBlock{
				Version: spec.DataVersionGloas,
				Gloas:   &gloas.SignedBeaconBlock{Message: gloasBlock},
			},
			want: &spec.VersionedExecutionRequests{Version: spec.DataVersionGloas, Gloas: gloasReqs},
		},
		{
			name:  "Heze",
			block: &spec.VersionedBeaconBlock{Version: spec.DataVersionHeze, Heze: hezeBlock},
			signed: &spec.VersionedSignedBeaconBlock{
				Version: spec.DataVersionHeze,
				Heze:    &heze.SignedBeaconBlock{Message: hezeBlock},
			},
			want: &spec.VersionedExecutionRequests{Version: spec.DataVersionHeze, Heze: hezeReqs},
		},
		{
			name:  "Izar",
			block: &spec.VersionedBeaconBlock{Version: spec.DataVersionIzar, Izar: izarBlock},
			signed: &spec.VersionedSignedBeaconBlock{
				Version: spec.DataVersionIzar,
				Izar:    &izar.SignedBeaconBlock{Message: izarBlock},
			},
			want: &spec.VersionedExecutionRequests{Version: spec.DataVersionIzar, Izar: pqReqs},
		},
		{
			name:   "HezeMissing",
			block:  &spec.VersionedBeaconBlock{Version: spec.DataVersionHeze},
			signed: &spec.VersionedSignedBeaconBlock{Version: spec.DataVersionHeze},
			err:    "no heze block",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			fromBlock, blockErr := test.block.ParentExecutionRequests()
			fromSigned, signedErr := test.signed.ParentExecutionRequests()

			if test.err != "" {
				require.EqualError(t, blockErr, test.err)
				require.EqualError(t, signedErr, test.err)

				return
			}

			require.NoError(t, blockErr)
			require.NoError(t, signedErr)
			require.Equal(t, test.want, fromBlock)
			require.Equal(t, test.want, fromSigned)
		})
	}

	hezeRequests, err := (&spec.VersionedBeaconBlock{
		Version: spec.DataVersionHeze,
		Heze:    hezeBlock,
	}).ParentExecutionRequests()
	require.NoError(t, err)

	registrations, err := hezeRequests.ValidatorPQRegistrations()
	require.NoError(t, err)
	require.Equal(t, []*heze.ValidatorPQRegistrationRequest{valReq}, registrations)
}
