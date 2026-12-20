package client

import (
	"bytes"
	"log"
	"net"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/kubedge/kubesim_base/config"
	server "github.com/kubedge/kubesim_base/grpc/go/kubedge_server"
)

type syncBuf struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuf) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuf) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// startServer runs the real kubedge server on a free loopback port. Server()
// blocks for the life of the process, so it is left running until the test
// binary exits.
func startServer(t *testing.T) config.Configdata {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := l.Addr().String()
	_ = l.Close()

	c := config.Configdata{Kubedge_server_port: addr, Kubedge_server_address: addr}
	go server.Server("TESTSRV", c)

	deadline := time.Now().Add(5 * time.Second)
	for {
		conn, err := net.Dial("tcp", addr)
		if err == nil {
			_ = conn.Close()
			return c
		}
		if time.Now().After(deadline) {
			t.Fatalf("server did not come up on %s: %v", addr, err)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestClientEveryDemoType(t *testing.T) {
	c := startServer(t)

	var buf syncBuf
	log.SetOutput(&buf)
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	const imsi = "001010123456789"
	cases := []struct{ demotype, demovalue, want string }{
		{"protocol", "S1", "TEST: X1000001:: Received data from eNodeB"},
		{"protocol", "SN", "TEST: XN888888:: Received data from eNodeB"},
		{"network", "Bluetooth", "TEST: Bluetooth:: is the mode of connection"},
	}
	for _, m := range []string{
		"MME_PDN_CONNECT", "MME_PDN_DISCONNECT", "MME_ATTACH", "MME_DETACH", "MME_HO", "MME_TAU",
		"MME_SERVICE_REQUEST", "SGW_SESSION_CREATION", "SGW_SESSION_DELETION", "SGW_BEARER_CREATION",
		"SGW_BEARER_DELETION", "SGW_BEARER_MODIFICATION", "SGW_DEDICATED_BEARER_ACTIVATE",
		"SGW_DEDICATED_BEARER_DEACTIVATE", "ENB_RRC_CONN_SETUP", "ENB_S1_SIG_CONN_SETUP",
		"ENB_INITIAL_CTXT_SETUP", "ENB_UE_CTX_RELEASE", "ENB_X2HO_PREP_OUT", "ENB_X2HO_PREP_IN",
		"ENB_X2HO_EXEC_OUT", "ENB_X2HO_EXEC_IN", "ENB_ERAB_SETUP", "ENB_ERAB_RELEASE",
	} {
		cases = append(cases, struct{ demotype, demovalue, want string }{
			m, imsi, "TEST: Response: Server received " + m + " with IMSI: " + imsi,
		})
	}

	for _, tc := range cases {
		t.Run(tc.demotype+"/"+tc.demovalue, func(t *testing.T) {
			Client("TEST", c, tc.demotype, tc.demovalue)
			if out := buf.String(); !strings.Contains(out, tc.want) {
				t.Fatalf("client log missing %q\nlog:\n%s", tc.want, out)
			}
		})
	}
}
