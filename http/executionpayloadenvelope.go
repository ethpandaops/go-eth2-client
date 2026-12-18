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
	"net/http"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"go.opentelemetry.io/otel"
)

// ExecutionPayloadEnvelope obtains a cached execution payload envelope.
func (s *Service) ExecutionPayloadEnvelope(ctx context.Context,
	opts *api.ExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*spec.VersionedExecutionPayloadEnvelope],
	error,
) {
	ctx, span := otel.Tracer("attestantio.go-eth2-client.http").Start(ctx, "ExecutionPayloadEnvelope")
	defer span.End()

	httpResponse, err := s.fetchExecutionPayloadEnvelope(ctx, opts)
	if err != nil {
		return nil, err
	}

	response, err := s.executionPayloadEnvelopeFromResponse(ctx, httpResponse)
	if err != nil {
		return nil, err
	}

	if err := assertEnvelopeIsForBlock(response.Data, opts.BeaconBlockRoot); err != nil {
		return nil, err
	}

	return response, nil
}

// assertEnvelopeIsForBlock checks that an envelope belongs to the requested block.
func assertEnvelopeIsForBlock(envelope *spec.VersionedExecutionPayloadEnvelope, expected phase0.Root) error {
	root, err := envelope.BeaconBlockRoot()
	if err != nil {
		return err
	}

	if root != expected {
		return errors.Join(
			fmt.Errorf("execution payload envelope for block %#x; expected %#x", root, expected),
			client.ErrInconsistentResult,
		)
	}

	return nil
}

// fetchExecutionPayloadEnvelope validates the options and performs the GET,
// translating the endpoint's defined 404 into a sentinel.
func (s *Service) fetchExecutionPayloadEnvelope(ctx context.Context,
	opts *api.ExecutionPayloadEnvelopeOpts,
) (*httpResponse, error) {
	if err := s.assertIsSynced(ctx); err != nil {
		return nil, err
	}

	if opts == nil {
		return nil, client.ErrNoOptions
	}

	if opts.Slot == 0 {
		return nil, errors.Join(errors.New("no slot specified"), client.ErrInvalidOptions)
	}

	if opts.BeaconBlockRoot.IsZero() {
		return nil, errors.Join(errors.New("no beacon block root specified"), client.ErrInvalidOptions)
	}

	endpoint := fmt.Sprintf("/eth/v1/validator/execution_payload_envelopes/%d/%#x", opts.Slot, opts.BeaconBlockRoot)

	httpResponse, err := s.getWithResponseLimit(ctx, endpoint, "", &opts.Common, true, maxEPBSResponseSize)
	if err != nil {
		return nil, notFoundToSentinel(err)
	}

	return httpResponse, nil
}

// notFoundToSentinel preserves a 404 API error while adding the cache-miss sentinel.
func notFoundToSentinel(err error) error {
	var apiErr *api.Error
	if errors.As(err, &apiErr) && apiErr.StatusCode == http.StatusNotFound {
		return errors.Join(client.ErrNoExecutionPayloadEnvelope, apiErr)
	}

	return err
}

// executionPayloadEnvelopeFromResponse decodes a fetched envelope response.
func (s *Service) executionPayloadEnvelopeFromResponse(ctx context.Context,
	res *httpResponse,
) (
	*api.Response[*spec.VersionedExecutionPayloadEnvelope],
	error,
) {
	data := &spec.VersionedExecutionPayloadEnvelope{
		Version: res.consensusVersion,
	}

	var (
		metadata map[string]any
		err      error
	)

	switch res.consensusVersion {
	case spec.DataVersionGloas:
		data.Gloas, metadata, err = decodeExecutionPayloadEnvelope[gloas.ExecutionPayloadEnvelope](ctx, s, res)
	case spec.DataVersionHeze:
		data.Heze, metadata, err = decodeExecutionPayloadEnvelope[heze.ExecutionPayloadEnvelope](ctx, s, res)
	case spec.DataVersionIzar:
		data.Izar, metadata, err = decodeExecutionPayloadEnvelope[izar.ExecutionPayloadEnvelope](ctx, s, res)
	case spec.DataVersionPQ:
		data.PQ, metadata, err = decodeExecutionPayloadEnvelope[izar.ExecutionPayloadEnvelope](ctx, s, res)
	default:
		return nil, fmt.Errorf("execution payload envelope not available for version %s", res.consensusVersion)
	}

	if err != nil {
		return nil, err
	}

	return &api.Response[*spec.VersionedExecutionPayloadEnvelope]{
		Data:     data,
		Metadata: metadata,
	}, nil
}

// decodeExecutionPayloadEnvelope decodes an envelope response into T.
func decodeExecutionPayloadEnvelope[T any](ctx context.Context,
	s *Service,
	res *httpResponse,
) (
	*T,
	map[string]any,
	error,
) {
	envelope := new(T)
	metadata := metadataFromHeaders(res.headers)

	switch res.contentType {
	case ContentTypeSSZ:
		ds, err := s.dynSSZForRequest(ctx)
		if err != nil {
			return nil, nil, err
		}

		if err := ds.UnmarshalSSZ(envelope, res.body); err != nil {
			return nil, nil, errors.Join(
				fmt.Errorf("failed to decode %s SSZ execution payload envelope", res.consensusVersion),
				err,
			)
		}
	case ContentTypeJSON:
		decoded, jsonMetadata, err := decodeJSONResponse(bytes.NewReader(res.body), (*T)(nil))
		if err != nil {
			return nil, nil, errors.Join(
				fmt.Errorf("failed to decode %s JSON execution payload envelope", res.consensusVersion),
				err,
			)
		}

		if decoded == nil {
			return nil, nil, fmt.Errorf("no %s execution payload envelope in response", res.consensusVersion)
		}

		envelope = decoded

		maps.Copy(metadata, jsonMetadata)
	default:
		return nil, nil, fmt.Errorf("unhandled content type %v", res.contentType)
	}

	return envelope, metadata, nil
}
