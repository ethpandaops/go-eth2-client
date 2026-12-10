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

package heze

import (
	"fmt"

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// ValidatorPQRegistrationRequest represents a validator PQ registration request (EIP-8483).
type ValidatorPQRegistrationRequest struct {
	SourceAddress   bellatrix.ExecutionAddress `ssz-size:"20"`
	ValidatorPubkey phase0.BLSPubKey           `ssz-size:"48"`
	PQData          [72]byte                   `ssz-size:"72"`
}

// String returns a string version of the structure.
func (v *ValidatorPQRegistrationRequest) String() string {
	data, err := yaml.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}
