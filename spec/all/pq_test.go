package all_test

import (
	"encoding/json"
	"testing"

	bitfield "github.com/OffchainLabs/go-bitfield"
	"github.com/ethpandaops/go-eth2-client/spec/all"
	"github.com/ethpandaops/go-eth2-client/spec/izar"
	"github.com/ethpandaops/go-eth2-client/spec/phase0"
	"github.com/ethpandaops/go-eth2-client/spec/pq"
	"github.com/ethpandaops/go-eth2-client/spec/version"
	dynssz "github.com/pk910/dynamic-ssz"
	"github.com/stretchr/testify/require"
)

func pqMinimalSpecs() map[string]any {
	return map[string]any{
		"SLOTS_PER_HISTORICAL_ROOT":    uint64(64),
		"EPOCHS_PER_HISTORICAL_VECTOR": uint64(64),
		"EPOCHS_PER_SLASHINGS_VECTOR":  uint64(64),
		"SLOTS_PER_EPOCH":              uint64(8),
		"MIN_SEED_LOOKAHEAD":           uint64(1),
		"PTC_SIZE_IZAR":                uint64(8),
		"MAX_COMMITTEES_PER_SLOT":      uint64(4),
		"MAX_ATTESTER_SLASHINGS_PQ":    uint64(32),
	}
}

func TestPQSignedBeaconBlockView(t *testing.T) {
	ds := dynssz.NewDynSsz(pqMinimalSpecs())

	block := &pq.SignedBeaconBlock{
		Message: &pq.BeaconBlock{
			Slot: 5,
			Body: &pq.BeaconBlockBody{
				Attestations: []*pq.Attestation{{
					AggregationBits: bitfield.NewBitlist(2),
					Data:            &phase0.AttestationData{Slot: 4, Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
					Signatures:      []izar.XMSSSignature{{0x05}, {0x06}},
					CommitteeBits:   bitfield.Bitvector64{0x01},
				}},
				AttesterSlashings: []*pq.AttesterSlashing{{
					Attestation1: &pq.IndexedAttestation{
						AttestingIndices: []uint64{1},
						Data:             &phase0.AttestationData{Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
						Signatures:       []izar.XMSSSignature{{0x09}},
					},
					Attestation2: &pq.IndexedAttestation{
						AttestingIndices: []uint64{1},
						Data:             &phase0.AttestationData{Slot: 1, Source: &phase0.Checkpoint{}, Target: &phase0.Checkpoint{}},
						Signatures:       []izar.XMSSSignature{{0x0a}},
					},
				}},
				ProposerSlashings: []*izar.ProposerSlashing{{
					SignedHeader1: &izar.SignedBeaconBlockHeader{
						Message:   &phase0.BeaconBlockHeader{Slot: 3},
						Signature: izar.XMSSSignature{0x07},
					},
					SignedHeader2: &izar.SignedBeaconBlockHeader{
						Message:   &phase0.BeaconBlockHeader{Slot: 3},
						Signature: izar.XMSSSignature{0x08},
					},
				}},
			},
		},
	}
	block.Signature[0] = 0x2a
	block.Message.Body.VRFReveal[0][0] = 0x01

	encoded, err := ds.MarshalSSZ(block)
	require.NoError(t, err)

	root, err := ds.HashTreeRoot(block.Message)
	require.NoError(t, err)

	union := &all.SignedBeaconBlock{Version: version.DataVersionPQ}
	require.NoError(t, ds.UnmarshalSSZ(union, encoded))
	require.Equal(t, uint32(0x2a), union.Signature.LeafIndex())
	require.Len(t, union.Message.Body.Attestations, 1)
	require.Equal(t, []izar.XMSSSignature{{0x05}, {0x06}}, union.Message.Body.Attestations[0].Signatures)
	require.Len(t, union.Message.Body.AttesterSlashings, 1)
	require.Equal(t, []izar.XMSSSignature{{0x0a}}, union.Message.Body.AttesterSlashings[0].Attestation2.Signatures)
	require.Len(t, union.Message.Body.ProposerSlashings, 1)
	require.Equal(t, version.DataVersionPQ, union.Message.Body.ProposerSlashings[0].SignedHeader1.Version)
	require.Equal(t, izar.XMSSSignature{0x08}, union.Message.Body.ProposerSlashings[0].SignedHeader2.Signature)

	t.Logf("block root %x", root)

	unionRoot, err := ds.HashTreeRoot(union.Message)
	require.NoError(t, err)
	require.Equal(t, root, unionRoot)

	reencoded, err := ds.MarshalSSZ(union)
	require.NoError(t, err)
	require.Equal(t, encoded, reencoded)

	marshaled, err := json.Marshal(union)
	require.NoError(t, err)

	fromJSON := &pq.SignedBeaconBlock{}
	require.NoError(t, json.Unmarshal(marshaled, fromJSON))

	jsonRoot, err := ds.HashTreeRoot(fromJSON.Message)
	require.NoError(t, err)
	require.Equal(t, root, jsonRoot)

	// The versioned conversion fills the PQ arm, for a container pq-orbit
	// changes and for one it shares with Izar.
	versioned, err := union.ToVersioned()
	require.NoError(t, err)
	require.Equal(t, version.DataVersionPQ, versioned.Version)
	require.NotNil(t, versioned.PQ)
	require.Nil(t, versioned.Izar)

	roundTripped := &all.SignedBeaconBlock{}
	require.NoError(t, roundTripped.FromVersioned(versioned))

	roundTrippedRoot, err := ds.HashTreeRoot(roundTripped.Message)
	require.NoError(t, err)
	require.Equal(t, root, roundTrippedRoot)

	validator := &all.Validator{Version: version.DataVersionPQ, ValidatorVersion: 1, EffectiveBalance: 32000000000}
	versionedValidator, err := validator.ToVersioned()
	require.NoError(t, err)
	require.NotNil(t, versionedValidator.PQ)
	require.Nil(t, versionedValidator.Izar)

	_, err = versionedValidator.PublicKey()
	require.NoError(t, err)

	roundTrippedValidator := &all.Validator{}
	require.NoError(t, roundTrippedValidator.FromVersioned(versionedValidator))
	require.Equal(t, version.DataVersionPQ, roundTrippedValidator.Version)
	require.Equal(t, uint8(1), roundTrippedValidator.ValidatorVersion)
}
