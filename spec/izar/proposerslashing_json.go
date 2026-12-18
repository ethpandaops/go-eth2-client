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

package izar

import (
	"encoding/json"

	"github.com/pkg/errors"
)

// proposerSlashingJSON is the spec representation of the struct.
type proposerSlashingJSON struct {
	SignedHeader1 *SignedBeaconBlockHeader `json:"signed_header_1"`
	SignedHeader2 *SignedBeaconBlockHeader `json:"signed_header_2"`
}

// MarshalJSON implements json.Marshaler.
func (p *ProposerSlashing) MarshalJSON() ([]byte, error) {
	return json.Marshal(&proposerSlashingJSON{
		SignedHeader1: p.SignedHeader1,
		SignedHeader2: p.SignedHeader2,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (p *ProposerSlashing) UnmarshalJSON(input []byte) error {
	var data proposerSlashingJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.SignedHeader1 == nil {
		return errors.New("signed header 1 missing")
	}
	p.SignedHeader1 = data.SignedHeader1

	if data.SignedHeader2 == nil {
		return errors.New("signed header 2 missing")
	}
	p.SignedHeader2 = data.SignedHeader2

	return nil
}
