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

package izar_test

import (
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"
)

func TestAttestingSetOfMeasurementsPreset(t *testing.T) {
	set := &izar.AttestingSet{Core: make([]phase0.ValidatorIndex, 19456), Orbit: make([]phase0.ValidatorIndex, 1024)}
	for i := range set.Core {
		set.Core[i] = phase0.ValidatorIndex(i)
	}

	encoded, err := set.MarshalSSZ()
	require.NoError(t, err)

	decoded := &izar.AttestingSet{}
	require.NoError(t, decoded.UnmarshalSSZ(encoded))
	require.Equal(t, set, decoded)
}
