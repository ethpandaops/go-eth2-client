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
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/stretchr/testify/require"
)

func testHeader() *phase0.BeaconBlockHeader {
	return &phase0.BeaconBlockHeader{Slot: 5, ProposerIndex: 7}
}

func testAttestationData() *phase0.AttestationData {
	return &phase0.AttestationData{Slot: 9, Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}}
}

func TestVersionedProposerSlashingJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		version spec.DataVersion
	}{
		{
			name: "Phase0",
			input: &phase0.ProposerSlashing{
				SignedHeader1: &phase0.SignedBeaconBlockHeader{Message: testHeader()},
				SignedHeader2: &phase0.SignedBeaconBlockHeader{Message: testHeader()},
			},
			version: spec.DataVersionPhase0,
		},
		{
			name: "Izar",
			input: &izar.ProposerSlashing{
				SignedHeader1: &izar.SignedBeaconBlockHeader{Message: testHeader(), Signature: izar.XMSSSignature{0x01}},
				SignedHeader2: &izar.SignedBeaconBlockHeader{Message: testHeader(), Signature: izar.XMSSSignature{0x02}},
			},
			version: spec.DataVersionIzar,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(test.input)
			require.NoError(t, err)

			slashing := &spec.VersionedProposerSlashing{}
			require.NoError(t, json.Unmarshal(input, slashing))
			require.Equal(t, test.version, slashing.Version)
			require.False(t, slashing.IsEmpty())

			header, err := slashing.SignedHeader1()
			require.NoError(t, err)

			message, err := header.Message()
			require.NoError(t, err)
			require.Equal(t, testHeader(), message)

			if test.version == spec.DataVersionIzar {
				signature, err := header.XMSSSignature()
				require.NoError(t, err)
				require.Equal(t, izar.XMSSSignature{0x01}, signature)

				_, err = header.Signature()
				require.Error(t, err)
			}

			output, err := json.Marshal(slashing)
			require.NoError(t, err)
			require.JSONEq(t, string(input), string(output))
		})
	}
}

func TestVersionedAttesterSlashingJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		version spec.DataVersion
	}{
		{
			name: "Electra",
			input: &electra.AttesterSlashing{
				Attestation1: &electra.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData()},
				Attestation2: &electra.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData()},
			},
			version: spec.DataVersionElectra,
		},
		{
			name: "Izar",
			input: &izar.AttesterSlashing{
				Attestation1: &izar.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData()},
				Attestation2: &izar.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData()},
			},
			version: spec.DataVersionIzar,
		},
		{
			name: "PQ",
			input: &pq.AttesterSlashing{
				Attestation1: &pq.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData(), Signatures: []izar.XMSSSignature{{0x01}}},
				Attestation2: &pq.IndexedAttestation{AttestingIndices: []uint64{1}, Data: testAttestationData(), Signatures: []izar.XMSSSignature{{0x02}}},
			},
			version: spec.DataVersionPQ,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(test.input)
			require.NoError(t, err)

			slashing := &spec.VersionedAttesterSlashing{}
			require.NoError(t, json.Unmarshal(input, slashing))
			require.Equal(t, test.version, slashing.Version)

			attestation, err := slashing.Attestation1()
			require.NoError(t, err)

			indices, err := attestation.AttestingIndices()
			require.NoError(t, err)
			require.Equal(t, []uint64{1}, indices)

			if test.version == spec.DataVersionPQ {
				signatures, err := attestation.XMSSSignatures()
				require.NoError(t, err)
				require.Equal(t, []izar.XMSSSignature{{0x01}}, signatures)
			}

			output, err := json.Marshal(slashing)
			require.NoError(t, err)
			require.JSONEq(t, string(input), string(output))
		})
	}
}

func TestVersionedSingleAttestationJSON(t *testing.T) {
	tests := []struct {
		name    string
		input   any
		version spec.DataVersion
	}{
		{
			name:    "Electra",
			input:   &electra.SingleAttestation{CommitteeIndex: 3, AttesterIndex: 4, Data: testAttestationData()},
			version: spec.DataVersionElectra,
		},
		{
			name: "Izar",
			input: &izar.SingleAttestation{
				CommitteeIndex: 3, AttesterIndex: 4, Data: testAttestationData(), Signature: izar.XMSSSignature{0x01},
			},
			version: spec.DataVersionIzar,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(test.input)
			require.NoError(t, err)

			attestation := &spec.VersionedSingleAttestation{}
			require.NoError(t, json.Unmarshal(input, attestation))
			require.Equal(t, test.version, attestation.Version)

			attesterIndex, err := attestation.AttesterIndex()
			require.NoError(t, err)
			require.Equal(t, phase0.ValidatorIndex(4), attesterIndex)

			if test.version == spec.DataVersionIzar {
				signature, err := attestation.XMSSSignature()
				require.NoError(t, err)
				require.Equal(t, izar.XMSSSignature{0x01}, signature)
			}

			output, err := json.Marshal(attestation)
			require.NoError(t, err)
			require.JSONEq(t, string(input), string(output))
		})
	}
}

func TestVersionedSignedProposerPreferencesJSON(t *testing.T) {
	gloasPreferences := &gloas.SignedProposerPreferences{Message: &gloas.ProposerPreferences{}}
	izarPreferences := &izar.SignedProposerPreferences{
		Message:   &gloas.ProposerPreferences{},
		Signature: izar.XMSSSignature{0x01},
	}

	tests := []struct {
		name    string
		input   any
		wrapped string
		version spec.DataVersion
	}{
		{name: "BareGloas", input: gloasPreferences, version: spec.DataVersionGloas},
		{name: "BareIzar", input: izarPreferences, version: spec.DataVersionIzar},
		{name: "WrappedHeze", input: gloasPreferences, wrapped: "heze", version: spec.DataVersionHeze},
		{name: "WrappedIzar", input: izarPreferences, wrapped: "izar", version: spec.DataVersionIzar},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(test.input)
			require.NoError(t, err)

			if test.wrapped != "" {
				input, err = json.Marshal(map[string]any{"version": test.wrapped, "data": json.RawMessage(input)})
				require.NoError(t, err)
			}

			preferences := &spec.VersionedSignedProposerPreferences{}
			require.NoError(t, json.Unmarshal(input, preferences))
			require.Equal(t, test.version, preferences.Version)

			message, err := preferences.Message()
			require.NoError(t, err)
			require.NotNil(t, message)

			if test.version == spec.DataVersionIzar {
				signature, err := preferences.XMSSSignature()
				require.NoError(t, err)
				require.Equal(t, izar.XMSSSignature{0x01}, signature)
			}
		})
	}
}

func TestVersionedIzarAccessors(t *testing.T) {
	block := &spec.VersionedSignedBeaconBlock{
		Version: spec.DataVersionIzar,
		Izar: &izar.SignedBeaconBlock{
			Message: &izar.BeaconBlock{
				Body: &izar.BeaconBlockBody{},
			},
			Signature: izar.XMSSSignature{0x02},
		},
	}

	// Izar builds on Heze, which removed the eth1 data and the deposits (EIP-8015).
	_, err := block.ETH1Data()
	require.ErrorContains(t, err, "no eth1 data in izar")

	_, err = block.Deposits()
	require.ErrorContains(t, err, "no deposits in izar")

	signature, err := block.XMSSSignature()
	require.NoError(t, err)
	require.Equal(t, izar.XMSSSignature{0x02}, signature)

	block.Izar.Message.Body.ProposerSlashings = []*izar.ProposerSlashing{{}}

	slashings, err := block.ProposerSlashings()
	require.NoError(t, err)
	require.Len(t, slashings, 1)
	require.Equal(t, spec.DataVersionIzar, slashings[0].Version)
	require.NotNil(t, slashings[0].Izar)

	_, err = (&spec.VersionedSignedBeaconBlock{Version: spec.DataVersionHeze}).XMSSSignature()
	require.Error(t, err)

	state := &spec.VersionedBeaconState{
		Version: spec.DataVersionIzar,
		Izar: &izar.BeaconState{
			Validators: []*izar.Validator{{}},
		},
	}

	_, err = state.DepositRequestsStartIndex()
	require.ErrorContains(t, err, "state does not provide deposit requests start index")

	validators, err := state.Validators()
	require.NoError(t, err)
	require.Len(t, validators, 1)
	require.Equal(t, spec.DataVersionIzar, validators[0].Version)
	require.NotNil(t, validators[0].Izar)

	requests := &spec.VersionedExecutionRequests{
		Version: spec.DataVersionIzar,
		Izar: &izar.ExecutionRequests{
			ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{{}},
			BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{{}, {}},
			VoluntaryExits:           []*izar.VoluntaryExitRequest{{}},
		},
	}

	exits, err := requests.VoluntaryExits()
	require.NoError(t, err)
	require.Len(t, exits, 1)

	// Izar keeps the Heze PQ registration requests in the execution requests.
	validatorPQRegistrations, err := requests.ValidatorPQRegistrations()
	require.NoError(t, err)
	require.Len(t, validatorPQRegistrations, 1)

	builderPQRegistrations, err := requests.BuilderPQRegistrations()
	require.NoError(t, err)
	require.Len(t, builderPQRegistrations, 2)
}
