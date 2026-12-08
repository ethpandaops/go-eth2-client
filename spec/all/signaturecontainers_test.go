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

package all_test

import (
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	"github.com/pk910/dynamic-ssz/sszutils"
	"github.com/stretchr/testify/require"
)

type agnosticView interface {
	FromView(view any) error
	ToView() (any, error)
	sszutils.FastsszMarshaler
	sszutils.FastsszHashRoot
	json.Marshaler
}

func TestSignatureContainerViews(t *testing.T) {
	header := &phase0.BeaconBlockHeader{Slot: 5, ProposerIndex: 7}
	data := &phase0.AttestationData{Slot: 9, Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}}
	payloadData := &gloas.PayloadAttestationData{Slot: 9}
	preferences := &gloas.ProposerPreferences{ProposalSlot: 9}

	tests := []struct {
		name     string
		agnostic agnosticView
		view     any
		version  func(agnosticView) version.DataVersion
		expected version.DataVersion
	}{
		{
			name:     "SignedBeaconBlockHeader/Phase0",
			agnostic: &all.SignedBeaconBlockHeader{},
			view:     &phase0.SignedBeaconBlockHeader{Message: header, Signature: phase0.BLSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SignedBeaconBlockHeader).Version },
			expected: version.DataVersionPhase0,
		},
		{
			name:     "SignedBeaconBlockHeader/PQ",
			agnostic: &all.SignedBeaconBlockHeader{},
			view:     &pq.SignedBeaconBlockHeader{Message: header, Signature: pq.XMSSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SignedBeaconBlockHeader).Version },
			expected: version.DataVersionPQ,
		},
		{
			name:     "ProposerSlashing/Phase0",
			agnostic: &all.ProposerSlashing{},
			view: &phase0.ProposerSlashing{
				SignedHeader1: &phase0.SignedBeaconBlockHeader{Message: header, Signature: phase0.BLSSignature{0x01}},
				SignedHeader2: &phase0.SignedBeaconBlockHeader{Message: header, Signature: phase0.BLSSignature{0x02}},
			},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.ProposerSlashing).SignedHeader2.Version },
			expected: version.DataVersionPhase0,
		},
		{
			name:     "ProposerSlashing/PQ",
			agnostic: &all.ProposerSlashing{},
			view: &pq.ProposerSlashing{
				SignedHeader1: &pq.SignedBeaconBlockHeader{Message: header, Signature: pq.XMSSSignature{0x01}},
				SignedHeader2: &pq.SignedBeaconBlockHeader{Message: header, Signature: pq.XMSSSignature{0x02}},
			},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.ProposerSlashing).SignedHeader2.Version },
			expected: version.DataVersionPQ,
		},
		{
			name:     "SingleAttestation/Electra",
			agnostic: &all.SingleAttestation{},
			view:     &electra.SingleAttestation{CommitteeIndex: 3, AttesterIndex: 4, Data: data, Signature: phase0.BLSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SingleAttestation).Version },
			expected: version.DataVersionElectra,
		},
		{
			name:     "SingleAttestation/PQ",
			agnostic: &all.SingleAttestation{},
			view:     &pq.SingleAttestation{CommitteeIndex: 3, AttesterIndex: 4, Data: data, Signature: pq.XMSSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SingleAttestation).Version },
			expected: version.DataVersionPQ,
		},
		{
			name:     "PayloadAttestationMessage/Gloas",
			agnostic: &all.PayloadAttestationMessage{},
			view:     &gloas.PayloadAttestationMessage{ValidatorIndex: 4, Data: payloadData, Signature: phase0.BLSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.PayloadAttestationMessage).Version },
			expected: version.DataVersionGloas,
		},
		{
			name:     "PayloadAttestationMessage/PQ",
			agnostic: &all.PayloadAttestationMessage{},
			view:     &pq.PayloadAttestationMessage{ValidatorIndex: 4, Data: payloadData, Signature: pq.XMSSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.PayloadAttestationMessage).Version },
			expected: version.DataVersionPQ,
		},
		{
			name:     "SignedProposerPreferences/Gloas",
			agnostic: &all.SignedProposerPreferences{},
			view:     &gloas.SignedProposerPreferences{Message: preferences, Signature: phase0.BLSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SignedProposerPreferences).Version },
			expected: version.DataVersionGloas,
		},
		{
			name:     "SignedProposerPreferences/PQ",
			agnostic: &all.SignedProposerPreferences{},
			view:     &pq.SignedProposerPreferences{Message: preferences, Signature: pq.XMSSSignature{0x01}},
			version:  func(a agnosticView) version.DataVersion { return a.(*all.SignedProposerPreferences).Version },
			expected: version.DataVersionPQ,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.NoError(t, test.agnostic.FromView(test.view))
			require.Equal(t, test.expected, test.version(test.agnostic))

			expectedSSZ, err := test.view.(sszutils.FastsszMarshaler).MarshalSSZ()
			require.NoError(t, err)

			encoded, err := test.agnostic.MarshalSSZ()
			require.NoError(t, err)
			require.Equal(t, expectedSSZ, encoded)

			expectedRoot, err := test.view.(sszutils.FastsszHashRoot).HashTreeRoot()
			require.NoError(t, err)

			root, err := test.agnostic.HashTreeRoot()
			require.NoError(t, err)
			require.Equal(t, expectedRoot, root)

			expectedJSON, err := json.Marshal(test.view)
			require.NoError(t, err)

			encodedJSON, err := test.agnostic.MarshalJSON()
			require.NoError(t, err)
			require.JSONEq(t, string(expectedJSON), string(encodedJSON))

			view, err := test.agnostic.ToView()
			require.NoError(t, err)
			require.Equal(t, test.view, view)
		})
	}
}

func TestSignedBeaconBlockHeaderVersioned(t *testing.T) {
	agnostic := &all.SignedBeaconBlockHeader{
		Version:   version.DataVersionPQ,
		Message:   &phase0.BeaconBlockHeader{Slot: 5},
		Signature: pq.XMSSSignature{0x01},
	}

	versioned, err := agnostic.ToVersioned()
	require.NoError(t, err)
	require.Equal(t, version.DataVersionPQ, versioned.Version)
	require.Equal(t, pq.XMSSSignature{0x01}, versioned.PQ.Signature)

	roundTripped := &all.SignedBeaconBlockHeader{}
	require.NoError(t, roundTripped.FromVersioned(versioned))
	require.Equal(t, agnostic, roundTripped)
}

func TestPubKeyVersioned(t *testing.T) {
	blsKey := phase0.BLSPubKey{0x01, 47: 0x02}
	xmssKey := pq.XMSSPubKey{0x03, 31: 0x04}

	tests := []struct {
		name      string
		versioned *spec.VersionedPubKey
		version   version.DataVersion
	}{
		{name: "BLS", versioned: &spec.VersionedPubKey{Version: spec.DataVersionGloas, BLS: &blsKey}, version: version.DataVersionGloas},
		{name: "XMSS", versioned: &spec.VersionedPubKey{Version: spec.DataVersionPQ, XMSS: &xmssKey}, version: version.DataVersionPQ},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			key := &all.PubKey{}
			require.NoError(t, key.FromVersioned(test.versioned))

			versioned, err := key.ToVersioned(test.version)
			require.NoError(t, err)
			require.Equal(t, test.versioned, versioned)
		})
	}

	require.Error(t, (&all.PubKey{}).FromVersioned(&spec.VersionedPubKey{}))
}
