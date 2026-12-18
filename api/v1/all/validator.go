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

package all

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	specall "github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/version"
)

// Validator contains the fork-agnostic spec validator plus additional fields.
type Validator struct {
	Index     phase0.ValidatorIndex
	Balance   phase0.Gwei
	Status    apiv1.ValidatorState
	Validator *specall.Validator
}

// validatorJSON is the spec representation of the struct.
type validatorJSON struct {
	Index     string               `json:"index"`
	Balance   string               `json:"balance"`
	Status    apiv1.ValidatorState `json:"status"`
	Validator json.RawMessage      `json:"validator"`
}

// validatorIdentificationJSON contains fields that identify the fork of the validator.
type validatorIdentificationJSON struct {
	PublicKey string `json:"pubkey"`
}

// MarshalJSON implements json.Marshaler.
func (v *Validator) MarshalJSON() ([]byte, error) {
	if v.Validator == nil {
		return nil, errors.New("validator missing")
	}

	validator, err := json.Marshal(v.Validator)
	if err != nil {
		return nil, err
	}

	return json.Marshal(&validatorJSON{
		Index:     fmt.Sprintf("%d", v.Index),
		Balance:   fmt.Sprintf("%d", v.Balance),
		Status:    v.Status,
		Validator: validator,
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (v *Validator) UnmarshalJSON(input []byte) error {
	var data validatorJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Join(errors.New("invalid JSON"), err)
	}

	if data.Index == "" {
		return errors.New("index missing")
	}

	index, err := strconv.ParseUint(data.Index, 10, 64)
	if err != nil {
		return errors.Join(errors.New("invalid value for index"), err)
	}

	if data.Balance == "" {
		return errors.New("balance missing")
	}

	balance, err := strconv.ParseUint(data.Balance, 10, 64)
	if err != nil {
		return errors.Join(errors.New("invalid value for balance"), err)
	}

	if len(data.Validator) == 0 || string(data.Validator) == "null" {
		return errors.New("validator missing")
	}

	var id validatorIdentificationJSON
	if err := json.Unmarshal(data.Validator, &id); err != nil {
		return errors.Join(errors.New("invalid validator"), err)
	}

	validator := &specall.Validator{Version: version.DataVersionPhase0}
	if len(strings.TrimPrefix(id.PublicKey, "0x")) == 2*izar.XMSSPubKeySize {
		validator.Version = version.DataVersionIzar
	}

	if err := json.Unmarshal(data.Validator, validator); err != nil {
		return errors.Join(errors.New("invalid validator"), err)
	}

	v.Index = phase0.ValidatorIndex(index)
	v.Balance = phase0.Gwei(balance)
	v.Status = data.Status
	v.Validator = validator

	return nil
}

// String returns a string version of the structure.
func (v *Validator) String() string {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("ERR: %v", err)
	}

	return string(data)
}

// ToVersioned converts v into a *apiv1.Validator.
func (v *Validator) ToVersioned() (*apiv1.Validator, error) {
	if v.Validator == nil {
		return nil, errors.New("validator missing")
	}

	validator, err := v.Validator.ToVersioned()
	if err != nil {
		return nil, err
	}

	return &apiv1.Validator{
		Index:     v.Index,
		Balance:   v.Balance,
		Status:    v.Status,
		Validator: validator,
	}, nil
}

// FromVersioned populates v from src.
func (v *Validator) FromVersioned(src *apiv1.Validator) error {
	if src == nil || src.Validator == nil {
		return errors.New("validator missing")
	}

	validator := &specall.Validator{}
	if err := validator.FromVersioned(src.Validator); err != nil {
		return err
	}

	v.Index = src.Index
	v.Balance = src.Balance
	v.Status = src.Status
	v.Validator = validator

	return nil
}
