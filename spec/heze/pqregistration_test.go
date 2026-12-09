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

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
)

func filledSlice(v byte, n int) []byte {
	out := make([]byte, n)
	for i := range out {
		out[i] = v
	}

	return out
}

func TestValidatorPQRegistrationRequest(t *testing.T) {
	req := &heze.ValidatorPQRegistrationRequest{}
	copy(req.SourceAddress[:], filledSlice(0x11, 20))
	copy(req.ValidatorPubkey[:], filledSlice(0x22, 48))
	copy(req.PQData[:], filledSlice(0x33, 64))

	sszData, err := req.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, sszData, 132)
	require.Equal(t, 132, req.SizeSSZ())

	var fromSSZ heze.ValidatorPQRegistrationRequest
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	require.Equal(t, req, &fromSSZ)

	rootA, err := req.HashTreeRoot()
	require.NoError(t, err)
	rootB, err := fromSSZ.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, rootA, rootB)

	jsonData, err := json.Marshal(req)
	require.NoError(t, err)
	require.Contains(t, string(jsonData), `"source_address":`)
	require.Contains(t, string(jsonData), `"validator_pubkey":`)
	require.Contains(t, string(jsonData), `"pq_data":`)

	var fromJSON heze.ValidatorPQRegistrationRequest
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	require.Equal(t, req, &fromJSON)

	yamlData, err := yaml.Marshal(req)
	require.NoError(t, err)

	var fromYAML heze.ValidatorPQRegistrationRequest
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, req, &fromYAML)
}

func TestValidatorPQRegistration(t *testing.T) {
	reg := &heze.ValidatorPQRegistration{
		ValidatorIndex: 42,
	}
	copy(reg.PQData[:], filledSlice(0x44, 64))

	sszData, err := reg.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, sszData, 72)
	require.Equal(t, 72, reg.SizeSSZ())

	var fromSSZ heze.ValidatorPQRegistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	require.Equal(t, reg, &fromSSZ)

	jsonData, err := json.Marshal(reg)
	require.NoError(t, err)
	require.Contains(t, string(jsonData), `"validator_index":"42"`)
	require.Contains(t, string(jsonData), `"pq_data":`)

	var fromJSON heze.ValidatorPQRegistration
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	require.Equal(t, reg, &fromJSON)

	yamlData, err := yaml.Marshal(reg)
	require.NoError(t, err)

	var fromYAML heze.ValidatorPQRegistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, reg, &fromYAML)
}

func TestBuilderPQRegistrationRequest(t *testing.T) {
	req := &heze.BuilderPQRegistrationRequest{}
	copy(req.SourceAddress[:], filledSlice(0x55, 20))
	copy(req.BuilderPubkey[:], filledSlice(0x66, 48))
	copy(req.PQData[:], filledSlice(0x77, 32))

	sszData, err := req.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, sszData, 100)
	require.Equal(t, 100, req.SizeSSZ())

	var fromSSZ heze.BuilderPQRegistrationRequest
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	require.Equal(t, req, &fromSSZ)

	jsonData, err := json.Marshal(req)
	require.NoError(t, err)
	require.Contains(t, string(jsonData), `"source_address":`)
	require.Contains(t, string(jsonData), `"builder_pubkey":`)
	require.Contains(t, string(jsonData), `"pq_data":`)

	var fromJSON heze.BuilderPQRegistrationRequest
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	require.Equal(t, req, &fromJSON)

	yamlData, err := yaml.Marshal(req)
	require.NoError(t, err)

	var fromYAML heze.BuilderPQRegistrationRequest
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, req, &fromYAML)
}

func TestBuilderPQRegistration(t *testing.T) {
	reg := &heze.BuilderPQRegistration{}
	copy(reg.BuilderPubkey[:], filledSlice(0x88, 48))
	copy(reg.PQData[:], filledSlice(0x99, 32))

	sszData, err := reg.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, sszData, 80)
	require.Equal(t, 80, reg.SizeSSZ())

	var fromSSZ heze.BuilderPQRegistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	require.Equal(t, reg, &fromSSZ)

	jsonData, err := json.Marshal(reg)
	require.NoError(t, err)
	require.Contains(t, string(jsonData), `"builder_pubkey":`)
	require.Contains(t, string(jsonData), `"pq_data":`)

	var fromJSON heze.BuilderPQRegistration
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	require.Equal(t, reg, &fromJSON)

	yamlData, err := yaml.Marshal(reg)
	require.NoError(t, err)

	var fromYAML heze.BuilderPQRegistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, reg, &fromYAML)
}

func TestExecutionRequestsAndEnvelopeRoundTrip(t *testing.T) {
	requests := &heze.ExecutionRequests{
		Deposits:        []*electra.DepositRequest{},
		Withdrawals:     []*electra.WithdrawalRequest{},
		Consolidations:  []*electra.ConsolidationRequest{},
		BuilderDeposits: []*gloas.BuilderDepositRequest{},
		BuilderExits:    []*gloas.BuilderExitRequest{},
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{
			{
				SourceAddress:   bellatrix.ExecutionAddress{0x01},
				ValidatorPubkey: phase0.BLSPubKey{0x02},
				PQData:          [64]byte{0x03},
			},
		},
		BuilderPQRegistrations: []*heze.BuilderPQRegistrationRequest{
			{
				SourceAddress: bellatrix.ExecutionAddress{0x04},
				BuilderPubkey: phase0.BLSPubKey{0x05},
				PQData:        [32]byte{0x06},
			},
		},
	}

	envelope := &heze.SignedExecutionPayloadEnvelope{
		Message: &heze.ExecutionPayloadEnvelope{
			Payload: &gloas.ExecutionPayload{
				BaseFeePerGas:   uint256.NewInt(1),
				ExtraData:       []byte{},
				Transactions:    []bellatrix.Transaction{},
				Withdrawals:     []*capella.Withdrawal{},
				BlockAccessList: gloas.BlockAccessList{},
			},
			ExecutionRequests:     requests,
			BuilderIndex:          7,
			BeaconBlockRoot:       phase0.Root{0x0a},
			ParentBeaconBlockRoot: phase0.Root{0x0b},
		},
		Signature: phase0.BLSSignature{0x0c},
	}

	wantRoot, err := envelope.HashTreeRoot()
	require.NoError(t, err)

	sszData, err := envelope.MarshalSSZ()
	require.NoError(t, err)

	var fromSSZ heze.SignedExecutionPayloadEnvelope
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	gotRoot, err := fromSSZ.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, wantRoot, gotRoot)
	require.Len(t, fromSSZ.Message.ExecutionRequests.ValidatorPQRegistrations, 1)
	require.Len(t, fromSSZ.Message.ExecutionRequests.BuilderPQRegistrations, 1)

	jsonData, err := json.Marshal(envelope)
	require.NoError(t, err)

	var fromJSON heze.SignedExecutionPayloadEnvelope
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	gotRoot, err = fromJSON.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, wantRoot, gotRoot)

	yamlData, err := yaml.Marshal(envelope)
	require.NoError(t, err)

	var fromYAML heze.SignedExecutionPayloadEnvelope
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	gotRoot, err = fromYAML.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, wantRoot, gotRoot)

	// Confirm empty Heze ExecutionRequests root differs from empty Gloas ExecutionRequests root
	// because active_fields changes from width=5 (0x1f) to width=7 (0x7f).
	emptyHezeRoot, err := (&heze.ExecutionRequests{}).HashTreeRoot()
	require.NoError(t, err)
	emptyGloasRoot, err := (&gloas.ExecutionRequests{}).HashTreeRoot()
	require.NoError(t, err)
	require.NotEqual(t, emptyGloasRoot, emptyHezeRoot)
}

func TestEIP8483HashTreeRoots(t *testing.T) {
	vreq := &heze.ValidatorPQRegistrationRequest{}
	copy(vreq.SourceAddress[:], filledSlice(0x11, 20))
	copy(vreq.ValidatorPubkey[:], filledSlice(0x22, 48))
	copy(vreq.PQData[:], filledSlice(0x33, 64))

	vreg := &heze.ValidatorPQRegistration{ValidatorIndex: 42}
	copy(vreg.PQData[:], filledSlice(0x44, 64))

	breq := &heze.BuilderPQRegistrationRequest{}
	copy(breq.SourceAddress[:], filledSlice(0x55, 20))
	copy(breq.BuilderPubkey[:], filledSlice(0x66, 48))
	copy(breq.PQData[:], filledSlice(0x77, 32))

	breg := &heze.BuilderPQRegistration{}
	copy(breg.BuilderPubkey[:], filledSlice(0x88, 48))
	copy(breg.PQData[:], filledSlice(0x99, 32))

	emptyReqs := &heze.ExecutionRequests{}
	popReqs := &heze.ExecutionRequests{
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{vreq},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{breq},
	}

	cases := []struct {
		name     string
		hashRoot func() ([32]byte, error)
		wantHex  string
	}{
		{"ValidatorPQRegistrationRequest", vreq.HashTreeRoot, "1dce550bc4891175fbf8219d599b2cc01bd587015d8c1c57fa8333e38a1b77ac"},
		{"ValidatorPQRegistration", vreg.HashTreeRoot, "3920cd2f5282b3367cfcc2904d31ffcb3a5c0dc1be3d7bca98b22f575a6f53fe"},
		{"BuilderPQRegistrationRequest", breq.HashTreeRoot, "50516ad2bc6dbd428bd53fd1740b92db0df18cdac412994e071fcb15feaa23e1"},
		{"BuilderPQRegistration", breg.HashTreeRoot, "140098699ffa1c03075c140c9d4f815e9ab0823a370d55fb8e2fb661f1cc8aed"},
		{"EmptyExecutionRequests", emptyReqs.HashTreeRoot, "0b80410cfa53bcf5287d3c0fe0a5aed81982300c242b365a7bb2ee5af2a5c661"},
		{"PopulatedExecutionRequests", popReqs.HashTreeRoot, "6390959c777cf2e77b9b25c2e4515cea9c01f1cdd67e7829f3daded3b19b83bb"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := tc.hashRoot()
			require.NoError(t, err)
			require.Equal(t, tc.wantHex, hex.EncodeToString(got[:]))
		})
	}
}

func TestExecutionRequestsMarshalJSONEmptySlices(t *testing.T) {
	encoded, err := json.Marshal(&heze.ExecutionRequests{})
	require.NoError(t, err)

	var fields map[string]json.RawMessage
	require.NoError(t, json.Unmarshal(encoded, &fields))

	for _, key := range []string{
		"deposits",
		"withdrawals",
		"consolidations",
		"builder_deposits",
		"builder_exits",
		"validator_pq_registrations",
		"builder_pq_registrations",
	} {
		require.Equal(t, "[]", string(fields[key]), "field %s should marshal nil slice as []", key)
	}
}

func TestEmptyExecutionRequestsDistinctHTRAndRoundTrip(t *testing.T) {
	emptyHeze := &heze.ExecutionRequests{}
	emptyGloas := &gloas.ExecutionRequests{}

	hezeRoot, err := emptyHeze.HashTreeRoot()
	require.NoError(t, err)
	gloasRoot, err := emptyGloas.HashTreeRoot()
	require.NoError(t, err)
	// Active progressive-container field count differs (7 active fields vs 5).
	require.NotEqual(t, gloasRoot, hezeRoot)

	sszData, err := emptyHeze.MarshalSSZ()
	require.NoError(t, err)
	require.Len(t, sszData, emptyHeze.SizeSSZ())

	var fromSSZ heze.ExecutionRequests
	require.NoError(t, fromSSZ.UnmarshalSSZ(sszData))
	gotRoot, err := fromSSZ.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, hezeRoot, gotRoot)

	jsonData, err := json.Marshal(emptyHeze)
	require.NoError(t, err)

	var fromJSON heze.ExecutionRequests
	require.NoError(t, json.Unmarshal(jsonData, &fromJSON))
	gotRoot, err = fromJSON.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, hezeRoot, gotRoot)

	yamlData, err := yaml.Marshal(emptyHeze)
	require.NoError(t, err)

	var fromYAML heze.ExecutionRequests
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	gotRoot, err = fromYAML.HashTreeRoot()
	require.NoError(t, err)
	require.Equal(t, hezeRoot, gotRoot)
}
