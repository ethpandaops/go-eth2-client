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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/pkg/errors"
)

// voluntaryExitRequestJSON is the spec representation of the struct.
type voluntaryExitRequestJSON struct {
	PublicKey string `json:"pubkey"`
}

// MarshalJSON implements json.Marshaler.
func (v *VoluntaryExitRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(&voluntaryExitRequestJSON{
		PublicKey: fmt.Sprintf("%#x", v.PublicKey),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *VoluntaryExitRequest) UnmarshalJSON(input []byte) error {
	var data voluntaryExitRequestJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.PublicKey == "" {
		return errors.New("pubkey missing")
	}
	publicKey, err := hex.DecodeString(strings.TrimPrefix(data.PublicKey, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for pubkey")
	}
	if len(publicKey) != len(v.PublicKey) {
		return fmt.Errorf("incorrect length %d for pubkey", len(publicKey))
	}
	copy(v.PublicKey[:], publicKey)

	return nil
}
