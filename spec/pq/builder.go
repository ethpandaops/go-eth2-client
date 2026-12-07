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

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// Builder is the PQ builder record, keyed by an XMSS public key.
type Builder struct {
	PublicKey         XMSSPubKey `ssz-size:"32"`
	Version           uint8
	ExecutionAddress  bellatrix.ExecutionAddress `ssz-size:"20"`
	Balance           phase0.Gwei
	DepositEpoch      phase0.Epoch
	WithdrawableEpoch phase0.Epoch
}

// String returns a string version of the structure.
func (b *Builder) String() string {
	data, err := yaml.Marshal(b)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// Legacy returns the builder as a gloas builder, with its XMSS public key
// mapped to the deposit public key.
func (b *Builder) Legacy() *gloas.Builder {
	return &gloas.Builder{
		PublicKey:         b.PublicKey.DepositPubKey(),
		Version:           b.Version,
		ExecutionAddress:  b.ExecutionAddress,
		Balance:           b.Balance,
		DepositEpoch:      b.DepositEpoch,
		WithdrawableEpoch: b.WithdrawableEpoch,
	}
}

// LegacyBuilders returns the builders as gloas builders.
func LegacyBuilders(builders []*Builder) []*gloas.Builder {
	legacy := make([]*gloas.Builder, len(builders))
	for i, builder := range builders {
		legacy[i] = builder.Legacy()
	}

	return legacy
}
