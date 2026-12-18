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

	apiv1all "github.com/ethpandaops/go-eth2-client/api/v1/all"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	"github.com/stretchr/testify/require"
)

func TestBeaconBlockHeaderJSON(t *testing.T) {
	message := &phase0.BeaconBlockHeader{Slot: 5, ProposerIndex: 7}

	tests := []struct {
		name    string
		header  any
		version version.DataVersion
	}{
		{
			name:    "Phase0",
			header:  &phase0.SignedBeaconBlockHeader{Message: message, Signature: phase0.BLSSignature{0x01}},
			version: version.DataVersionPhase0,
		},
		{
			name:    "Izar",
			header:  &izar.SignedBeaconBlockHeader{Message: message, Signature: izar.XMSSSignature{0x01}},
			version: version.DataVersionIzar,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			input, err := json.Marshal(map[string]any{
				"root":      phase0.Root{0x02},
				"canonical": true,
				"header":    test.header,
			})
			require.NoError(t, err)

			header := &apiv1all.BeaconBlockHeader{}
			require.NoError(t, json.Unmarshal(input, header))
			require.Equal(t, phase0.Root{0x02}, header.Root)
			require.True(t, header.Canonical)
			require.Equal(t, test.version, header.Header.Version)
			require.Equal(t, message, header.Header.Message)

			output, err := json.Marshal(header)
			require.NoError(t, err)
			require.JSONEq(t, string(input), string(output))

			versioned, err := header.ToVersioned()
			require.NoError(t, err)
			require.Equal(t, test.version, versioned.Header.Version)

			roundTripped := &apiv1all.BeaconBlockHeader{}
			require.NoError(t, roundTripped.FromVersioned(versioned))
			require.Equal(t, header, roundTripped)
		})
	}
}
