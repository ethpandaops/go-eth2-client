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
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/goccy/go-yaml"
	"github.com/golang/snappy"
	clone "github.com/huandu/go-clone/generic"
	"github.com/pk910/dynamic-ssz/sszutils"
	require "github.com/stretchr/testify/require"
)

// TestConsensusSpec tests the types against the Ethereum consensus spec tests.
func TestConsensusSpec(t *testing.T) {
	if os.Getenv("CONSENSUS_SPEC_TESTS_DIR") == "" {
		t.Skip("CONSENSUS_SPEC_TESTS_DIR not supplied, not running spec tests")
	}

	tests := []struct {
		name string
		s    any
	}{
		{
			name: "Attestation",
			s:    &pq.Attestation{},
		},
		{
			name: "AttestationData",
			s:    &phase0.AttestationData{},
		},
		{
			name: "AttesterSlashing",
			s:    &pq.AttesterSlashing{},
		},
		{
			name: "AttestingSet",
			s:    &pq.AttestingSet{},
		},
		{
			name: "BeaconBlock",
			s:    &pq.BeaconBlock{},
		},
		{
			name: "BeaconBlockBody",
			s:    &pq.BeaconBlockBody{},
		},
		{
			name: "BeaconBlockHeader",
			s:    &phase0.BeaconBlockHeader{},
		},
		{
			name: "BeaconState",
			s:    &pq.BeaconState{},
		},
		{
			name: "Builder",
			s:    &izar.Builder{},
		},
		{
			name: "BuilderDepositRequest",
			s:    &gloas.BuilderDepositRequest{},
		},
		{
			name: "BuilderExitRequest",
			s:    &gloas.BuilderExitRequest{},
		},
		{
			name: "BuilderPendingPayment",
			s:    &gloas.BuilderPendingPayment{},
		},
		{
			name: "BuilderPendingWithdrawal",
			s:    &gloas.BuilderPendingWithdrawal{},
		},
		{
			name: "BuilderPQRegistrationRequest",
			s:    &heze.BuilderPQRegistrationRequest{},
		},
		{
			name: "BuilderPreregistration",
			s:    &izar.BuilderPreregistration{},
		},
		{
			name: "BuilderPreregistrationRequest",
			s:    &izar.BuilderPreregistrationRequest{},
		},
		{
			name: "Checkpoint",
			s:    &phase0.Checkpoint{},
		},
		{
			name: "ConsolidationRequest",
			s:    &electra.ConsolidationRequest{},
		},
		{
			name: "DepositData",
			s:    &phase0.DepositData{},
		},
		{
			name: "DepositMessage",
			s:    &phase0.DepositMessage{},
		},
		{
			name: "DepositRequest",
			s:    &electra.DepositRequest{},
		},
		{
			name: "ExecutionPayload",
			s:    &gloas.ExecutionPayload{},
		},
		{
			name: "ExecutionPayloadBid",
			s:    &gloas.ExecutionPayloadBid{},
		},
		{
			name: "ExecutionPayloadEnvelope",
			s:    &izar.ExecutionPayloadEnvelope{},
		},
		{
			name: "ExecutionRequests",
			s:    &izar.ExecutionRequests{},
		},
		{
			name: "Fork",
			s:    &phase0.Fork{},
		},
		{
			name: "ForkData",
			s:    &phase0.ForkData{},
		},
		{
			name: "HistoricalSummary",
			s:    &capella.HistoricalSummary{},
		},
		{
			name: "IndexedAttestation",
			s:    &pq.IndexedAttestation{},
		},
		{
			name: "PayloadAttestationData",
			s:    &gloas.PayloadAttestationData{},
		},
		{
			name: "PayloadAttestationMessage",
			s:    &izar.PayloadAttestationMessage{},
		},
		{
			name: "PendingConsolidation",
			s:    &electra.PendingConsolidation{},
		},
		{
			name: "PendingDeposit",
			s:    &electra.PendingDeposit{},
		},
		{
			name: "PendingPartialWithdrawal",
			s:    &electra.PendingPartialWithdrawal{},
		},
		{
			name: "ProposerPreferences",
			s:    &gloas.ProposerPreferences{},
		},
		{
			name: "ProposerSlashing",
			s:    &izar.ProposerSlashing{},
		},
		{
			name: "SignedBeaconBlock",
			s:    &pq.SignedBeaconBlock{},
		},
		{
			name: "SignedBeaconBlockHeader",
			s:    &izar.SignedBeaconBlockHeader{},
		},
		{
			name: "SignedExecutionPayloadBid",
			s:    &izar.SignedExecutionPayloadBid{},
		},
		{
			name: "SignedExecutionPayloadEnvelope",
			s:    &izar.SignedExecutionPayloadEnvelope{},
		},
		{
			name: "SignedProposerPreferences",
			s:    &izar.SignedProposerPreferences{},
		},
		{
			name: "SetSweepThresholdRequest",
			s:    &izar.SetSweepThresholdRequest{},
		},
		{
			name: "SingleAttestation",
			s:    &izar.SingleAttestation{},
		},
		{
			name: "Validator",
			s:    &izar.Validator{},
		},
		{
			name: "ValidatorPQRegistrationRequest",
			s:    &heze.ValidatorPQRegistrationRequest{},
		},
		{
			name: "ValidatorPreregistration",
			s:    &izar.ValidatorPreregistration{},
		},
		{
			name: "ValidatorPreregistrationRequest",
			s:    &izar.ValidatorPreregistrationRequest{},
		},
		{
			name: "VoluntaryExitRequest",
			s:    &izar.VoluntaryExitRequest{},
		},
		{
			name: "Withdrawal",
			s:    &capella.Withdrawal{},
		},
		{
			name: "WithdrawalRequest",
			s:    &electra.WithdrawalRequest{},
		},
	}

	baseDir := filepath.Join(os.Getenv("CONSENSUS_SPEC_TESTS_DIR"), "tests", "mainnet", "pq", "ssz_static")
	for _, test := range tests {
		dir := filepath.Join(baseDir, test.name, "ssz_random")
		require.NoError(t, filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
			if path == dir {
				// Only interested in subdirectories.
				return nil
			}
			require.NoError(t, err)
			if info.IsDir() {
				t.Run(fmt.Sprintf("%s/%s", test.name, info.Name()), func(t *testing.T) {
					s1 := clone.Clone(test.s)
					// Obtain the struct from the YAML.
					specYAML, err := os.ReadFile(filepath.Join(path, "value.yaml"))
					require.NoError(t, err)
					require.NoError(t, yaml.Unmarshal(specYAML, s1))
					// Confirm we can return to the YAML.
					remarshalledSpecYAML, err := yaml.Marshal(s1)
					require.NoError(t, err)
					require.YAMLEq(t, testYAMLFormat(specYAML), testYAMLFormat(remarshalledSpecYAML))

					// Obtain the struct from the SSZ.
					s2 := clone.Clone(test.s)
					compressedSpecSSZ, err := os.ReadFile(filepath.Join(path, "serialized.ssz_snappy"))
					require.NoError(t, err)
					var specSSZ []byte
					specSSZ, err = snappy.Decode(specSSZ, compressedSpecSSZ)
					require.NoError(t, err)
					require.NoError(t, s2.(sszutils.FastsszUnmarshaler).UnmarshalSSZ(specSSZ))
					// Confirm we can return to the SSZ.
					remarshalledSpecSSZ, err := s2.(sszutils.FastsszMarshaler).MarshalSSZ()
					require.NoError(t, err)
					require.Equal(t, specSSZ, remarshalledSpecSSZ)

					// Obtain the hash tree root from the YAML.
					specYAMLRoot, err := os.ReadFile(filepath.Join(path, "roots.yaml"))
					require.NoError(t, err)
					// Confirm we calculate the same root.
					generatedRootBytes, err := s2.(sszutils.FastsszHashRoot).HashTreeRoot()
					require.NoError(t, err)
					generatedRoot := fmt.Sprintf("{root: '%#x'}\n", string(generatedRootBytes[:]))
					require.YAMLEq(t, string(specYAMLRoot), generatedRoot)
				})
			}

			return nil
		}))
	}
}

// TestConsensusSpecLimits tests the list limits of the types against the ssz_limit suite of the
// Ethereum consensus spec tests: a list filled to its limit must decode, and one over it must not.
// It covers the containers whose lists are declared in this package.
func TestConsensusSpecLimits(t *testing.T) {
	if os.Getenv("CONSENSUS_SPEC_TESTS_DIR") == "" {
		t.Skip("CONSENSUS_SPEC_TESTS_DIR not supplied, not running spec tests")
	}

	tests := []struct {
		name string
		s    any
	}{
		{
			name: "Attestation",
			s:    &pq.Attestation{},
		},
		{
			name: "AttestingSet",
			s:    &pq.AttestingSet{},
		},
		{
			name: "BeaconBlockBody",
			s:    &pq.BeaconBlockBody{},
		},
		{
			name: "BeaconState",
			s:    &pq.BeaconState{},
		},
		{
			name: "ExecutionRequests",
			s:    &izar.ExecutionRequests{},
		},
		{
			name: "IndexedAttestation",
			s:    &pq.IndexedAttestation{},
		},
	}

	baseDir := filepath.Join(os.Getenv("CONSENSUS_SPEC_TESTS_DIR"), "tests", "mainnet", "pq", "ssz_static")
	for _, test := range tests {
		dir := filepath.Join(baseDir, test.name, "ssz_limit")
		entries, err := os.ReadDir(dir)
		require.NoError(t, err)
		require.NotEmpty(t, entries)

		for _, entry := range entries {
			if !entry.IsDir() {
				continue
			}

			t.Run(fmt.Sprintf("%s/%s", test.name, entry.Name()), func(t *testing.T) {
				path := filepath.Join(dir, entry.Name())

				// A case without metadata is valid.
				meta := struct {
					Valid bool `yaml:"valid"`
				}{Valid: true}
				metaYAML, err := os.ReadFile(filepath.Join(path, "meta.yaml"))
				if !os.IsNotExist(err) {
					require.NoError(t, err)
					require.NoError(t, yaml.Unmarshal(metaYAML, &meta))
				}

				compressedSpecSSZ, err := os.ReadFile(filepath.Join(path, "serialized.ssz_snappy"))
				require.NoError(t, err)
				var specSSZ []byte
				specSSZ, err = snappy.Decode(specSSZ, compressedSpecSSZ)
				require.NoError(t, err)

				s := clone.Clone(test.s)
				err = s.(sszutils.FastsszUnmarshaler).UnmarshalSSZ(specSSZ)
				if !meta.Valid {
					require.Error(t, err)

					return
				}
				require.NoError(t, err)

				// Confirm we can return to the SSZ.
				remarshalledSpecSSZ, err := s.(sszutils.FastsszMarshaler).MarshalSSZ()
				require.NoError(t, err)
				require.Equal(t, specSSZ, remarshalledSpecSSZ)

				// Confirm we calculate the same root.
				specYAMLRoot, err := os.ReadFile(filepath.Join(path, "roots.yaml"))
				require.NoError(t, err)
				generatedRootBytes, err := s.(sszutils.FastsszHashRoot).HashTreeRoot()
				require.NoError(t, err)
				generatedRoot := fmt.Sprintf("{root: '%#x'}\n", string(generatedRootBytes[:]))
				require.YAMLEq(t, string(specYAMLRoot), generatedRoot)
			})
		}
	}
}

func testYAMLFormat(input []byte) string {
	val := make(map[string]any)
	if err := yaml.UnmarshalWithOptions(input, &val, yaml.UseOrderedMap()); err != nil {
		panic(err)
	}

	res, err := yaml.MarshalWithOptions(normalizeVectorNumbers(val), yaml.Flow(true))
	if err != nil {
		panic(err)
	}

	replacements := [][][]byte{
		{[]byte(`"`), []byte(`'`)},
		// Field 'extra_data' in ExecutionPayloadHeader/case_1 has a non-standard format, fix here.
		{[]byte(`extra_data: 0,`), []byte(`extra_data: '0x',`)},
	}
	for _, replacement := range replacements {
		res = bytes.ReplaceAll(res, replacement[0], replacement[1])
	}

	return string(bytes.ToLower(res))
}

// normalizeVectorNumbers renders every integer as a string.  The spec vectors
// write integers bare, while upstream's Gloas types marshal them quoted; both
// decode to the same value.
func normalizeVectorNumbers(value any) any {
	switch v := value.(type) {
	case map[string]any:
		for key, item := range v {
			v[key] = normalizeVectorNumbers(item)
		}
	case yaml.MapSlice:
		for i := range v {
			v[i].Value = normalizeVectorNumbers(v[i].Value)
		}
	case []any:
		for i, item := range v {
			v[i] = normalizeVectorNumbers(item)
		}
	case int, int64, uint, uint64:
		return fmt.Sprint(value)
	}

	return value
}
