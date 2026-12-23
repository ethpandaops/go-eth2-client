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
	"fmt"
	"strconv"

	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
)

type attestingSetJSON struct {
	Epoch               string   `json:"epoch"`
	Core                []string `json:"core"`
	Orbit               []string `json:"orbit"`
	OrbitCandidateCount string   `json:"orbit_candidate_count"`
}

// MarshalJSON implements json.Marshaler.
func (a AttestingSet) MarshalJSON() ([]byte, error) {
	return json.Marshal(&attestingSetJSON{
		Epoch:               fmt.Sprintf("%d", a.Epoch),
		Core:                validatorIndicesToStrings(a.Core),
		Orbit:               validatorIndicesToStrings(a.Orbit),
		OrbitCandidateCount: strconv.FormatUint(a.OrbitCandidateCount, 10),
	})
}

// UnmarshalJSON implements json.Unmarshaler.
func (a *AttestingSet) UnmarshalJSON(input []byte) error {
	var data attestingSetJSON
	if err := json.Unmarshal(input, &data); err != nil {
		return errors.Wrap(err, "invalid JSON")
	}

	if data.Epoch == "" {
		return errors.New("epoch missing")
	}
	epoch, err := strconv.ParseUint(data.Epoch, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for epoch")
	}
	a.Epoch = phase0.Epoch(epoch)

	if data.Core == nil {
		return errors.New("core missing")
	}
	a.Core, err = validatorIndicesFromStrings(data.Core)
	if err != nil {
		return errors.Wrap(err, "invalid value for core")
	}

	if data.Orbit == nil {
		return errors.New("orbit missing")
	}
	a.Orbit, err = validatorIndicesFromStrings(data.Orbit)
	if err != nil {
		return errors.Wrap(err, "invalid value for orbit")
	}

	if data.OrbitCandidateCount == "" {
		return errors.New("orbit candidate count missing")
	}
	a.OrbitCandidateCount, err = strconv.ParseUint(data.OrbitCandidateCount, 10, 64)
	if err != nil {
		return errors.Wrap(err, "invalid value for orbit candidate count")
	}

	return nil
}

func validatorIndicesToStrings(indices []phase0.ValidatorIndex) []string {
	res := make([]string, len(indices))
	for i := range indices {
		res[i] = strconv.FormatUint(uint64(indices[i]), 10)
	}

	return res
}

func validatorIndicesFromStrings(input []string) ([]phase0.ValidatorIndex, error) {
	res := make([]phase0.ValidatorIndex, len(input))
	for i := range input {
		value, err := strconv.ParseUint(input[i], 10, 64)
		if err != nil {
			return nil, err
		}
		res[i] = phase0.ValidatorIndex(value)
	}

	return res, nil
}
