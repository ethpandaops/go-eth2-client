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

package codecs_test

import (
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/codecs"
	require "github.com/stretchr/testify/require"
)

func TestNonNilSlice(t *testing.T) {
	var nilInts []int
	got := codecs.NonNilSlice(nilInts)
	require.NotNil(t, got)
	require.Empty(t, got)
	require.Nil(t, nilInts)

	data, err := json.Marshal(got)
	require.NoError(t, err)
	require.Equal(t, "[]", string(data))

	populated := []string{"a", "b"}
	require.Equal(t, populated, codecs.NonNilSlice(populated))

	type customSlice []int
	var nilCustom customSlice
	gotCustom := codecs.NonNilSlice(nilCustom)
	require.NotNil(t, gotCustom)
	require.Empty(t, gotCustom)
}
