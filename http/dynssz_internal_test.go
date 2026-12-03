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

	"github.com/stretchr/testify/require"
)

func TestDynSSZForSpec(t *testing.T) {
	s := &Service{}

	first := map[string]any{"SLOTS_PER_EPOCH": uint64(32)}
	second := map[string]any{"SLOTS_PER_EPOCH": uint64(32)}

	codec := s.dynSSZForSpec(first)
	require.NotNil(t, codec)
	require.Same(t, codec, s.dynSSZForSpec(first), "same snapshot must reuse the codec")

	// The cache holds the snapshot itself, so a later snapshot can never be
	// mistaken for it by reusing its address.
	require.True(t, sameMap(first, s.dynSSZ.spec))

	replaced := s.dynSSZForSpec(second)
	require.NotSame(t, codec, replaced, "an equal but distinct snapshot must rebuild the codec")
	require.True(t, sameMap(second, s.dynSSZ.spec))
	require.Same(t, replaced, s.dynSSZForSpec(second))
}
