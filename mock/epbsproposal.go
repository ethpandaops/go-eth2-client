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
	"math/big"

	"github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/api"
	apiv1gloas "github.com/ethpandaops/go-eth2-client/api/v1/gloas"
	apiv1heze "github.com/ethpandaops/go-eth2-client/api/v1/heze"
	apiv1izar "github.com/ethpandaops/go-eth2-client/api/v1/izar"
	"github.com/ethpandaops/go-eth2-client/spec"
	"github.com/ethpandaops/go-eth2-client/spec/altair"
	"github.com/ethpandaops/go-eth2-client/spec/bellatrix"
	"github.com/ethpandaops/go-eth2-client/spec/capella"
	"github.com/ethpandaops/go-eth2-client/spec/deneb"
	"github.com/ethpandaops/go-eth2-client/spec/electra"
	"github.com/ethpandaops/go-eth2-client/spec/gloas"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/holiman/uint256"
)

// EPBSProposal fetches an ePBS proposal for signing.
//
// The response follows opts.IncludePayload, since that is the axis a caller is
// most likely to be exercising: with it set the proposal carries the envelope,
// blobs and proofs needed to publish from anywhere, and without it only a block.
func (s *Service) EPBSProposal(ctx context.Context,
	opts *api.EPBSProposalOpts,
) (
	*api.Response[*api.VersionedEPBSProposal],
	error,
) {
	if s.EPBSProposalFunc != nil {
		return s.EPBSProposalFunc(ctx, opts)
	}

	version, err := s.epbsVersion()
	if err != nil {
		return nil, err
	}

	proposal := &api.VersionedEPBSProposal{
		Version:                  version,
		ConsensusValue:           big.NewInt(1),
		ExecutionValue:           big.NewInt(2),
		ExecutionPayloadIncluded: opts.IncludePayload != nil && *opts.IncludePayload,
	}

	// The mock serves mainnet-preset data, so the generated Body.HashTreeRoot
	// is the correct root here -- unlike the http client, which decodes
	// against whatever preset the connected node runs and so cannot use it.
	var bodyRoot [32]byte

	switch version {
	case spec.DataVersionIzar:
		block := mockIzarBeaconBlock(opts)

		bodyRoot, err = block.Body.HashTreeRoot()
		if err != nil {
			return nil, err
		}

		if proposal.ExecutionPayloadIncluded {
			proposal.IzarContents = &apiv1izar.BlockContents{
				Block:                    block,
				ExecutionPayloadEnvelope: mockIzarExecutionPayloadEnvelope(),
				KZGProofs:                []deneb.KZGProof{},
				Blobs:                    []deneb.Blob{},
			}
		} else {
			proposal.Izar = block
		}
	case spec.DataVersionHeze:
		block := mockHezeBeaconBlock(opts)

		bodyRoot, err = block.Body.HashTreeRoot()
		if err != nil {
			return nil, err
		}

		if proposal.ExecutionPayloadIncluded {
			proposal.HezeContents = &apiv1heze.BlockContents{
				Block:                    block,
				ExecutionPayloadEnvelope: mockHezeExecutionPayloadEnvelope(),
				KZGProofs:                []deneb.KZGProof{},
				Blobs:                    []deneb.Blob{},
			}
		} else {
			proposal.Heze = block
		}
	default:
		block := mockGloasBeaconBlock(opts)

		bodyRoot, err = block.Body.HashTreeRoot()
		if err != nil {
			return nil, err
		}

		if proposal.ExecutionPayloadIncluded {
			proposal.GloasContents = &apiv1gloas.BlockContents{
				Block:                    block,
				ExecutionPayloadEnvelope: mockGloasExecutionPayloadEnvelope(),
				KZGProofs:                []deneb.KZGProof{},
				Blobs:                    []deneb.Blob{},
			}
		} else {
			proposal.Gloas = block
		}
	}

	root := phase0.Root(bodyRoot)
	proposal.BeaconBlockBodyRoot = &root

	return &api.Response[*api.VersionedEPBSProposal]{
		Data:     proposal,
		Metadata: make(map[string]any),
	}, nil
}

// mockIzarBeaconBlock is mockGloasBeaconBlock for Izar, echoing back the VRF
// reveal that takes the place of the RANDAO reveal.
func mockIzarBeaconBlock(opts *api.EPBSProposalOpts) *izar.BeaconBlock {
	body := &izar.BeaconBlockBody{
		Graffiti:          opts.Graffiti,
		ProposerSlashings: []*izar.ProposerSlashing{},
		AttesterSlashings: []*izar.AttesterSlashing{},
		Attestations:      []*izar.Attestation{},
		SignedExecutionPayloadBid: &izar.SignedExecutionPayloadBid{
			Message: &gloas.ExecutionPayloadBid{
				Slot:               opts.Slot,
				BlobKZGCommitments: []deneb.KZGCommitment{},
			},
		},
		ParentExecutionRequests: mockIzarExecutionRequests(),
	}
	if opts.VRFReveal != nil {
		body.VRFReveal = *opts.VRFReveal
	}

	return &izar.BeaconBlock{
		Slot: opts.Slot,
		Body: body,
	}
}

// mockHezeBeaconBlock is mockGloasBeaconBlock for Heze.
func mockHezeBeaconBlock(opts *api.EPBSProposalOpts) *heze.BeaconBlock {
	return &heze.BeaconBlock{
		Slot: opts.Slot,
		Body: &heze.BeaconBlockBody{
			RANDAOReveal:      opts.RandaoReveal,
			Graffiti:          opts.Graffiti,
			ProposerSlashings: []*phase0.ProposerSlashing{},
			AttesterSlashings: []*gloas.AttesterSlashing{},
			Attestations:      []*gloas.Attestation{},
			VoluntaryExits:    []*phase0.SignedVoluntaryExit{},
			SyncAggregate: &altair.SyncAggregate{
				SyncCommitteeBits: bitfield.NewBitvector512(),
			},
			BLSToExecutionChanges: []*capella.SignedBLSToExecutionChange{},
			SignedExecutionPayloadBid: &gloas.SignedExecutionPayloadBid{
				Message: &gloas.ExecutionPayloadBid{
					Slot:               opts.Slot,
					BlobKZGCommitments: []deneb.KZGCommitment{},
				},
			},
			PayloadAttestations:     []*gloas.PayloadAttestation{},
			ParentExecutionRequests: mockHezeExecutionRequests(),
		},
	}
}

// mockGloasBeaconBlock returns a block for the requested slot, echoing back the
// RANDAO reveal and graffiti so that a caller's own consistency checks pass.
func mockGloasBeaconBlock(opts *api.EPBSProposalOpts) *gloas.BeaconBlock {
	return &gloas.BeaconBlock{
		Slot: opts.Slot,
		Body: &gloas.BeaconBlockBody{
			RANDAOReveal: opts.RandaoReveal,
			Graffiti:     opts.Graffiti,
			ETH1Data: &phase0.ETH1Data{
				BlockHash: make([]byte, phase0.Hash32Length),
			},
			ProposerSlashings: []*phase0.ProposerSlashing{},
			AttesterSlashings: []*gloas.AttesterSlashing{},
			Attestations:      []*gloas.Attestation{},
			Deposits:          []*phase0.Deposit{},
			VoluntaryExits:    []*phase0.SignedVoluntaryExit{},
			SyncAggregate: &altair.SyncAggregate{
				SyncCommitteeBits: bitfield.NewBitvector512(),
			},
			BLSToExecutionChanges: []*capella.SignedBLSToExecutionChange{},
			SignedExecutionPayloadBid: &gloas.SignedExecutionPayloadBid{
				Message: &gloas.ExecutionPayloadBid{
					Slot:               opts.Slot,
					BlobKZGCommitments: []deneb.KZGCommitment{},
				},
			},
			PayloadAttestations:     []*gloas.PayloadAttestation{},
			ParentExecutionRequests: mockGloasExecutionRequests(),
		},
	}
}

// mockGloasExecutionPayloadEnvelope returns an envelope with every nilable field
// of its payload set.  BaseFeePerGas matters most: it is a *uint256.Int, so a
// consumer that reads it rather than the marshaled JSON dereferences nil.  The
// JSON marshaler itself substitutes a zero, which means an unset one would
// otherwise go unnoticed.
func mockGloasExecutionPayloadEnvelope() *gloas.ExecutionPayloadEnvelope {
	return &gloas.ExecutionPayloadEnvelope{
		Payload: &gloas.ExecutionPayload{
			BaseFeePerGas:   uint256.NewInt(1),
			ExtraData:       []byte{},
			Transactions:    []bellatrix.Transaction{},
			Withdrawals:     []*capella.Withdrawal{},
			BlockAccessList: []byte{},
		},
		ExecutionRequests: mockGloasExecutionRequests(),
	}
}

// mockGloasExecutionRequests returns execution requests with every list
// allocated, so that the container round-trips through JSON unchanged.
func mockGloasExecutionRequests() *gloas.ExecutionRequests {
	return &gloas.ExecutionRequests{
		Deposits:        []*electra.DepositRequest{},
		Withdrawals:     []*electra.WithdrawalRequest{},
		Consolidations:  []*electra.ConsolidationRequest{},
		BuilderDeposits: []*gloas.BuilderDepositRequest{},
		BuilderExits:    []*gloas.BuilderExitRequest{},
	}
}

// mockHezeExecutionPayloadEnvelope returns a Heze envelope with every nilable
// field of its payload and requests set.
func mockHezeExecutionPayloadEnvelope() *heze.ExecutionPayloadEnvelope {
	return &heze.ExecutionPayloadEnvelope{
		Payload: &gloas.ExecutionPayload{
			BaseFeePerGas:   uint256.NewInt(1),
			ExtraData:       []byte{},
			Transactions:    []bellatrix.Transaction{},
			Withdrawals:     []*capella.Withdrawal{},
			BlockAccessList: []byte{},
		},
		ExecutionRequests: mockHezeExecutionRequests(),
	}
}

// mockHezeExecutionRequests returns Heze execution requests with every list
// allocated, so that the container round-trips through JSON unchanged.
func mockHezeExecutionRequests() *heze.ExecutionRequests {
	return &heze.ExecutionRequests{
		Deposits:                 []*electra.DepositRequest{},
		Withdrawals:              []*electra.WithdrawalRequest{},
		Consolidations:           []*electra.ConsolidationRequest{},
		BuilderDeposits:          []*gloas.BuilderDepositRequest{},
		BuilderExits:             []*gloas.BuilderExitRequest{},
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{},
	}
}

// mockIzarExecutionPayloadEnvelope returns an Izar envelope with every nilable
// field of its payload and requests set.
func mockIzarExecutionPayloadEnvelope() *izar.ExecutionPayloadEnvelope {
	return &izar.ExecutionPayloadEnvelope{
		Payload: &gloas.ExecutionPayload{
			BaseFeePerGas:   uint256.NewInt(1),
			ExtraData:       []byte{},
			Transactions:    []bellatrix.Transaction{},
			Withdrawals:     []*capella.Withdrawal{},
			BlockAccessList: []byte{},
		},
		ExecutionRequests: mockIzarExecutionRequests(),
	}
}

// mockIzarExecutionRequests returns Izar execution requests with every list
// allocated, so that the container round-trips through JSON unchanged.
func mockIzarExecutionRequests() *izar.ExecutionRequests {
	return &izar.ExecutionRequests{
		Deposits:                 []*electra.DepositRequest{},
		Withdrawals:              []*electra.WithdrawalRequest{},
		Consolidations:           []*electra.ConsolidationRequest{},
		BuilderDeposits:          []*gloas.BuilderDepositRequest{},
		BuilderExits:             []*gloas.BuilderExitRequest{},
		ValidatorPQRegistrations: []*heze.ValidatorPQRegistrationRequest{},
		BuilderPQRegistrations:   []*heze.BuilderPQRegistrationRequest{},
		VoluntaryExits:           []*izar.VoluntaryExitRequest{},
		SweepThresholds:          []*izar.SetSweepThresholdRequest{},
	}
}
