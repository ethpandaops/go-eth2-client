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

package mock

import (
	"context"

	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
)

// ExecutionPayloadEnvelope obtains the cached execution payload envelope for the
// given slot and beacon block root.
//
// The envelope echoes back the requested block root, so a caller checking that
// what it got back belongs to the block it proposed is exercised.  A test that
// needs the ErrNoExecutionPayloadEnvelope path — which is what a real node
// answers for any slot but the one it is proposing — should install
// ExecutionPayloadEnvelopeFunc.
func (s *Service) ExecutionPayloadEnvelope(ctx context.Context,
	opts *api.ExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*spec.VersionedExecutionPayloadEnvelope],
	error,
) {
	if s.ExecutionPayloadEnvelopeFunc != nil {
		return s.ExecutionPayloadEnvelopeFunc(ctx, opts)
	}

	version, err := s.epbsVersion()
	if err != nil {
		return nil, err
	}

	data := &spec.VersionedExecutionPayloadEnvelope{Version: version}
	switch version {
	case spec.DataVersionIzar:
		envelope := mockIzarExecutionPayloadEnvelope()
		envelope.BeaconBlockRoot = opts.BeaconBlockRoot
		data.Izar = envelope
	case spec.DataVersionHeze:
		envelope := mockHezeExecutionPayloadEnvelope()
		envelope.BeaconBlockRoot = opts.BeaconBlockRoot
		data.Heze = envelope
	default:
		envelope := mockGloasExecutionPayloadEnvelope()
		envelope.BeaconBlockRoot = opts.BeaconBlockRoot
		data.Gloas = envelope
	}

	return &api.Response[*spec.VersionedExecutionPayloadEnvelope]{
		Data:     data,
		Metadata: make(map[string]any),
	}, nil
}
