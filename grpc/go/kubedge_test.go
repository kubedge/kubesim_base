package kubedge

import (
	"testing"

	"github.com/golang/protobuf/proto"
)

// Every message in the contract survives a wire encode/decode unchanged.
func TestMessagesRoundTrip(t *testing.T) {
	const imsi = "001010123456789"
	cases := []struct {
		in, out proto.Message
	}{
		{&EnodeRequest{Protocol: "X1000001"}, &EnodeRequest{}},
		{&EPCReply{Message: "ok"}, &EPCReply{}},
		{&UERequest{Network: "Bluetooth"}, &UERequest{}},
		{&SIMReply{Message: "ok"}, &SIMReply{}},
		{&MME_PDN_CONNECT_MSG{Imsi: imsi}, &MME_PDN_CONNECT_MSG{}},
		{&MME_PDN_DISCONNECT_MSG{Imsi: imsi}, &MME_PDN_DISCONNECT_MSG{}},
		{&MME_ATTACH_MSG{Imsi: imsi}, &MME_ATTACH_MSG{}},
		{&MME_DETACH_MSG{Imsi: imsi}, &MME_DETACH_MSG{}},
		{&MME_HO_MSG{Imsi: imsi}, &MME_HO_MSG{}},
		{&MME_TAU_MSG{Imsi: imsi}, &MME_TAU_MSG{}},
		{&MME_SERVICE_REQUEST_MSG{Imsi: imsi}, &MME_SERVICE_REQUEST_MSG{}},
		{&SGW_SESSION_CREATION_MSG{Imsi: imsi}, &SGW_SESSION_CREATION_MSG{}},
		{&SGW_SESSION_DELETION_MSG{Imsi: imsi}, &SGW_SESSION_DELETION_MSG{}},
		{&SGW_BEARER_CREATION_MSG{Imsi: imsi}, &SGW_BEARER_CREATION_MSG{}},
		{&SGW_BEARER_DELETION_MSG{Imsi: imsi}, &SGW_BEARER_DELETION_MSG{}},
		{&SGW_BEARER_MODIFICATION_MSG{Imsi: imsi}, &SGW_BEARER_MODIFICATION_MSG{}},
		{&SGW_DEDICATED_BEARER_ACTIVATE_MSG{Imsi: imsi}, &SGW_DEDICATED_BEARER_ACTIVATE_MSG{}},
		{&SGW_DEDICATED_BEARER_DEACTIVATE_MSG{Imsi: imsi}, &SGW_DEDICATED_BEARER_DEACTIVATE_MSG{}},
		{&ENB_RRC_CONN_SETUP_MSG{Imsi: imsi}, &ENB_RRC_CONN_SETUP_MSG{}},
		{&ENB_S1_SIG_CONN_SETUP_MSG{Imsi: imsi}, &ENB_S1_SIG_CONN_SETUP_MSG{}},
		{&ENB_INITIAL_CTXT_SETUP_MSG{Imsi: imsi}, &ENB_INITIAL_CTXT_SETUP_MSG{}},
		{&ENB_UE_CTX_RELEASE_MSG{Imsi: imsi}, &ENB_UE_CTX_RELEASE_MSG{}},
		{&ENB_X2HO_PREP_OUT_MSG{Imsi: imsi}, &ENB_X2HO_PREP_OUT_MSG{}},
		{&ENB_X2HO_PREP_IN_MSG{Imsi: imsi}, &ENB_X2HO_PREP_IN_MSG{}},
		{&ENB_X2HO_EXEC_OUT_MSG{Imsi: imsi}, &ENB_X2HO_EXEC_OUT_MSG{}},
		{&ENB_X2HO_EXEC_IN_MSG{Imsi: imsi}, &ENB_X2HO_EXEC_IN_MSG{}},
		{&ENB_ERAB_SETUP_MSG{Imsi: imsi}, &ENB_ERAB_SETUP_MSG{}},
		{&ENB_ERAB_RELEASE_MSG{Imsi: imsi}, &ENB_ERAB_RELEASE_MSG{}},
	}
	for _, c := range cases {
		name := proto.MessageName(c.in)
		t.Run(name, func(t *testing.T) {
			b, err := proto.Marshal(c.in)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if len(b) == 0 {
				t.Fatal("marshal produced no bytes for a populated message")
			}
			if err := proto.Unmarshal(b, c.out); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if !proto.Equal(c.in, c.out) {
				t.Fatalf("got %v, want %v", c.out, c.in)
			}
		})
	}
}
