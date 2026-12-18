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

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	dynssz "github.com/pk910/dynamic-ssz"
)

// SignedExecutionPayloadEnvelope fetches a signed execution payload envelope
// given a block ID and decodes it directly into the per-fork view stored on a
// *spec.VersionedSignedExecutionPayloadEnvelope. No intermediate copy.
func (s *Service) SignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*spec.VersionedSignedExecutionPayloadEnvelope],
	error,
) {
	httpResponse, err := s.fetchSignedExecutionPayloadEnvelope(ctx, opts)
	if err != nil {
		return nil, err
	}

	return s.signedExecutionPayloadEnvelopeFromResponse(ctx, httpResponse)
}

// signedExecutionPayloadEnvelopeFromResponse decodes a fetched signed envelope
// response.  It is separate from the fetch so that both encodings, and the
// empty-response guard, stay testable without a node serving the endpoint.
func (s *Service) signedExecutionPayloadEnvelopeFromResponse(ctx context.Context,
	httpResponse *httpResponse,
) (
	*api.Response[*spec.VersionedSignedExecutionPayloadEnvelope],
	error,
) {
	versioned := &spec.VersionedSignedExecutionPayloadEnvelope{Version: httpResponse.consensusVersion}

	var (
		metadata map[string]any
		err      error
	)

	// Gloas, Heze, and Izar each carry fork-specific execution requests in their envelope.
	switch httpResponse.consensusVersion {
	case spec.DataVersionGloas:
		versioned.Gloas, metadata, err = decodeSignedExecutionPayloadEnvelope[gloas.SignedExecutionPayloadEnvelope](
			ctx, s, httpResponse,
		)
	case spec.DataVersionHeze:
		versioned.Heze, metadata, err = decodeSignedExecutionPayloadEnvelope[heze.SignedExecutionPayloadEnvelope](
			ctx, s, httpResponse,
		)
	case spec.DataVersionIzar:
		versioned.Izar, metadata, err = decodeSignedExecutionPayloadEnvelope[izar.SignedExecutionPayloadEnvelope](
			ctx, s, httpResponse,
		)
	case spec.DataVersionPQ:
		versioned.PQ, metadata, err = decodeSignedExecutionPayloadEnvelope[izar.SignedExecutionPayloadEnvelope](
			ctx, s, httpResponse,
		)
	default:
		return nil, fmt.Errorf("execution payload envelope not available for block version %s",
			httpResponse.consensusVersion)
	}

	if err != nil {
		return nil, err
	}

	return &api.Response[*spec.VersionedSignedExecutionPayloadEnvelope]{
		Data:     versioned,
		Metadata: metadata,
	}, nil
}

// decodeSignedExecutionPayloadEnvelope decodes a signed envelope response into T.
func decodeSignedExecutionPayloadEnvelope[T any](ctx context.Context,
	s *Service,
	httpResponse *httpResponse,
) (
	*T,
	map[string]any,
	error,
) {
	envelope := new(T)
	metadata := metadataFromHeaders(httpResponse.headers)

	switch httpResponse.contentType {
	case ContentTypeSSZ:
		ds, err := s.dynSSZForRequest(ctx)
		if err != nil {
			return nil, nil, err
		}

		if err := ds.UnmarshalSSZ(envelope, httpResponse.body); err != nil {
			return nil, nil, errors.Join(
				fmt.Errorf("failed to decode %s signed execution payload envelope", httpResponse.consensusVersion),
				err,
			)
		}
	case ContentTypeJSON:
		// Seeded with a typed nil pointer so that a body with no data key in it
		// is distinguishable from one carrying a zero-valued envelope, matching
		// the sibling unsigned-envelope endpoint.  decodeJSONResponse only
		// unmarshals when a data key is present and does not error when it is
		// absent, so a non-nil seed would return a zero-valued envelope as
		// success and every downstream accessor would read garbage.
		decoded, jsonMetadata, err := decodeJSONResponse(bytes.NewReader(httpResponse.body), (*T)(nil))
		if err != nil {
			return nil, nil, errors.Join(
				fmt.Errorf("failed to decode %s signed execution payload envelope", httpResponse.consensusVersion),
				err,
			)
		}

		if decoded == nil {
			return nil, nil, fmt.Errorf("no %s signed execution payload envelope in response", httpResponse.consensusVersion)
		}

		envelope = decoded

		maps.Copy(metadata, jsonMetadata)
	default:
		return nil, nil, fmt.Errorf("unhandled content type %v", httpResponse.contentType)
	}

	return envelope, metadata, nil
}

// fetchSignedExecutionPayloadEnvelope performs the GET request for
// SignedExecutionPayloadEnvelope: validates opts, hits the endpoint, and
// rejects responses for forks where the envelope doesn't apply.
func (s *Service) fetchSignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (*httpResponse, error) {
	if err := s.assertIsActive(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if opts.Block == "" {
		return nil, errors.Join(errors.New("no block specified"), client.ErrInvalidOptions)
	}

	endpoint := fmt.Sprintf("/eth/v1/beacon/execution_payload_envelopes/%s", opts.Block)

	httpResponse, err := s.getWithResponseLimit(ctx, endpoint, "", &opts.Common, true, maxEPBSResponseSize)
	if err != nil {
		return nil, err
	}

	if httpResponse.consensusVersion != spec.DataVersionGloas && httpResponse.consensusVersion != spec.DataVersionHeze &&
		httpResponse.consensusVersion != spec.DataVersionIzar && httpResponse.consensusVersion != spec.DataVersionPQ {
		return nil, fmt.Errorf("execution payload envelope not available for block version %s", httpResponse.consensusVersion)
	}

	return httpResponse, nil
}

// dynSSZForRequest returns a codec for a custom preset or the default global codec.
func (s *Service) dynSSZForRequest(ctx context.Context) (*dynssz.DynSsz, error) {
	if !s.customSpecSupport {
		return dynssz.GetGlobalDynSsz(), nil
	}

	specs, err := s.Spec(ctx, &api.SpecOpts{})
	if err != nil {
		return nil, errors.Join(errors.New("failed to request specs"), err)
	}

	return s.dynSSZForSpec(specs.Data), nil
}
