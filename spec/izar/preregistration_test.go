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
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

func TestValidatorPreregistrationExpiryEpoch(t *testing.T) {
	prereg := &izar.ValidatorPreregistration{
		WithdrawalCredentials: filled(2, 32),
		ExpiryEpoch:           8192,
	}
	copy(prereg.PublicKey[:], filled(1, izar.XMSSPubKeySize))
	copy(prereg.VRFRoot[:], filled(3, izar.VRFRootSize))

	data, err := json.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(data), `"expiry_epoch":"8192"`)
	require.NotContains(t, string(data), "expiry_slot")

	var fromJSON izar.ValidatorPreregistration
	require.NoError(t, json.Unmarshal(data, &fromJSON))
	require.Equal(t, prereg, &fromJSON)

	yamlData, err := yaml.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(yamlData), "expiry_epoch: 8192")

	var fromYAML izar.ValidatorPreregistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, prereg, &fromYAML)

	ssz, err := prereg.MarshalSSZ()
	require.NoError(t, err)

	var fromSSZ izar.ValidatorPreregistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(ssz))
	require.Equal(t, prereg, &fromSSZ)
}

func TestBuilderPreregistrationExpiryEpoch(t *testing.T) {
	prereg := &izar.BuilderPreregistration{
		WithdrawalCredentials: filled(2, 32),
		ExpiryEpoch:           8192,
	}
	copy(prereg.PublicKey[:], filled(1, izar.XMSSPubKeySize))

	data, err := json.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(data), `"expiry_epoch":"8192"`)
	require.NotContains(t, string(data), "expiry_slot")

	var fromJSON izar.BuilderPreregistration
	require.NoError(t, json.Unmarshal(data, &fromJSON))
	require.Equal(t, prereg, &fromJSON)

	yamlData, err := yaml.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(yamlData), "expiry_epoch: 8192")

	var fromYAML izar.BuilderPreregistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, prereg, &fromYAML)

	ssz, err := prereg.MarshalSSZ()
	require.NoError(t, err)

	var fromSSZ izar.BuilderPreregistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(ssz))
	require.Equal(t, prereg, &fromSSZ)
}
