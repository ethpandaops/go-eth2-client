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

package eventtopic_test

import (
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/internal/eventtopic"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/stretchr/testify/require"
)

// TestDecodeHeze confirms that a Gloas topic takes Heze events, which carry the
// Gloas containers, and that a topic of another fork does not.
func TestDecodeHeze(t *testing.T) {
	message := &gloas.PayloadAttestationMessage{
		ValidatorIndex: 123,
		Data:           &gloas.PayloadAttestationData{Slot: 10},
	}
	bare, err := json.Marshal(message)
	require.NoError(t, err)

	wrapped, err := json.Marshal(map[string]any{"version": "heze", "data": json.RawMessage(bare)})
	require.NoError(t, err)

	tests := []struct {
		name    string
		version spec.DataVersion
		err     string
	}{
		{name: "GloasTopic", version: spec.DataVersionGloas},
		{name: "HezeTopic", version: spec.DataVersionHeze},
		{
			name:    "FuluTopic",
			version: spec.DataVersionFulu,
			err:     `unsupported version "heze" for payload_attestation_message event`,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			topic := eventtopic.NewVersioned[gloas.PayloadAttestationMessage]("payload_attestation_message", test.version)

			data, err := topic.Decode(wrapped)
			if test.err != "" {
				require.EqualError(t, err, test.err)

				return
			}

			require.NoError(t, err)
			require.Equal(t, message, data)
		})
	}
}
