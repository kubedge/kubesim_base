package server

import (
	"context"
	"net"
	"testing"

	pb "github.com/kubedge/kubesim_base/grpc/go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

func newClient(t *testing.T) pb.KubedgeClient {
	t.Helper()
	lis := bufconn.Listen(1 << 20)
	s := grpc.NewServer()
	pb.RegisterKubedgeServer(s, &kubedgeserver{})
	go func() { _ = s.Serve(lis) }()
	t.Cleanup(s.Stop)

	conn, err := grpc.Dial("bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return lis.Dial() }),
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return pb.NewKubedgeClient(conn)
}

func TestFiveGDemoAndDetectNW(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()

	r, err := c.FiveGDemo(ctx, &pb.EnodeRequest{Protocol: "X1000001"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "X1000001:: Received data from eNodeB"; r.Message != want {
		t.Errorf("FiveGDemo = %q, want %q", r.Message, want)
	}

	r, err = c.DetectNW(ctx, &pb.UERequest{Network: "Bluetooth"})
	if err != nil {
		t.Fatal(err)
	}
	if want := "Bluetooth:: is the mode of connection"; r.Message != want {
		t.Errorf("DetectNW = %q, want %q", r.Message, want)
	}
}

func TestCallFlowRPCsEchoIMSI(t *testing.T) {
	c := newClient(t)
	ctx := context.Background()
	const imsi = "001010123456789"

	calls := map[string]func() (*pb.SIMReply, error){
		"MME_PDN_CONNECT":    func() (*pb.SIMReply, error) { return c.MME_PDN_CONNECT(ctx, &pb.MME_PDN_CONNECT_MSG{Imsi: imsi}) },
		"MME_PDN_DISCONNECT": func() (*pb.SIMReply, error) { return c.MME_PDN_DISCONNECT(ctx, &pb.MME_PDN_DISCONNECT_MSG{Imsi: imsi}) },
		"MME_ATTACH":         func() (*pb.SIMReply, error) { return c.MME_ATTACH(ctx, &pb.MME_ATTACH_MSG{Imsi: imsi}) },
		"MME_DETACH":         func() (*pb.SIMReply, error) { return c.MME_DETACH(ctx, &pb.MME_DETACH_MSG{Imsi: imsi}) },
		"MME_HO":             func() (*pb.SIMReply, error) { return c.MME_HO(ctx, &pb.MME_HO_MSG{Imsi: imsi}) },
		"MME_TAU":            func() (*pb.SIMReply, error) { return c.MME_TAU(ctx, &pb.MME_TAU_MSG{Imsi: imsi}) },
		"MME_SERVICE_REQUEST": func() (*pb.SIMReply, error) {
			return c.MME_SERVICE_REQUEST(ctx, &pb.MME_SERVICE_REQUEST_MSG{Imsi: imsi})
		},
		"SGW_SESSION_CREATION": func() (*pb.SIMReply, error) {
			return c.SGW_SESSION_CREATION(ctx, &pb.SGW_SESSION_CREATION_MSG{Imsi: imsi})
		},
		"SGW_SESSION_DELETION": func() (*pb.SIMReply, error) {
			return c.SGW_SESSION_DELETION(ctx, &pb.SGW_SESSION_DELETION_MSG{Imsi: imsi})
		},
		"SGW_BEARER_CREATION": func() (*pb.SIMReply, error) {
			return c.SGW_BEARER_CREATION(ctx, &pb.SGW_BEARER_CREATION_MSG{Imsi: imsi})
		},
		"SGW_BEARER_DELETION": func() (*pb.SIMReply, error) {
			return c.SGW_BEARER_DELETION(ctx, &pb.SGW_BEARER_DELETION_MSG{Imsi: imsi})
		},
		"SGW_BEARER_MODIFICATION": func() (*pb.SIMReply, error) {
			return c.SGW_BEARER_MODIFICATION(ctx, &pb.SGW_BEARER_MODIFICATION_MSG{Imsi: imsi})
		},
		"SGW_DEDICATED_BEARER_ACTIVATE": func() (*pb.SIMReply, error) {
			return c.SGW_DEDICATED_BEARER_ACTIVATE(ctx, &pb.SGW_DEDICATED_BEARER_ACTIVATE_MSG{Imsi: imsi})
		},
		"SGW_DEDICATED_BEARER_DEACTIVATE": func() (*pb.SIMReply, error) {
			return c.SGW_DEDICATED_BEARER_DEACTIVATE(ctx, &pb.SGW_DEDICATED_BEARER_DEACTIVATE_MSG{Imsi: imsi})
		},
		"ENB_RRC_CONN_SETUP": func() (*pb.SIMReply, error) {
			return c.ENB_RRC_CONN_SETUP(ctx, &pb.ENB_RRC_CONN_SETUP_MSG{Imsi: imsi})
		},
		"ENB_S1_SIG_CONN_SETUP": func() (*pb.SIMReply, error) {
			return c.ENB_S1_SIG_CONN_SETUP(ctx, &pb.ENB_S1_SIG_CONN_SETUP_MSG{Imsi: imsi})
		},
		"ENB_INITIAL_CTXT_SETUP": func() (*pb.SIMReply, error) {
			return c.ENB_INITIAL_CTXT_SETUP(ctx, &pb.ENB_INITIAL_CTXT_SETUP_MSG{Imsi: imsi})
		},
		"ENB_UE_CTX_RELEASE": func() (*pb.SIMReply, error) {
			return c.ENB_UE_CTX_RELEASE(ctx, &pb.ENB_UE_CTX_RELEASE_MSG{Imsi: imsi})
		},
		"ENB_X2HO_PREP_OUT": func() (*pb.SIMReply, error) { return c.ENB_X2HO_PREP_OUT(ctx, &pb.ENB_X2HO_PREP_OUT_MSG{Imsi: imsi}) },
		"ENB_X2HO_PREP_IN":  func() (*pb.SIMReply, error) { return c.ENB_X2HO_PREP_IN(ctx, &pb.ENB_X2HO_PREP_IN_MSG{Imsi: imsi}) },
		"ENB_X2HO_EXEC_OUT": func() (*pb.SIMReply, error) { return c.ENB_X2HO_EXEC_OUT(ctx, &pb.ENB_X2HO_EXEC_OUT_MSG{Imsi: imsi}) },
		"ENB_X2HO_EXEC_IN":  func() (*pb.SIMReply, error) { return c.ENB_X2HO_EXEC_IN(ctx, &pb.ENB_X2HO_EXEC_IN_MSG{Imsi: imsi}) },
		"ENB_ERAB_SETUP":    func() (*pb.SIMReply, error) { return c.ENB_ERAB_SETUP(ctx, &pb.ENB_ERAB_SETUP_MSG{Imsi: imsi}) },
		"ENB_ERAB_RELEASE":  func() (*pb.SIMReply, error) { return c.ENB_ERAB_RELEASE(ctx, &pb.ENB_ERAB_RELEASE_MSG{Imsi: imsi}) },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			r, err := call()
			if err != nil {
				t.Fatal(err)
			}
			if want := "Server received " + name + " with IMSI: " + imsi; r.Message != want {
				t.Errorf("got %q, want %q", r.Message, want)
			}
		})
	}
}
