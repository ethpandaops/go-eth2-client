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
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
)

// SignedExecutionPayloadEnvelope fetches a signed execution payload envelope given a block ID.
func (s *Service) SignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*spec.VersionedSignedExecutionPayloadEnvelope],
	error,
) {
	if s.SignedExecutionPayloadEnvelopeFunc != nil {
		return s.SignedExecutionPayloadEnvelopeFunc(ctx, opts)
	}

	version, err := s.epbsVersion()
	if err != nil {
		return nil, err
	}

	data := &spec.VersionedSignedExecutionPayloadEnvelope{Version: version}
	// Every arm reuses the envelope of the proposal mock, whose payload has its
	// nilable fields (BaseFeePerGas among them) set.
	switch version {
	case spec.DataVersionIzar:
		data.Izar = &izar.SignedExecutionPayloadEnvelope{Message: mockHezeExecutionPayloadEnvelope()}
	case spec.DataVersionHeze:
		data.Heze = &heze.SignedExecutionPayloadEnvelope{Message: mockHezeExecutionPayloadEnvelope()}
	default:
		data.Gloas = &gloas.SignedExecutionPayloadEnvelope{Message: mockGloasExecutionPayloadEnvelope()}
	}

	return &api.Response[*spec.VersionedSignedExecutionPayloadEnvelope]{
		Data:     data,
		Metadata: make(map[string]any),
	}, nil
}
