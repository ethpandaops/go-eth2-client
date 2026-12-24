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

package mock

import (
	"context"

	"github.com/ethpandaops/go-eth2-client/api"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
)

// PayloadAttestationData obtains payload attestation data for the given options.
func (s *Service) PayloadAttestationData(ctx context.Context,
	opts *api.PayloadAttestationDataOpts,
) (
	*api.Response[*spec.VersionedPayloadAttestationData],
	error,
) {
	if s.PayloadAttestationDataFunc != nil {
		return s.PayloadAttestationDataFunc(ctx, opts)
	}

	version, err := s.epbsVersion()
	if err != nil {
		return nil, err
	}

	attestationData := &gloas.PayloadAttestationData{
		Slot:              opts.Slot,
		PayloadPresent:    true,
		BlobDataAvailable: true,
	}

	data := &spec.VersionedPayloadAttestationData{Version: version}
	switch version {
	case spec.DataVersionIzar:
		data.Izar = attestationData
	case spec.DataVersionHeze:
		data.Heze = attestationData
	default:
		data.Gloas = attestationData
	}

	return &api.Response[*spec.VersionedPayloadAttestationData]{
		Data:     data,
		Metadata: make(map[string]any),
	}, nil
}
