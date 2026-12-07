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

package pq

import (
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// ProposerSlashing is the PQ proposer slashing.
type ProposerSlashing struct {
	SignedHeader1 *SignedBeaconBlockHeader
	SignedHeader2 *SignedBeaconBlockHeader
}

// String returns a string version of the structure.
func (p *ProposerSlashing) String() string {
	data, err := yaml.Marshal(p)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// Legacy returns the proposer slashing as a phase0 proposer slashing.
func (p *ProposerSlashing) Legacy() *phase0.ProposerSlashing {
	slashing := &phase0.ProposerSlashing{}

	if p.SignedHeader1 != nil {
		slashing.SignedHeader1 = &phase0.SignedBeaconBlockHeader{
			Message:       p.SignedHeader1.Message,
			XMSSSignature: p.SignedHeader1.XMSSSignature[:],
		}
	}

	if p.SignedHeader2 != nil {
		slashing.SignedHeader2 = &phase0.SignedBeaconBlockHeader{
			Message:       p.SignedHeader2.Message,
			XMSSSignature: p.SignedHeader2.XMSSSignature[:],
		}
	}

	return slashing
}

// LegacyProposerSlashings returns the proposer slashings as phase0 proposer slashings.
func LegacyProposerSlashings(slashings []*ProposerSlashing) []*phase0.ProposerSlashing {
	legacy := make([]*phase0.ProposerSlashing, len(slashings))
	for i, slashing := range slashings {
		legacy[i] = slashing.Legacy()
	}

	return legacy
}
