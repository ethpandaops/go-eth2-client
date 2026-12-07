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
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// singleAttestationJSON is the spec representation of the struct.
type singleAttestationJSON struct {
	CommitteeIndex string                  `json:"committee_index"`
	AttesterIndex  string                  `json:"attester_index"`
	Data           *phase0.AttestationData `json:"data"`
	XMSSSignature  string                  `json:"signature"`
}

// MarshalJSON implements json.Marshaler.
func (s *SingleAttestation) MarshalJSON() ([]byte, error) {
	return json.Marshal(&singleAttestationJSON{
		CommitteeIndex: fmt.Sprintf("%d", s.CommitteeIndex),
		AttesterIndex:  fmt.Sprintf("%d", s.AttesterIndex),
		Data:           s.Data,
		XMSSSignature:  fmt.Sprintf("%#x", s.XMSSSignature),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *SingleAttestation) UnmarshalJSON(input []byte) error {
	var data singleAttestationJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.CommitteeIndex == "" {
		return errors.New("committee index missing")
	}
	committeeIndex, err := strconv.ParseUint(data.CommitteeIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for committee index")
	}
	s.CommitteeIndex = phase0.CommitteeIndex(committeeIndex)

	if data.AttesterIndex == "" {
		return errors.New("attester index missing")
	}
	attesterIndex, err := strconv.ParseUint(data.AttesterIndex, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for attester index")
	}
	s.AttesterIndex = phase0.ValidatorIndex(attesterIndex)

	if data.Data == nil {
		return errors.New("data missing")
	}
	s.Data = data.Data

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
