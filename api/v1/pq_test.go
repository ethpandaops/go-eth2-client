// Copyright © 2020 - 2024 Attestant Limited.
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

package v1_test

import (
	"encoding/json"
	"fmt"
	"testing"

	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/stretchr/testify/require"
)

func TestPQDutyJSON(t *testing.T) {
	key := fmt.Sprintf("%#x", pq.XMSSPubKey{0x02})

	attester := fmt.Sprintf(`{"pubkey":"%s","slot":"9","validator_index":"4","committee_index":"1",`+
		`"committee_length":"8","committees_at_slot":"2","validator_committee_index":"3"}`, key)
	attesterDuty := &apiv1.AttesterDuty{}
	require.NoError(t, json.Unmarshal([]byte(attester), attesterDuty))
	require.Equal(t, spec.DataVersionPQ, attesterDuty.PubKey.Version)

	xmssKey, err := attesterDuty.PubKey.XMSSPubKey()
	require.NoError(t, err)
	require.Equal(t, pq.XMSSPubKey{0x02}, xmssKey)

	_, err = attesterDuty.PubKey.BLSPubKey()
	require.Error(t, err)

	output, err := json.Marshal(attesterDuty)
	require.NoError(t, err)
	require.JSONEq(t, attester, string(output))

	duty := fmt.Sprintf(`{"pubkey":"%s","slot":"9","validator_index":"4"}`, key)

	proposerDuty := &apiv1.ProposerDuty{}
	require.NoError(t, json.Unmarshal([]byte(duty), proposerDuty))
	require.Equal(t, spec.DataVersionPQ, proposerDuty.PubKey.Version)

	output, err = json.Marshal(proposerDuty)
	require.NoError(t, err)
	require.JSONEq(t, duty, string(output))

	ptcDuty := &apiv1.PTCDuty{}
	require.NoError(t, json.Unmarshal([]byte(duty), ptcDuty))
	require.Equal(t, spec.DataVersionPQ, ptcDuty.PubKey.Version)

	output, err = json.Marshal(ptcDuty)
	require.NoError(t, err)
	require.JSONEq(t, duty, string(output))
}

func TestPQValidatorJSON(t *testing.T) {
	input, err := json.Marshal(map[string]any{
		"index":   "5",
		"balance": "32000000000",
		"status":  "active_ongoing",
		"validator": &pq.Validator{
			PublicKey:             pq.XMSSPubKey{0x02},
			VRFRoot:               phase0.Root{0x03},
			WithdrawalCredentials: make([]byte, 32),
			ExitEpoch:             7,
		},
	})
	require.NoError(t, err)

	validator := &apiv1.Validator{}
	require.NoError(t, json.Unmarshal(input, validator))
	require.Equal(t, spec.DataVersionPQ, validator.Validator.Version)

	vrfRoot, err := validator.Validator.VRFRoot()
	require.NoError(t, err)
	require.Equal(t, phase0.Root{0x03}, vrfRoot)

	pubKey, err := validator.Validator.PublicKey()
	require.NoError(t, err)
	require.Equal(t, spec.DataVersionPQ, pubKey.Version)
	require.Equal(t, pq.XMSSPubKey{0x02}, *pubKey.XMSS)

	_, err = validator.PubKey(t.Context())
	require.Error(t, err)

	balance := phase0.Gwei(32000000000)
	require.Equal(t, apiv1.ValidatorStateActiveExiting,
		apiv1.VersionedValidatorToState(validator.Validator, &balance, 3, phase0.Epoch(^uint64(0))))

	output, err := json.Marshal(validator)
	require.NoError(t, err)
	require.JSONEq(t, string(input), string(output))
}

func TestPQBeaconBlockHeaderJSON(t *testing.T) {
	input, err := json.Marshal(map[string]any{
		"root":      phase0.Root{0x02},
		"canonical": true,
		"header": &pq.SignedBeaconBlockHeader{
			Message:   &phase0.BeaconBlockHeader{Slot: 5},
			Signature: pq.XMSSSignature{0x01},
		},
	})
	require.NoError(t, err)

	header := &apiv1.BeaconBlockHeader{}
	require.NoError(t, json.Unmarshal(input, header))
	require.Equal(t, spec.DataVersionPQ, header.Header.Version)

	message, err := header.Header.Message()
	require.NoError(t, err)
	require.Equal(t, phase0.Slot(5), message.Slot)

	output, err := json.Marshal(header)
	require.NoError(t, err)
	require.JSONEq(t, string(input), string(output))
}
