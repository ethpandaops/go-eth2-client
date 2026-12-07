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

package testclients

import (
	"context"
	"fmt"

	consensusclient "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec/all"
)

// SubmitAttesterSlashingV2 submits a versioned attester slashing.
func (s *Erroring) SubmitAttesterSlashingV2(ctx context.Context, opts *api.SubmitAttesterSlashingOpts) error {
	if err := s.maybeError(ctx); err != nil {
		return err
	}

	next, isNext := s.next.(consensusclient.AttesterSlashingSubmitterV2)
	if !isNext {
		return fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.SubmitAttesterSlashingV2(ctx, opts)
}

// AgnosticBeaconState fetches a fork-agnostic beacon state.
func (s *Erroring) AgnosticBeaconState(ctx context.Context,
	opts *api.BeaconStateOpts,
) (
	*api.Response[*all.BeaconState],
	error,
) {
	if err := s.maybeError(ctx); err != nil {
		return nil, err
	}

	next, isNext := s.next.(consensusclient.BeaconStateProvider)
	if !isNext {
		return nil, fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.AgnosticBeaconState(ctx, opts)
}

// AgnosticSignedBeaconBlock fetches a fork-agnostic signed beacon block.
func (s *Erroring) AgnosticSignedBeaconBlock(ctx context.Context,
	opts *api.SignedBeaconBlockOpts,
) (
	*api.Response[*all.SignedBeaconBlock],
	error,
) {
	if err := s.maybeError(ctx); err != nil {
		return nil, err
	}

	next, isNext := s.next.(consensusclient.SignedBeaconBlockProvider)
	if !isNext {
		return nil, fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.AgnosticSignedBeaconBlock(ctx, opts)
}

// ForkChoiceV2 fetches the node's current fork choice context, with one node per (block root, payload status) pair.
func (s *Erroring) ForkChoiceV2(ctx context.Context,
	opts *api.ForkChoiceOpts,
) (
	*api.Response[*apiv1.ForkChoiceV2],
	error,
) {
	if err := s.maybeError(ctx); err != nil {
		return nil, err
	}

	next, isNext := s.next.(consensusclient.ForkChoiceV2Provider)
	if !isNext {
		return nil, fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.ForkChoiceV2(ctx, opts)
}

// AgnosticSignedExecutionPayloadEnvelope fetches a fork-agnostic signed execution payload envelope.
func (s *Erroring) AgnosticSignedExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SignedExecutionPayloadEnvelopeOpts,
) (
	*api.Response[*all.SignedExecutionPayloadEnvelope],
	error,
) {
	if err := s.maybeError(ctx); err != nil {
		return nil, err
	}

	next, isNext := s.next.(consensusclient.ExecutionPayloadProvider)
	if !isNext {
		return nil, fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.AgnosticSignedExecutionPayloadEnvelope(ctx, opts)
}

// SubmitAgnosticExecutionPayloadBid submits a fork-agnostic execution payload bid.
func (s *Erroring) SubmitAgnosticExecutionPayloadBid(ctx context.Context,
	opts *api.SubmitAgnosticExecutionPayloadBidOpts,
) error {
	if err := s.maybeError(ctx); err != nil {
		return err
	}

	next, isNext := s.next.(consensusclient.ExecutionPayloadBidSubmitter)
	if !isNext {
		return fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.SubmitAgnosticExecutionPayloadBid(ctx, opts)
}

// SubmitAgnosticExecutionPayloadEnvelope submits a fork-agnostic signed execution payload envelope.
func (s *Erroring) SubmitAgnosticExecutionPayloadEnvelope(ctx context.Context,
	opts *api.SubmitAgnosticExecutionPayloadEnvelopeOpts,
) error {
	if err := s.maybeError(ctx); err != nil {
		return err
	}

	next, isNext := s.next.(consensusclient.ExecutionPayloadEnvelopeSubmitter)
	if !isNext {
		return fmt.Errorf("%s@%s does not support this call", s.next.Name(), s.next.Address())
	}

	return next.SubmitAgnosticExecutionPayloadEnvelope(ctx, opts)
}
