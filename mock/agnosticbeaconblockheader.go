// Copyright © 2020 - 2024 Attestant Limited.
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
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
)

// AgnosticBeaconBlockHeader returns a stub block header with a fork-agnostic header.
func (s *Service) AgnosticBeaconBlockHeader(ctx context.Context,
	opts *api.BeaconBlockHeaderOpts,
) (
	*api.Response[*apiv1all.BeaconBlockHeader],
	error,
) {
	if s.AgnosticBeaconBlockHeaderFunc != nil {
		return s.AgnosticBeaconBlockHeaderFunc(ctx, opts)
	}

	return &api.Response[*apiv1all.BeaconBlockHeader]{
		Data: &apiv1all.BeaconBlockHeader{
			Header: &all.SignedBeaconBlockHeader{
				Version: version.DataVersionPhase0,
				Message: &phase0.BeaconBlockHeader{},
			},
		},
		Metadata: make(map[string]any),
	}, nil
}
