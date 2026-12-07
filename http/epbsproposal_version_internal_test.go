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

package http

import (
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

// TestEPBSProposalVersion covers the fork named in a block-production request:
// Heze from its fork epoch onwards, and Gloas whenever that cannot be told.
func TestEPBSProposalVersion(t *testing.T) {
	farFuture := ^uint64(0)

	tests := []struct {
		name     string
		spec     map[string]any
		slot     phase0.Slot
		expected spec.DataVersion
	}{
		{
			name:     "NoHezeForkEpoch",
			spec:     map[string]any{"SLOTS_PER_EPOCH": uint64(32)},
			slot:     640,
			expected: spec.DataVersionGloas,
		},
		{
			name:     "NoSlotsPerEpoch",
			spec:     map[string]any{"HEZE_FORK_EPOCH": uint64(10)},
			slot:     640,
			expected: spec.DataVersionGloas,
		},
		{
			name:     "ZeroSlotsPerEpoch",
			spec:     map[string]any{"HEZE_FORK_EPOCH": uint64(0), "SLOTS_PER_EPOCH": uint64(0)},
			slot:     640,
			expected: spec.DataVersionGloas,
		},
		{
			name:     "HezeNotScheduled",
			spec:     map[string]any{"HEZE_FORK_EPOCH": farFuture, "SLOTS_PER_EPOCH": uint64(32)},
			slot:     640,
			expected: spec.DataVersionGloas,
		},
		{
			name:     "BeforeHeze",
			spec:     map[string]any{"HEZE_FORK_EPOCH": uint64(10), "SLOTS_PER_EPOCH": uint64(32)},
			slot:     319,
			expected: spec.DataVersionGloas,
		},
		{
			name:     "FirstHezeSlot",
			spec:     map[string]any{"HEZE_FORK_EPOCH": uint64(10), "SLOTS_PER_EPOCH": uint64(32)},
			slot:     320,
			expected: spec.DataVersionHeze,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			require.Equal(t, test.expected, epbsProposalVersionFromSpec(test.spec, test.slot))
		})
	}
}
