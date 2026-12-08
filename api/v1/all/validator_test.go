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

package all_test

import (
	"encoding/json"
	"testing"

	apiv1all "github.com/ethpandaops/go-eth2-client/api/v1/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	"github.com/stretchr/testify/require"
)

func TestValidatorJSON(t *testing.T) {
	blsValidator := &phase0.Validator{
		PublicKey:             phase0.BLSPubKey{0x01},
		WithdrawalCredentials: make([]byte, 32),
		EffectiveBalance:      32000000000,
	}
	pqValidator := &pq.Validator{
		PublicKey:             pq.XMSSPubKey{0x02},
		VRFRoot:               phase0.Root{0x03},
		WithdrawalCredentials: make([]byte, 32),
		EffectiveBalance:      32000000000,
	}

	tests := []struct {
		name      string
		validator any
		version   version.DataVersion
		vrfRoot   phase0.Root
		keyPrefix byte
	}{
		{name: "Phase0", validator: blsValidator, version: version.DataVersionPhase0, keyPrefix: 0x01},
		{name: "PQ", validator: pqValidator, version: version.DataVersionPQ, vrfRoot: phase0.Root{0x03}, keyPrefix: 0x02},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(map[string]any{
				"index":     "5",
				"balance":   "32000000000",
				"status":    "active_ongoing",
				"validator": test.validator,
			})
			require.NoError(t, err)

			validator := &apiv1all.Validator{}
			require.NoError(t, json.Unmarshal(input, validator))
			require.Equal(t, phase0.ValidatorIndex(5), validator.Index)
			require.Equal(t, test.version, validator.Validator.Version)
			require.Equal(t, test.vrfRoot, validator.Validator.VRFRoot)
			require.Equal(t, test.keyPrefix, validator.Validator.PublicKey[0])

			output, err := json.Marshal(validator)
			require.NoError(t, err)
			require.JSONEq(t, string(input), string(output))

			versioned, err := validator.ToVersioned()
			require.NoError(t, err)
			require.Equal(t, test.version, versioned.Validator.Version)

			roundTripped := &apiv1all.Validator{}
			require.NoError(t, roundTripped.FromVersioned(versioned))
			require.Equal(t, validator, roundTripped)
		})
	}
}
