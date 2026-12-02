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
	"context"
	"errors"
	"fmt"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec/all"
)

// AgnosticSignedBeaconBlock fetches a signed beacon block and decodes it
// directly into a fork-agnostic *all.SignedBeaconBlock. The Version is set
// from the consensus version header before unmarshaling so the union type's
// view-aware codec dispatches into the correct fork's schema. No intermediate
// copy.
func (s *Service) AgnosticSignedBeaconBlock(ctx context.Context,
	opts *api.SignedBeaconBlockOpts,
) (
	*api.Response[*all.SignedBeaconBlock],
	error,
) {
	httpResponse, err := s.fetchSignedBeaconBlock(ctx, opts)
	if err != nil {
		return nil, err
	}

	block := &all.SignedBeaconBlock{Version: httpResponse.consensusVersion}

	switch httpResponse.contentType {
	case ContentTypeSSZ:
		ds, err := s.dynSSZForRequest(ctx)
		if err != nil {
			return nil, err
		}

		if err := block.UnmarshalSSZDyn(ds, httpResponse.body); err != nil {
			return nil, errors.Join(fmt.Errorf("failed to decode %s signed beacon block", httpResponse.consensusVersion), err)
		}
	case ContentTypeJSON:
		if err := block.UnmarshalJSON(httpResponse.body); err != nil {
			return nil, errors.Join(fmt.Errorf("failed to decode %s signed beacon block", httpResponse.consensusVersion), err)
		}
	default:
		return nil, fmt.Errorf("unhandled content type %v", httpResponse.contentType)
	}

	return &api.Response[*all.SignedBeaconBlock]{
		Data:     block,
		Metadata: metadataFromHeaders(httpResponse.headers),
	}, nil
}

// fetchSignedBeaconBlock performs the GET request shared by SignedBeaconBlock
// and AgnosticSignedBeaconBlock: validates opts and hits the endpoint.
func (s *Service) fetchSignedBeaconBlock(ctx context.Context,
	opts *api.SignedBeaconBlockOpts,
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

	endpoint := fmt.Sprintf("/eth/v2/beacon/blocks/%s", opts.Block)

	return s.get(ctx, endpoint, "", &opts.Common, true)
}
