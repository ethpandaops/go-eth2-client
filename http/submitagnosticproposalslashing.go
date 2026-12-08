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
	"encoding/json"
	"errors"
	"strings"

	client "github.com/ethpandaops/go-eth2-client"
	"github.com/ethpandaops/go-eth2-client/api"
)

// SubmitAgnosticProposalSlashing submits a proposal slashing supplied as a
// fork-agnostic *all.ProposerSlashing.
func (s *Service) SubmitAgnosticProposalSlashing(ctx context.Context,
	opts *api.SubmitAgnosticProposalSlashingOpts,
) error {
	if err := s.assertIsSynced(ctx); err != nil {
		return err
	}

	if opts == nil {
		return client.ErrNoOptions
	}

	if opts.ProposerSlashing == nil {
		return errors.Join(errors.New("no proposer slashing supplied"), client.ErrInvalidOptions)
	}

	specJSON, err := json.Marshal(opts.ProposerSlashing)
	if err != nil {
		return errors.Join(errors.New("failed to marshal JSON"), err)
	}

	headers := map[string]string{
		"Eth-Consensus-Version": strings.ToLower(opts.ProposerSlashing.Version.String()),
	}

	if _, err := s.post(ctx,
		"/eth/v1/beacon/pool/proposer_slashings",
		"",
		&opts.Common,
		bytes.NewReader(specJSON),
		ContentTypeJSON,
		headers,
	); err != nil {
		return errors.Join(errors.New("failed to submit proposal slashing"), err)
	}

	return nil
}
