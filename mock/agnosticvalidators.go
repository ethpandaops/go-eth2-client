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
	apiv1all "github.com/ethpandaops/go-eth2-client/api/v1/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
)

// AgnosticValidators provides the fork-agnostic validators, with their balance and status, for the given options.
func (s *Service) AgnosticValidators(ctx context.Context,
	opts *api.ValidatorsOpts,
) (
	*api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator],
	error,
) {
	if s.AgnosticValidatorsFunc != nil {
		return s.AgnosticValidatorsFunc(ctx, opts)
	}

	return &api.Response[map[phase0.ValidatorIndex]*apiv1all.Validator]{
		Data:     map[phase0.ValidatorIndex]*apiv1all.Validator{},
		Metadata: make(map[string]any),
	}, nil
}
