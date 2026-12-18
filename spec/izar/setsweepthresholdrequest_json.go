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
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

// setSweepThresholdRequestJSON is the spec representation of the struct.
type setSweepThresholdRequestJSON struct {
	SourceAddress   string `json:"source_address"`
	ValidatorPubkey string `json:"validator_pubkey"`
	Threshold       string `json:"threshold"`
}

// MarshalJSON implements json.Marshaler.
func (s *SetSweepThresholdRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(&setSweepThresholdRequestJSON{
		SourceAddress:   fmt.Sprintf("%#x", s.SourceAddress),
		ValidatorPubkey: fmt.Sprintf("%#x", s.ValidatorPubkey),
		Threshold:       strconv.FormatUint(uint64(s.Threshold), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (s *SetSweepThresholdRequest) UnmarshalJSON(input []byte) error {
	var data setSweepThresholdRequestJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.SourceAddress == "" {
		return errors.New("source address missing")
	}
	sourceAddress, err := hex.DecodeString(strings.TrimPrefix(data.SourceAddress, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for source address")
	}
	if len(sourceAddress) != len(s.SourceAddress) {
		return fmt.Errorf("incorrect length %d for source address", len(sourceAddress))
	}
	copy(s.SourceAddress[:], sourceAddress)

	if data.ValidatorPubkey == "" {
		return errors.New("validator pubkey missing")
	}
	validatorPubkey, err := hex.DecodeString(strings.TrimPrefix(data.ValidatorPubkey, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for validator pubkey")
	}
	if len(validatorPubkey) != len(s.ValidatorPubkey) {
		return fmt.Errorf("incorrect length %d for validator pubkey", len(validatorPubkey))
	}
	copy(s.ValidatorPubkey[:], validatorPubkey)

	if data.Threshold == "" {
		return errors.New("threshold missing")
	}
	threshold, err := strconv.ParseUint(data.Threshold, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for threshold")
	}
	s.Threshold = phase0.Gwei(threshold)

	return nil
}
