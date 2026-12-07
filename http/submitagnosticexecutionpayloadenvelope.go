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

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1all "github.com/ethpandaops/go-eth2-client/api/v1/all"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
)

// SubmitAgnosticExecutionPayloadEnvelope submits a signed execution payload
// envelope supplied as a fork-agnostic *all.SignedExecutionPayloadEnvelope,
// using the same stateless request form as SubmitExecutionPayloadEnvelope.
func (s *Service) SubmitAgnosticExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SubmitAgnosticExecutionPayloadEnvelopeOpts,
) error {
	if err := s.assertIsSynced(ctx); err != nil {
		return err
	}

	if opts == nil {
		return client.ErrNoOptions
	}

	if opts.SignedExecutionPayloadEnvelope == nil {
		return errors.Join(errors.New("no envelope supplied"), client.ErrInvalidOptions)
	}

	contents := &apiv1all.SignedExecutionPayloadEnvelopeContents{
		Version:                        opts.SignedExecutionPayloadEnvelope.Version,
		SignedExecutionPayloadEnvelope: opts.SignedExecutionPayloadEnvelope,
		KZGProofs:                      opts.KZGProofs,
		Blobs:                          opts.Blobs,
	}
	// The beacon API requires both lists to be present, as empty arrays when
	// the payload carries no blobs.
	if contents.KZGProofs == nil {
		contents.KZGProofs = []deneb.KZGProof{}
	}

	if contents.Blobs == nil {
		contents.Blobs = []deneb.Blob{}
	}

	body, contentType, err := s.marshalRequestBody(ctx, contents)
	if err != nil {
		return err
	}

	return s.postExecutionPayloadEnvelope(ctx, &opts.Common, contents.Version,
		opts.BroadcastValidation, body, contentType)
}
