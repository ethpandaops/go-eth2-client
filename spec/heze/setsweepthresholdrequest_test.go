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

package heze_test

import (
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

func TestSetSweepThresholdRequest(t *testing.T) {
	req := &heze.SetSweepThresholdRequest{Threshold: 64_000_000_000}
	copy(req.SourceAddress[:], filledSlice(0xaa, 20))
	copy(req.ValidatorPubkey[:], filledSlice(0xbb, 48))

	encoded, err := req.MarshalSSZ()
	require.NoError(t, err)
	require.Equal(
		t,
		"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"+
			"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"+
			"0080b2e60e000000",
		hex.EncodeToString(encoded),
	)

	fromSSZ := &heze.SetSweepThresholdRequest{}
	require.NoError(t, fromSSZ.UnmarshalSSZ(encoded))
	require.Equal(t, req, fromSSZ)

	asJSON, err := json.Marshal(req)
	require.NoError(t, err)
	require.JSONEq(
		t,
		`{"source_address":"0xaAaAaAaaAaAaAaaAaAAAAAAAAaaaAaAaAaaAaaAa",`+
			`"validator_pubkey":"0xbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb",`+
			`"threshold":"64000000000"}`,
		string(asJSON),
	)

	fromJSON := &heze.SetSweepThresholdRequest{}
	require.NoError(t, json.Unmarshal(asJSON, fromJSON))
	require.Equal(t, req, fromJSON)

	asYAML, err := yaml.Marshal(req)
	require.NoError(t, err)

	fromYAML := &heze.SetSweepThresholdRequest{}
	require.NoError(t, yaml.Unmarshal(asYAML, fromYAML))
	require.Equal(t, req, fromYAML)

	require.Error(t, json.Unmarshal([]byte(`{"source_address":"0xaa","validator_pubkey":"0xbb","threshold":"1"}`), fromJSON))
	require.Error(t, json.Unmarshal([]byte(`{"validator_pubkey":"0xbb","threshold":"1"}`), fromJSON))
}

func TestExecutionRequestsSweepThresholds(t *testing.T) {
	req := &heze.SetSweepThresholdRequest{Threshold: 32_000_000_000}
	copy(req.ValidatorPubkey[:], filledSlice(0x01, 48))
	requests := &heze.ExecutionRequests{SweepThresholds: []*heze.SetSweepThresholdRequest{req}}

	encoded, err := requests.MarshalSSZ()
	require.NoError(t, err)

	fromSSZ := &heze.ExecutionRequests{}
	require.NoError(t, fromSSZ.UnmarshalSSZ(encoded))
	require.Equal(t, requests.SweepThresholds, fromSSZ.SweepThresholds)

	asJSON, err := json.Marshal(requests)
	require.NoError(t, err)

	fromJSON := &heze.ExecutionRequests{}
	require.NoError(t, json.Unmarshal(asJSON, fromJSON))
	require.Equal(t, requests.SweepThresholds, fromJSON.SweepThresholds)

	require.ErrorContains(
		t,
		json.Unmarshal([]byte(`{"deposits":[],"withdrawals":[],"consolidations":[],"builder_deposits":[],"builder_exits":[],`+
			`"validator_pq_registrations":[],"builder_pq_registrations":[],"sweep_thresholds":[null]}`), fromJSON),
		"sweep thresholds entry 0 missing",
	)

	versioned := &spec.VersionedExecutionRequests{Version: spec.DataVersionHeze, Heze: requests}
	got, err := versioned.SweepThresholds()
	require.NoError(t, err)
	require.Equal(t, requests.SweepThresholds, got)

	gloasRequests := &spec.VersionedExecutionRequests{Version: spec.DataVersionGloas, Gloas: &gloas.ExecutionRequests{}}
	_, err = gloasRequests.SweepThresholds()
	require.ErrorContains(t, err, "not present before heze")

	pqRequests := &spec.VersionedExecutionRequests{Version: spec.DataVersionPQ}
	_, err = pqRequests.SweepThresholds()
	require.ErrorContains(t, err, "not present in pq")

	missing := &spec.VersionedExecutionRequests{Version: spec.DataVersionHeze}
	_, err = missing.SweepThresholds()
	require.ErrorContains(t, err, "no heze execution requests")
}
