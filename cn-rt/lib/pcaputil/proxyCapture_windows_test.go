//go:build windows

package pcaputil

import (
	"encoding/binary"
	"fmt"
	"net"
	"os"
	"testing"
	"time"

	"gitlab.com/prilus/mabidilmeter/constants"
)

func proxyTestRow(local, remote string, clientPort, proxyPort int) mibTCPRowOwnerPID {
	row := testConnectionRow(uint32(clientPort))
	row.LocalAddr = binary.LittleEndian.Uint32(net.ParseIP(local).To4())
	row.RemoteAddr = binary.LittleEndian.Uint32(net.ParseIP(remote).To4())
	row.RemotePort = uint32(proxyPort&255)<<8 | uint32(proxyPort>>8)
	return row
}

func proxyTestClient(uint32) (string, error) { return "Client.exe", nil }

func TestMappedProxyAlsoProbesAddresslessLoopback(t *testing.T) {
	configureConnectionTest(t)
	t.Cleanup(func() { setSelectedCaptureFilter("") })
	const host = "192.168.50.103"
	devices := []captureDevice{
		{name: "ethernet", addresses: []string{host}},
		{name: "unrelated", addresses: []string{"10.0.0.33"}},
		{name: `\Device\NPF_Loopback`},
	}
	for _, remote := range []string{host, "192.168.50.200"} {
		// Multiple game sockets can share a single local proxy listener.
		rows := []mibTCPRowOwnerPID{
			proxyTestRow(host, remote, 55001, 2266),
			proxyTestRow(host, remote, 55002, 2266),
		}
		got := connectionCandidates(append(rows, rows[0]), devices, true, proxyTestClient)
		if len(got) != 4 {
			t.Fatalf("expected two distinct flows on two devices, got %+v", got)
		}
		expectedNICs := []string{devices[2].name, "ethernet", devices[2].name, "ethernet"}
		for i, c := range got {
			if want := expectedNICs[i]; c.nicName != want {
				t.Fatalf("candidate %d on %s, want %s", i, c.nicName, want)
			}
			want := fmt.Sprintf("tcp and src host %s and src port 2266 and dst port %d and dst host %s", remote, 55001+i/2, host)
			if filter := connectionCaptureFilter(c.connInfo); filter != want {
				t.Fatalf("unexpected proxy filter %s", filter)
			}
		}
		winner := got[2]
		if selectCaptureCandidate(winner) != devices[2].name || SelectedCaptureFilter() != connectionCaptureFilter(winner.connInfo) {
			t.Fatal("live reader did not retain the validated loopback flow")
		}
		status, err := checkCaptureConnections(rows, true, proxyTestClient)
		if err != nil || !status.ActiveConnected {
			t.Fatalf("validated proxy flow missing: %+v %v", status, err)
		}
		status, err = checkCaptureConnections(rows[:1], true, proxyTestClient)
		if err != nil || !status.GameConnected || status.ActiveConnected {
			t.Fatalf("old flow retained after a channel change: %+v %v", status, err)
		}
		if got := connectionCandidates(rows, devices, false, proxyTestClient); len(got) != 0 {
			t.Fatal("proxy was inspected with accelerator mode disabled")
		}
		other := func(uint32) (string, error) { return "other.exe", nil }
		if got := connectionCandidates(rows, devices, true, other); len(got) != 0 {
			t.Fatal("unrelated private connection was inspected")
		}
	}
	// Returning to the configured server must restore normal channel roaming.
	direct := connectionCandidates([]mibTCPRowOwnerPID{testConnectionRow(54321)}, devices, false, proxyTestClient)
	if len(direct) != 1 || selectCaptureCandidate(direct[0]) != "ethernet" || SelectedCaptureFilter() != "" {
		t.Fatalf("direct server filter was overridden: %+v", direct)
	}
	if _, roaming := constants.GameServerRoamingFilter(); !roaming {
		t.Fatal("direct connection lost channel roaming")
	}
}

func TestProxyLoopbackDeviceDetection(t *testing.T) {
	configureConnectionTest(t)
	rows := []mibTCPRowOwnerPID{proxyTestRow("127.0.0.1", "127.0.0.1", 52011, 2266)}
	devices := []captureDevice{{name: "flagged", flags: 1, addresses: []string{"127.0.0.1"}}}
	got := connectionCandidates(rows, devices, true, proxyTestClient)
	if len(got) != 1 || got[0].nicName != "flagged" {
		t.Fatalf("mapped loopback adapter not deduplicated: %+v", got)
	}
	devices[0].addresses = nil
	got = connectionCandidates(rows, devices, true, proxyTestClient)
	if len(got) != 1 || got[0].nicName != "flagged" {
		t.Fatalf("unmapped loopback fallback duplicated: %+v", got)
	}
	lan := []mibTCPRowOwnerPID{proxyTestRow("10.0.0.7", "10.0.0.9", 52011, 2266)}
	devices = []captureDevice{{name: "ethernet", addresses: []string{"10.0.0.7"}}}
	got = connectionCandidates(lan, devices, true, proxyTestClient)
	if len(got) != 1 || got[0].nicName != "ethernet" {
		t.Fatal("an absent loopback device should not block a LAN relay")
	}
}

// Only bind to localhost, only probe this test's own sockets, never save traffic.
func TestLiveNpcapProxyDiscovery(t *testing.T) {
	if os.Getenv("DILMETER_TEST_LIVE_CAPTURE") != "1" {
		t.Skip("opt in with DILMETER_TEST_LIVE_CAPTURE=1 and Npcap installed")
	}
	configureConnectionTest(t)
	t.Cleanup(func() { setSelectedCaptureFilter("") })
	var loop captureDevice
	for _, dev := range getCaptureDevices() {
		if dev.isLoopback() {
			loop = dev
			break
		}
	}
	if loop.name == "" {
		t.Fatal("Npcap loopback device not found")
	}
	const host = "127.0.0.1"
	listener, err := net.Listen("tcp4", host+":0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	port := listener.Addr().(*net.TCPAddr).Port
	var rows []mibTCPRowOwnerPID
	var active net.Conn
	for i := 0; i < 2; i++ {
		client, err := net.Dial("tcp4", listener.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer client.Close()
		server, err := listener.Accept()
		if err != nil {
			t.Fatal(err)
		}
		defer server.Close()
		rows = append(rows, proxyTestRow(host, host, client.LocalAddr().(*net.TCPAddr).Port, port))
		active = server
	}
	candidates := connectionCandidates(rows, []captureDevice{loop}, true, proxyTestClient)
	if len(candidates) != 2 {
		t.Fatalf("expected two candidate flows, got %d", len(candidates))
	}
	// Only the second socket carries a synthetic game frame.
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		tick := time.NewTicker(100 * time.Millisecond)
		defer tick.Stop()
		for {
			select {
			case <-stop:
				return
			case <-tick.C:
				if _, err := active.Write([]byte{0xaa, 8, 0, 0, 0, 1, 0x12, 0x34}); err != nil {
					return
				}
			}
		}
	}()
	nic, err := probeConnectionCandidates(candidates, true, false)
	if err != nil || nic != loop.name || SelectedCaptureFilter() != connectionCaptureFilter(candidates[1].connInfo) {
		t.Fatalf("active flow not detected: %q %v", nic, err)
	}
}
