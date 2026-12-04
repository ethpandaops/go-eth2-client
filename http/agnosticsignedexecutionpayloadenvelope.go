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
	"bytes"
	"context"
	"errors"
	"fmt"
	"maps"

	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec/all"
)

// AgnosticSignedExecutionPayloadEnvelope fetches a signed execution payload
// envelope and decodes it directly into a fork-agnostic
// *all.SignedExecutionPayloadEnvelope. The Version is set from the consensus
// version header before unmarshaling so the union type's view-aware codec
// dispatches into the correct fork's schema. No intermediate copy.
func (s *Service) AgnosticSignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*all.SignedExecutionPayloadEnvelope],
	error,
) {
	httpResponse, err := s.fetchSignedExecutionPayloadEnvelope(ctx, opts)
	if err != nil {
		return nil, err
	}

	envelope := &all.SignedExecutionPayloadEnvelope{Version: httpResponse.consensusVersion}
	metadata := metadataFromHeaders(httpResponse.headers)

	switch httpResponse.contentType {
	case ContentTypeSSZ:
		ds, err := s.dynSSZForRequest(ctx)
		if err != nil {
			return nil, err
		}

		if err := envelope.UnmarshalSSZDyn(ds, httpResponse.body); err != nil {
			return nil, errors.Join(
				fmt.Errorf("failed to decode %s signed execution payload envelope", httpResponse.consensusVersion),
				err,
			)
		}
	case ContentTypeJSON:
		decoded, jsonMetadata, err := decodeJSONResponse(bytes.NewReader(httpResponse.body), envelope)
		if err != nil {
			return nil, errors.Join(
				fmt.Errorf("failed to decode %s signed execution payload envelope", httpResponse.consensusVersion),
				err,
			)
		}

		envelope = decoded

		maps.Copy(metadata, jsonMetadata)
	default:
		return nil, fmt.Errorf("unhandled content type %v", httpResponse.contentType)
	}

	return &api.Response[*all.SignedExecutionPayloadEnvelope]{
		Data:     envelope,
		Metadata: metadata,
	}, nil
}
