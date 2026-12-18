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
	"strings"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1gloas "github.com/ethpandaops/go-eth2-client/api/v1/gloas"
	apiv1heze "github.com/ethpandaops/go-eth2-client/api/v1/heze"
	apiv1izar "github.com/ethpandaops/go-eth2-client/api/v1/izar"
	apiv2 "github.com/ethpandaops/go-eth2-client/api/v2"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
)

// SubmitExecutionPayloadEnvelope submits a signed execution payload envelope
// using the stateless request form: a SignedExecutionPayloadEnvelopeContents
// body (signed envelope plus blobs and KZG proofs) with the
// Eth-Blob-Data-Included header set to true. The stateful form (blob data not
// included) only works when the beacon node cached the full envelope from its
// own block production, so builders publishing externally-built payloads must
// use the stateless form.
func (s *Service) SubmitExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SubmitExecutionPayloadEnvelopeOpts,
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

	versioned := opts.SignedExecutionPayloadEnvelope

	kzgProofs := opts.KZGProofs
	if kzgProofs == nil {
		kzgProofs = []deneb.KZGProof{}
	}

	blobs := opts.Blobs
	if blobs == nil {
		blobs = []deneb.Blob{}
	}

	var contents any

	switch versioned.Version {
	case spec.DataVersionGloas:
		if versioned.Gloas == nil {
			return errors.Join(errors.New("no gloas envelope supplied"), client.ErrInvalidOptions)
		}

		contents = &apiv1gloas.SignedExecutionPayloadEnvelopeContents{
			SignedExecutionPayloadEnvelope: versioned.Gloas,
			KZGProofs:                      kzgProofs,
			Blobs:                          blobs,
		}
	case spec.DataVersionHeze:
		if versioned.Heze == nil {
			return errors.Join(errors.New("no heze envelope supplied"), client.ErrInvalidOptions)
		}

		contents = &apiv1heze.SignedExecutionPayloadEnvelopeContents{
			SignedExecutionPayloadEnvelope: versioned.Heze,
			KZGProofs:                      kzgProofs,
			Blobs:                          blobs,
		}
	case spec.DataVersionIzar:
		if versioned.Izar == nil {
			return errors.Join(errors.New("no izar envelope supplied"), client.ErrInvalidOptions)
		}

		contents = &apiv1izar.SignedExecutionPayloadEnvelopeContents{
			SignedExecutionPayloadEnvelope: versioned.Izar,
			KZGProofs:                      kzgProofs,
			Blobs:                          blobs,
		}
	case spec.DataVersionPQ:
		if versioned.PQ == nil {
			return errors.Join(errors.New("no pq envelope supplied"), client.ErrInvalidOptions)
		}

		contents = &apiv1izar.SignedExecutionPayloadEnvelopeContents{
			SignedExecutionPayloadEnvelope: versioned.PQ,
			KZGProofs:                      kzgProofs,
			Blobs:                          blobs,
		}
	default:
		return errors.Join(
			fmt.Errorf("unsupported envelope version %s", versioned.Version),
			client.ErrInvalidOptions,
		)
	}

	body, contentType, err := s.marshalRequestBody(ctx, contents)
	if err != nil {
		return err
	}

	return s.postExecutionPayloadEnvelope(ctx, &opts.Common, versioned.Version,
		opts.BroadcastValidation, body, contentType)
}

// postExecutionPayloadEnvelope performs the POST, setting the consensus
// version and stateless-form headers.
func (s *Service) postExecutionPayloadEnvelope(ctx context.Context,
	common *api.CommonOpts,
	consensusVersion spec.DataVersion,
	broadcastValidation *apiv2.BroadcastValidation,
	body []byte,
	contentType ContentType,
) error {
	endpoint := "/eth/v1/beacon/execution_payload_envelopes"

	query := ""
	if broadcastValidation != nil {
		query = "broadcast_validation=" + broadcastValidation.String()
	}

	headers := make(map[string]string)
	headers["Eth-Consensus-Version"] = strings.ToLower(consensusVersion.String())
	// Always the stateless form: header "true" selects the Contents body
	// schema (signed envelope with its blobs and KZG proofs). Strict consensus
	// clients reject the request when the header is missing.
	headers["Eth-Blob-Data-Included"] = "true"

	if _, err := s.post(ctx, endpoint, query, common, bytes.NewBuffer(body), contentType, headers); err != nil {
		return errors.Join(errors.New("failed to submit execution payload envelope"), err)
	}

	return nil
}
