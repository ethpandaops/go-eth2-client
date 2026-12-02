package http

import (
	"context"
	"testing"

	"github.com/ethpandaops/go-eth2-client/api"
	apiv1 "github.com/ethpandaops/go-eth2-client/api/v1"
	"github.com/ethpandaops/go-eth2-client/spec/heze"
	"github.com/r3labs/sse/v2"
	"github.com/stretchr/testify/require"
)

func TestInclusionListEvent(t *testing.T) {
	data := []byte(`{"version":"heze","data":{"message":{"slot":"277381","validator_index":"412","dependent_root":"0x5793a892cd76b015aaaaaf8251a3061bbdb79cb7547fd926208e9beffec67e96","transactions":["0x02f8b0","0x06c0"]},"signature":"0x946643c1b1d601a969fa99680e7d27701ad7c98ab4569caa6d76ed523cc74c1aa81361737ca37e42a21ae659d390bf580166086ccb6b412ad9463eceb31a1a54ac2c9b1c5238181f2ea7cb85750d332763908746f6035bfad655228a4ce45440"}}`)
	msg := &sse.Event{Event: []byte("inclusion_list"), Data: data}
	s := &Service{}

	var specific *heze.SignedInclusionList
	s.handleEvent(context.Background(), msg, &api.EventsOpts{
		InclusionListHandler: func(_ context.Context, il *heze.SignedInclusionList) { specific = il },
	})
	require.NotNil(t, specific)
	require.Equal(t, uint64(277381), uint64(specific.Message.Slot))
	require.Equal(t, uint64(412), uint64(specific.Message.ValidatorIndex))
	require.Equal(t, byte(0x57), specific.Message.DependentRoot[0])
	require.Len(t, specific.Message.Transactions, 2)
	require.Equal(t, []byte{0x06, 0xc0}, []byte(specific.Message.Transactions[1]))

	var generic *apiv1.Event
	s.handleEvent(context.Background(), msg, &api.EventsOpts{
		Handler: func(e *apiv1.Event) { generic = e },
	})
	require.NotNil(t, generic)
	require.Equal(t, "inclusion_list", generic.Topic)
	require.Equal(t, specific, generic.Data)

	require.NoError(t, s.checkEventSpecificHandler(&api.EventsOpts{InclusionListHandler: func(context.Context, *heze.SignedInclusionList) {}}, "inclusion_list"))
}
