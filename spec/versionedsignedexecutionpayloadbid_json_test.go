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

package spec_test

import (
	"encoding/json"
	"testing"

	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/stretchr/testify/require"
)

func TestVersionedSignedExecutionPayloadBidJSON(t *testing.T) {
	gloasBid, err := json.Marshal(&gloas.SignedExecutionPayloadBid{
		Message: &gloas.ExecutionPayloadBid{Slot: 7},
	})
	require.NoError(t, err)
	hezeBid, err := json.Marshal(&heze.SignedExecutionPayloadBid{
		Message: &heze.ExecutionPayloadBid{Slot: 7, InclusionListBits: []byte{0x05, 0x80}},
	})
	require.NoError(t, err)

	wrap := func(version string, data []byte) []byte {
		return []byte(`{"version":"` + version + `","data":` + string(data) + `}`)
	}

	t.Run("WrappedGloas", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(wrap("gloas", gloasBid), &bid))
		require.Equal(t, spec.DataVersionGloas, bid.Version)
		require.NotNil(t, bid.Gloas)
		require.Nil(t, bid.Heze)

		output, err := json.Marshal(&bid)
		require.NoError(t, err)
		require.JSONEq(t, string(wrap("gloas", gloasBid)), string(output))
	})

	t.Run("WrappedHeze", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(wrap("heze", hezeBid), &bid))
		require.Equal(t, spec.DataVersionHeze, bid.Version)
		require.Nil(t, bid.Gloas)
		require.Equal(t, []byte{0x05, 0x80}, bid.Heze.Message.InclusionListBits)

		output, err := json.Marshal(&bid)
		require.NoError(t, err)
		require.JSONEq(t, string(wrap("heze", hezeBid)), string(output))
	})

	t.Run("BareGloas", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(gloasBid, &bid))
		require.Equal(t, spec.DataVersionGloas, bid.Version)
		require.NotNil(t, bid.Gloas)
	})

	t.Run("BareHeze", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(hezeBid, &bid))
		require.Equal(t, spec.DataVersionHeze, bid.Version)
		require.Equal(t, []byte{0x05, 0x80}, bid.Heze.Message.InclusionListBits)
	})

	t.Run("PQ", func(t *testing.T) {
		pqBid, err := json.Marshal(&pq.SignedExecutionPayloadBid{
			Message:       &gloas.ExecutionPayloadBid{Slot: 7},
			XMSSSignature: pq.XMSSSignature{0x01},
		})
		require.NoError(t, err)

		var wrapped spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(wrap("pq", pqBid), &wrapped))
		require.Equal(t, spec.DataVersionPQ, wrapped.Version)
		require.Nil(t, wrapped.Gloas)
		require.Equal(t, pq.XMSSSignature{0x01}, wrapped.PQ.XMSSSignature)

		output, err := json.Marshal(&wrapped)
		require.NoError(t, err)
		require.JSONEq(t, string(wrap("pq", pqBid)), string(output))

		// A bare PQ bid is told from a Gloas one by its XMSS signature.
		var bare spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(pqBid, &bare))
		require.Equal(t, spec.DataVersionPQ, bare.Version)
		require.NotNil(t, bare.PQ)
	})

	t.Run("ReusedValueDropsOtherFork", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.NoError(t, json.Unmarshal(wrap("gloas", gloasBid), &bid))
		require.NoError(t, json.Unmarshal(wrap("heze", hezeBid), &bid))
		require.Nil(t, bid.Gloas)
		require.NotNil(t, bid.Heze)
	})

	t.Run("Errors", func(t *testing.T) {
		var bid spec.VersionedSignedExecutionPayloadBid
		require.ErrorContains(t, json.Unmarshal(wrap("fulu", gloasBid), &bid), "unsupported bid version fulu")
		require.ErrorContains(t, json.Unmarshal([]byte(`{"data":`+string(gloasBid)+`}`), &bid), "version missing")
		require.ErrorContains(t, json.Unmarshal([]byte(`{"version":"heze"}`), &bid), "data missing")
		require.ErrorContains(t, json.Unmarshal([]byte(`{"version":"heze","data":null}`), &bid), "data missing")

		_, err := json.Marshal(&spec.VersionedSignedExecutionPayloadBid{Version: spec.DataVersionHeze})
		require.ErrorContains(t, err, "no heze bid")
		_, err = json.Marshal(&spec.VersionedSignedExecutionPayloadBid{Version: spec.DataVersionFulu})
		require.ErrorContains(t, err, "unsupported bid version fulu")
	})
}
