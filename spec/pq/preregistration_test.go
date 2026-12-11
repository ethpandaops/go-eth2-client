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

package pq_test

import (
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/goccy/go-yaml"
	"github.com/stretchr/testify/require"
)

func TestValidatorPreregistrationExpiryEpoch(t *testing.T) {
	prereg := &pq.ValidatorPreregistration{
		WithdrawalCredentials: filled(2, 32),
		ExpiryEpoch:           8192,
	}
	copy(prereg.PublicKey[:], filled(1, pq.XMSSPubKeySize))
	copy(prereg.VRFRoot[:], filled(3, pq.VRFRootSize))

	data, err := json.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(data), `"expiry_epoch":"8192"`)
	require.NotContains(t, string(data), "expiry_slot")

	var fromJSON pq.ValidatorPreregistration
	require.NoError(t, json.Unmarshal(data, &fromJSON))
	require.Equal(t, prereg, &fromJSON)

	yamlData, err := yaml.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(yamlData), "expiry_epoch: 8192")

	var fromYAML pq.ValidatorPreregistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, prereg, &fromYAML)

	ssz, err := prereg.MarshalSSZ()
	require.NoError(t, err)

	var fromSSZ pq.ValidatorPreregistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(ssz))
	require.Equal(t, prereg, &fromSSZ)
}

func TestBuilderPreregistrationExpiryEpoch(t *testing.T) {
	prereg := &pq.BuilderPreregistration{
		WithdrawalCredentials: filled(2, 32),
		ExpiryEpoch:           8192,
	}
	copy(prereg.PublicKey[:], filled(1, pq.XMSSPubKeySize))

	data, err := json.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(data), `"expiry_epoch":"8192"`)
	require.NotContains(t, string(data), "expiry_slot")

	var fromJSON pq.BuilderPreregistration
	require.NoError(t, json.Unmarshal(data, &fromJSON))
	require.Equal(t, prereg, &fromJSON)

	yamlData, err := yaml.Marshal(prereg)
	require.NoError(t, err)
	require.Contains(t, string(yamlData), "expiry_epoch: 8192")

	var fromYAML pq.BuilderPreregistration
	require.NoError(t, yaml.Unmarshal(yamlData, &fromYAML))
	require.Equal(t, prereg, &fromYAML)

	ssz, err := prereg.MarshalSSZ()
	require.NoError(t, err)

	var fromSSZ pq.BuilderPreregistration
	require.NoError(t, fromSSZ.UnmarshalSSZ(ssz))
	require.Equal(t, prereg, &fromSSZ)
}
