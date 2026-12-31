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
	"errors"
	"fmt"
	"strings"

	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/goccy/go-yaml"
)

// ValidatorDepositRequest represents an execution-layer validator deposit.
type ValidatorDepositRequest struct {
	PublicKey           XMSSPubKey
	VRFRoot             VRFRoot
	ExecutionAddress    bellatrix.ExecutionAddress
	MaxEffectiveBalance phase0.Gwei
	Amount              phase0.Gwei
}

type validatorDepositRequestWire struct {
	PublicKey           string                      `json:"pubkey"                yaml:"pubkey"`
	VRFRoot             string                      `json:"vrf_root"              yaml:"vrf_root"`
	ExecutionAddress    *bellatrix.ExecutionAddress `json:"execution_address"     yaml:"execution_address"`
	MaxEffectiveBalance *phase0.Gwei                `json:"max_effective_balance" yaml:"max_effective_balance"`
	Amount              *phase0.Gwei                `json:"amount"                yaml:"amount"`
}

func (d *ValidatorDepositRequest) wire() validatorDepositRequestWire {
	return validatorDepositRequestWire{
		PublicKey:           fmt.Sprintf("%#x", d.PublicKey),
		VRFRoot:             fmt.Sprintf("%#x", d.VRFRoot),
		ExecutionAddress:    &d.ExecutionAddress,
		MaxEffectiveBalance: &d.MaxEffectiveBalance,
		Amount:              &d.Amount,
	}
}

// MarshalJSON implements json.Marshaler.
func (d *ValidatorDepositRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.wire())
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *ValidatorDepositRequest) UnmarshalJSON(input []byte) error {
	var data validatorDepositRequestWire
	if err := json.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

// MarshalYAML implements yaml.Marshaler.
func (d *ValidatorDepositRequest) MarshalYAML() ([]byte, error) {
	return yaml.MarshalWithOptions(d.wire(), yaml.Flow(true))
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *ValidatorDepositRequest) UnmarshalYAML(input []byte) error {
	var data validatorDepositRequestWire
	if err := yaml.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

func (d *ValidatorDepositRequest) unpack(data validatorDepositRequestWire) error {
	var decoded ValidatorDepositRequest
	if err := decodeDepositHex(decoded.PublicKey[:], data.PublicKey); err != nil {
		return fmt.Errorf("pubkey: %w", err)
	}
	if err := decodeDepositHex(decoded.VRFRoot[:], data.VRFRoot); err != nil {
		return fmt.Errorf("vrf_root: %w", err)
	}
	if data.ExecutionAddress == nil {
		return errors.New("execution_address missing")
	}
	decoded.ExecutionAddress = *data.ExecutionAddress
	if data.MaxEffectiveBalance == nil {
		return errors.New("max_effective_balance missing")
	}
	decoded.MaxEffectiveBalance = *data.MaxEffectiveBalance
	if data.Amount == nil {
		return errors.New("amount missing")
	}
	decoded.Amount = *data.Amount
	*d = decoded

	return nil
}

// BuilderDepositRequest represents an execution-layer builder deposit.
type BuilderDepositRequest struct {
	PublicKey        XMSSPubKey
	ExecutionAddress bellatrix.ExecutionAddress
	Amount           phase0.Gwei
}

type builderDepositRequestWire struct {
	PublicKey        string                      `json:"pubkey"            yaml:"pubkey"`
	ExecutionAddress *bellatrix.ExecutionAddress `json:"execution_address" yaml:"execution_address"`
	Amount           *phase0.Gwei                `json:"amount"            yaml:"amount"`
}

func (d *BuilderDepositRequest) wire() builderDepositRequestWire {
	return builderDepositRequestWire{
		PublicKey:        fmt.Sprintf("%#x", d.PublicKey),
		ExecutionAddress: &d.ExecutionAddress,
		Amount:           &d.Amount,
	}
}

// MarshalJSON implements json.Marshaler.
func (d *BuilderDepositRequest) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.wire())
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *BuilderDepositRequest) UnmarshalJSON(input []byte) error {
	var data builderDepositRequestWire
	if err := json.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

// MarshalYAML implements yaml.Marshaler.
func (d *BuilderDepositRequest) MarshalYAML() ([]byte, error) {
	return yaml.MarshalWithOptions(d.wire(), yaml.Flow(true))
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *BuilderDepositRequest) UnmarshalYAML(input []byte) error {
	var data builderDepositRequestWire
	if err := yaml.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

func (d *BuilderDepositRequest) unpack(data builderDepositRequestWire) error {
	var decoded BuilderDepositRequest
	if err := decodeDepositHex(decoded.PublicKey[:], data.PublicKey); err != nil {
		return fmt.Errorf("pubkey: %w", err)
	}
	if data.ExecutionAddress == nil {
		return errors.New("execution_address missing")
	}
	decoded.ExecutionAddress = *data.ExecutionAddress
	if data.Amount == nil {
		return errors.New("amount missing")
	}
	decoded.Amount = *data.Amount
	*d = decoded

	return nil
}

// PendingValidatorDeposit is a validator deposit awaiting epoch processing.
type PendingValidatorDeposit struct {
	PublicKey           XMSSPubKey
	VRFRoot             VRFRoot
	ExecutionAddress    bellatrix.ExecutionAddress
	MaxEffectiveBalance phase0.Gwei
	Amount              phase0.Gwei
	Slot                phase0.Slot
}

type pendingValidatorDepositWire struct {
	PublicKey           string                      `json:"pubkey"                yaml:"pubkey"`
	VRFRoot             string                      `json:"vrf_root"              yaml:"vrf_root"`
	ExecutionAddress    *bellatrix.ExecutionAddress `json:"execution_address"     yaml:"execution_address"`
	MaxEffectiveBalance *phase0.Gwei                `json:"max_effective_balance" yaml:"max_effective_balance"`
	Amount              *phase0.Gwei                `json:"amount"                yaml:"amount"`
	Slot                *phase0.Slot                `json:"slot"                  yaml:"slot"`
}

func (d *PendingValidatorDeposit) wire() pendingValidatorDepositWire {
	return pendingValidatorDepositWire{
		PublicKey:           fmt.Sprintf("%#x", d.PublicKey),
		VRFRoot:             fmt.Sprintf("%#x", d.VRFRoot),
		ExecutionAddress:    &d.ExecutionAddress,
		MaxEffectiveBalance: &d.MaxEffectiveBalance,
		Amount:              &d.Amount,
		Slot:                &d.Slot,
	}
}

// MarshalJSON implements json.Marshaler.
func (d *PendingValidatorDeposit) MarshalJSON() ([]byte, error) {
	return json.Marshal(d.wire())
}

// UnmarshalJSON implements json.Unmarshaler.
func (d *PendingValidatorDeposit) UnmarshalJSON(input []byte) error {
	var data pendingValidatorDepositWire
	if err := json.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

// MarshalYAML implements yaml.Marshaler.
func (d *PendingValidatorDeposit) MarshalYAML() ([]byte, error) {
	return yaml.MarshalWithOptions(d.wire(), yaml.Flow(true))
}

// UnmarshalYAML implements yaml.Unmarshaler.
func (d *PendingValidatorDeposit) UnmarshalYAML(input []byte) error {
	var data pendingValidatorDepositWire
	if err := yaml.Unmarshal(input, &data); err != nil {
		return err
	}

	return d.unpack(data)
}

func (d *PendingValidatorDeposit) unpack(data pendingValidatorDepositWire) error {
	var decoded PendingValidatorDeposit
	if err := decodeDepositHex(decoded.PublicKey[:], data.PublicKey); err != nil {
		return fmt.Errorf("pubkey: %w", err)
	}
	if err := decodeDepositHex(decoded.VRFRoot[:], data.VRFRoot); err != nil {
		return fmt.Errorf("vrf_root: %w", err)
	}
	if data.ExecutionAddress == nil {
		return errors.New("execution_address missing")
	}
	decoded.ExecutionAddress = *data.ExecutionAddress
	if data.MaxEffectiveBalance == nil {
		return errors.New("max_effective_balance missing")
	}
	decoded.MaxEffectiveBalance = *data.MaxEffectiveBalance
	if data.Amount == nil {
		return errors.New("amount missing")
	}
	decoded.Amount = *data.Amount
	if data.Slot == nil {
		return errors.New("slot missing")
	}
	decoded.Slot = *data.Slot
	*d = decoded

	return nil
}

func decodeDepositHex(dst []byte, input string) error {
	input = strings.TrimPrefix(input, "0x")
	if len(input) != 2*len(dst) {
		return fmt.Errorf("expected %d hex digits, got %d", 2*len(dst), len(input))
	}

	_, err := hex.Decode(dst, []byte(input))

	return err
}
