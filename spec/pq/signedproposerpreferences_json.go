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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/pkg/errors"
)

// signedProposerPreferencesJSON is the spec representation of the struct.
type signedProposerPreferencesJSON struct {
	Message       *gloas.ProposerPreferences `json:"message"`
	XMSSSignature string                     `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (s *SignedProposerPreferences) MarshalJSON() ([]byte, error) {
	return json.Marshal(&signedProposerPreferencesJSON{
		Message:       s.Message,
		XMSSSignature: fmt.Sprintf("%#x", s.XMSSSignature),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *SignedProposerPreferences) UnmarshalJSON(input []byte) error {
	var data signedProposerPreferencesJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.Message == nil {
		return errors.New("message missing")
	}
	s.Message = data.Message

	if data.XMSSSignature == "" {
		return errors.New("signature missing")
	}
	xMSSSignature, err := hex.DecodeString(strings.TrimPrefix(data.XMSSSignature, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for signature")
	}
	if len(xMSSSignature) != len(s.XMSSSignature) {
		return fmt.Errorf("incorrect length %d for signature", len(xMSSSignature))
	}
	copy(s.XMSSSignature[:], xMSSSignature)

	return nil
}
