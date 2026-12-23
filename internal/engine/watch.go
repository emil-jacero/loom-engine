package engine

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"os"
	"strings"
	"syscall"
	"time"
)

// watch looks at what the containers of the engine send to an address
// outside, and at the names that they ask for, and tells each such try with
// the address of the container. It
// changes nothing on the way of a packet: there is no network that could
// carry it.
func watch(ctx context.Context, tell func(from netip.Addr, t Try)) {
	// The engine makes its bridge with the first container.
	var bridge *net.Interface
	for bridge == nil {
		bridge, _ = net.InterfaceByName("dagger0") //nolint:errcheck // not there yet
		if bridge == nil {
			select {
			case <-ctx.Done():
				return
			case <-time.After(200 * time.Millisecond):
			}
		}
	}
	const ipv4 = 0x0008 // ETH_P_IP in the byte order of the network
	fd, err := syscall.Socket(syscall.AF_PACKET, syscall.SOCK_DGRAM|syscall.SOCK_CLOEXEC, ipv4)
	if err == nil {
		err = syscall.AttachLsf(fd, outward)
	}
	if err == nil {
		err = syscall.Bind(fd, &syscall.SockaddrLinklayer{Protocol: ipv4, Ifindex: bridge.Index})
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "loom relay: the tries to get out cannot be seen:", err)
		return
	}
	defer syscall.Close(fd)
	buf := make([]byte, 2048)
	for ctx.Err() == nil {
		n, from, err := syscall.Recvfrom(fd, buf, 0)
		if err == syscall.EINTR {
			continue
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "loom relay: the tries to get out are no longer seen:", err)
			return
		}
		if at, ok := from.(*syscall.SockaddrLinklayer); ok && at.Pkttype == syscall.PACKET_OUTGOING {
			continue
		}
		if t, ok := readTry(buf[:n]); ok {
			tell(netip.AddrFrom4([4]byte(buf[12:16])), t)
		}
	}
}

var (
	containers = netip.MustParsePrefix(containerNet)
	netAddress = binary.BigEndian.Uint32(containers.Addr().AsSlice())
)

// outward lets through the packets to an address outside the network of the
// containers, and the questions for a name. So the traffic of a build costs
// nothing here.
var outward = []syscall.SockFilter{
	{Code: syscall.BPF_LD | syscall.BPF_W | syscall.BPF_ABS, K: 16}, // the address that it goes to
	{Code: syscall.BPF_ALU | syscall.BPF_AND | syscall.BPF_K, K: 0xffff0000},
	{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, K: netAddress, Jt: 0, Jf: 5},
	{Code: syscall.BPF_LD | syscall.BPF_B | syscall.BPF_ABS, K: 9}, // inside: only udp to port 53
	{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, K: syscall.IPPROTO_UDP, Jt: 0, Jf: 4},
	{Code: syscall.BPF_LDX | syscall.BPF_B | syscall.BPF_MSH, K: 0},
	{Code: syscall.BPF_LD | syscall.BPF_H | syscall.BPF_IND, K: 2},
	{Code: syscall.BPF_JMP | syscall.BPF_JEQ | syscall.BPF_K, K: 53, Jt: 0, Jf: 1},
	{Code: syscall.BPF_RET | syscall.BPF_K, K: 2048},
	{Code: syscall.BPF_RET | syscall.BPF_K, K: 0},
}

// readTry reads one packet of a container. It returns false for a packet that
// is no try to get out.
func readTry(p []byte) (Try, bool) {
	if len(p) < 20 || p[0]>>4 != 4 {
		return Try{}, false
	}
	head := int(p[0]&0x0f) * 4
	from, to := netip.AddrFrom4([4]byte(p[12:16])), netip.AddrFrom4([4]byte(p[16:20]))
	if head < 20 || len(p) < head || !containers.Contains(from) {
		return Try{}, false
	}
	protocol, rest := p[9], p[head:]
	if containers.Contains(to) {
		if protocol != syscall.IPPROTO_UDP || len(rest) < 8 {
			return Try{}, false
		}
		name := askedName(rest[8:])
		// The names of the containers are answered inside.
		if name == "" || !strings.Contains(name, ".") || strings.HasSuffix(name, ".dagger.local") {
			return Try{}, false
		}
		return Try{Name: name}, true
	}
	if to.IsMulticast() || to == netip.AddrFrom4([4]byte{255, 255, 255, 255}) {
		return Try{}, false
	}
	switch {
	case protocol == syscall.IPPROTO_TCP && len(rest) >= 14:
		const syn, ack = 0x02, 0x10
		if rest[13]&(syn|ack) != syn {
			return Try{}, false
		}
		return Try{Address: portOf(to, rest), Network: "tcp"}, true
	case protocol == syscall.IPPROTO_UDP && len(rest) >= 4:
		return Try{Address: portOf(to, rest), Network: "udp"}, true
	case protocol == syscall.IPPROTO_ICMP:
		return Try{Address: to.String(), Network: "icmp"}, true
	}
	return Try{Address: to.String(), Network: fmt.Sprintf("ip protocol %d", protocol)}, true
}

func portOf(to netip.Addr, segment []byte) string {
	return netip.AddrPortFrom(to, binary.BigEndian.Uint16(segment[2:4])).String()
}

// askedName reads the name of a question to a name server.
func askedName(message []byte) string {
	const head = 12
	if len(message) < head || message[2]&0x80 != 0 || binary.BigEndian.Uint16(message[4:6]) == 0 {
		return ""
	}
	var parts []string
	for rest := message[head:]; len(rest) > 0; {
		size := int(rest[0])
		if size == 0 {
			return strings.ToLower(strings.Join(parts, "."))
		}
		if size > 63 || len(rest) < 1+size {
			return ""
		}
		parts = append(parts, strings.Map(printable, string(rest[1:1+size])))
		rest = rest[1+size:]
	}
	return ""
}

// printable keeps what a journal can show. The name is the choice of a step.
func printable(r rune) rune {
	if r > ' ' && r < 0x7f {
		return r
	}
	return '?'
}
