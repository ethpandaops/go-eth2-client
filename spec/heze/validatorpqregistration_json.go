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
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/ethpandaops/go-eth2-client/codecs"
	"github.com/pkg/errors"
)

// validatorPQRegistrationJSON is the spec representation of the struct.
type validatorPQRegistrationJSON struct {
	ValidatorIndex string `json:"validator_index"`
	PQData         string `json:"pq_data"`
	TargetIndex    string `json:"target_index"`
	SweepThreshold string `json:"sweep_threshold"`
	Slot           string `json:"slot"`
}

// MarshalJSON implements json.Marshaler.
func (v *ValidatorPQRegistration) MarshalJSON() ([]byte, error) {
	return json.Marshal(&validatorPQRegistrationJSON{
		ValidatorIndex: strconv.FormatUint(uint64(v.ValidatorIndex), 10),
		PQData:         fmt.Sprintf("%#x", v.PQData),
		TargetIndex:    strconv.FormatUint(uint64(v.TargetIndex), 10),
		SweepThreshold: strconv.FormatUint(uint64(v.SweepThreshold), 10),
		Slot:           strconv.FormatUint(uint64(v.Slot), 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *ValidatorPQRegistration) UnmarshalJSON(input []byte) error {
	raw, err := codecs.RawJSON(&validatorPQRegistrationJSON{}, input)
	if err != nil {
		return err
	}

	if err := v.ValidatorIndex.UnmarshalJSON(raw["validator_index"]); err != nil {
		return errors.Wrap(err, "validator_index")
	}

	var pqDataHex string
	if err := json.Unmarshal(raw["pq_data"], &pqDataHex); err != nil {
		return errors.Wrap(err, "pq_data")
	}

	if pqDataHex == "" {
		return errors.New("pq_data missing")
	}

	pqData, err := hex.DecodeString(strings.TrimPrefix(pqDataHex, "0x"))
	if err != nil {
		return errors.Wrap(err, "invalid value for pq_data")
	}

	if len(pqData) != len(v.PQData) {
		return fmt.Errorf("incorrect length %d for pq_data", len(pqData))
	}

	copy(v.PQData[:], pqData)

	if err := v.TargetIndex.UnmarshalJSON(raw["target_index"]); err != nil {
		return errors.Wrap(err, "target_index")
	}

	sweepThreshold, err := unmarshalUint16(raw["sweep_threshold"])
	if err != nil {
		return errors.Wrap(err, "sweep_threshold")
	}

	v.SweepThreshold = sweepThreshold

	if err := v.Slot.UnmarshalJSON(raw["slot"]); err != nil {
		return errors.Wrap(err, "slot")
	}

	return nil
}

// unmarshalUint16 reads a quoted decimal uint16, as the Beacon API writes integers.
func unmarshalUint16(input []byte) (uint16, error) {
	var str string
	if err := json.Unmarshal(input, &str); err != nil {
		return 0, err
	}

	if str == "" {
		return 0, errors.New("missing")
	}

	value, err := strconv.ParseUint(str, 10, 16)
	if err != nil {
		return 0, err
	}

	return uint16(value), nil
}
