// Package sticktest simulates a LEOX GPON stick, for the tests. Its telnet session
// comes from the one of a user: https://github.com/Stoufiler/GO-BOX/issues/4
// Its web pages come from a real LXT-010S-H with the firmware V3.3.4L4rc4.
package sticktest

import (
	"bufio"
	"fmt"
	"io"
	"maps"
	"net"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

// webDelay is the time given to a browser to send its request.
const webDelay = 30 * time.Millisecond

// Stick is a simulated stick. Its fields must not change once it is started.
type Stick struct {
	// SerialNumber is the one that Orange accepts.
	SerialNumber string
	// OLTVendorID is the vendor of the equipment of Orange.
	OLTVendorID string
	// NoLight simulates a cable that does not work.
	NoLight bool
	// Password replaces the usual password.
	Password string
	// ReadOnly simulates a stick that does not store the settings.
	ReadOnly bool
	// OtherDevice simulates a device that is not a stick.
	OtherDevice bool
	// Busy simulates a stick that did not forget an interrupted telnet session.
	Busy bool
	// NoWeb simulates a stick without web pages.
	NoWeb bool

	mu       sync.Mutex
	session  bool
	stored   map[string]string
	active   map[string]string
	commands []string
}

// Start starts the stick and returns its address.
func (s *Stick) Start(t testing.TB) (address string) {
	t.Helper()
	s.stored = map[string]string{"GPON_SN": "HWTC00000000", "PON_VENDOR_ID": "HWTC", "OMCC_VER": "128"}
	s.active, s.session = maps.Clone(s.stored), s.Busy
	listener, err := net.Listen("tcp", "127.0.0.1:0") //nolint:noctx // Closed at the end of the test.
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go s.serve(conn)
		}
	}()
	return listener.Addr().String()
}

// Commands returns the commands that were typed, without the ones of GO-BOX that
// mark the end of an output.
func (s *Stick) Commands() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.commands...)
}

func (s *Stick) serve(conn net.Conn) {
	defer func() { _ = conn.Close() }()
	reader := bufio.NewReader(conn)

	// The simulated stick has a single port. A browser speaks first, while a telnet
	// client waits.
	_ = conn.SetReadDeadline(time.Now().Add(webDelay))
	start, _ := reader.Peek(4)
	_ = conn.SetReadDeadline(time.Time{})
	if string(start) == "GET " {
		s.serveWeb(conn, reader)
		return
	}
	// A real stick only accepts one session, and forgets it neither if the client
	// leaves during the first negotiation nor if it does not answer.
	if !s.setSession(true) {
		return
	}
	// DO TERMINAL-TYPE, DO TERMINAL-SPEED, DO X-DISPLAY-LOCATION, DO NEW-ENVIRON.
	const negotiation = "\xff\xfd\x18\xff\xfd\x20\xff\xfd\x23\xff\xfd\x27"
	fmt.Fprint(conn, negotiation)
	if _, err := io.ReadFull(reader, make([]byte, len(negotiation))); err != nil {
		return
	}
	defer s.setSession(false)

	// Negotiation of the telnet server of BusyBox: DO ECHO, DO NAWS, WILL ECHO,
	// WILL SUPPRESS-GO-AHEAD. Then a subnegotiation, to be ignored.
	fmt.Fprint(conn, "\xff\xfd\x01\xff\xfd\x1f\xff\xfb\x01\xff\xfb\x03\xff\xfa\x18\x01\xff\xf0")

	fmt.Fprint(conn, "\r\r\nLXT-010S-H login: ")
	user := readLine(reader)
	fmt.Fprintf(conn, "%s\r\nPassword: ", user)
	if typed := readLine(reader); user != "leox" || typed != s.password() {
		fmt.Fprint(conn, "\r\nLogin incorrect\r\nLXT-010S-H login: ")
		_ = readLine(reader)
		return
	}
	for {
		fmt.Fprint(conn, "\r\n# \x1b[6n")
		line := readLine(reader)
		if line == "" {
			return
		}
		// The shell displays what is typed, cut at the width of the screen.
		const width = 40
		for shown := line; shown != ""; {
			part := shown[:min(width, len(shown))]
			shown = shown[len(part):]
			fmt.Fprint(conn, part+"\r\n")
		}
		for command := range strings.SplitSeq(line, "; ") {
			if command == "reboot" {
				s.reboot()
				return
			}
			fmt.Fprint(conn, strings.ReplaceAll(s.execute(command), "\n", "\r\n"))
		}
	}
}

// setSession returns false if the session is already in this state.
func (s *Stick) setSession(open bool) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	changed := s.session != open
	s.session = open
	return changed
}

func (s *Stick) password() string {
	if s.Password == "" {
		return "leolabs_7"
	}
	return s.Password
}

func (s *Stick) serveWeb(conn net.Conn, reader *bufio.Reader) {
	request, err := http.ReadRequest(reader)
	if err != nil {
		return
	}
	status, page := http.StatusOK, ""
	user, password, _ := request.BasicAuth()
	switch {
	case s.NoWeb:
		status = http.StatusNotFound
	case user != "leox" || password != s.password():
		status = http.StatusUnauthorized
	case !s.OtherDevice:
		page = s.page(request.URL.Path)
	}
	fmt.Fprintf(conn, "HTTP/1.0 %d %s\r\nServer: Boa/0.93.15\r\nConnection: close\r\nContent-Type: text/html\r\n\r\n%s", status, http.StatusText(status), page)
}

func (s *Stick) page(path string) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch path {
	case "/status.asp":
		return "<tr>\n<th width=40%>Device Name</th>\n<td width=60%>LXT-010S-H</td>\n</tr>\n<!--\n<th width=40%>Firmware Version</th>\n<td>wrong</td>\n-->\n" +
			"<tr>\n<th width=40%>Firmware Version</th>\n<td width=60%>V3.3.4L4rc4</td>\n</tr>\n"
	case "/status_pon.asp":
		power, state := "-21.549021", s.state()
		if s.NoLight {
			power = "-inf"
		}
		return "<th width=40%>Temperature</th>\n<td width=60%>37.398438 C</td>\n</tr>\n<th width=40%>Rx Power</th>\n<td width=60%>" + power + "  dBm</td>\n</tr>\n" +
			"<tr><th width=\"40%\">ONU State</th>\n<td width=\"60%\">" + state[len(state)-3:len(state)-1] + "</td> </tr>\n"
	case "/gpon.asp":
		return "<tr>\n<th>Serial Number:</th>\n<td>" + s.stored["GPON_SN"] + "</td>\n</tr>\n" +
			`<tr><th width="30%">OMCI OLT Mode:</th><td width="70%"><select name="omci_olt_mode"><option value="0" >Default Mode</option><option value="1" selected>Huawei OLT Mode</option></select></td></tr>`
	case "/omci_info.asp":
		return "\tvar omci_vendor_id_value = \"" + s.stored["PON_VENDOR_ID"] + "\";\n\tvar omci_sw_ver1_value = \"" + s.stored["OMCI_SW_VER1"] +
			"\";\n\tvar omci_tm_opt_value = 0;\n\tvar omcc_ver_value = " + s.stored["OMCC_VER"] + ";\n"
	}
	return ""
}

// readLine returns a line without the telnet commands.
func readLine(reader *bufio.Reader) string {
	var line []byte
	for {
		b, err := reader.ReadByte()
		if err != nil || b == '\n' {
			return strings.TrimSpace(string(line))
		}
		if b == 0xff {
			_, _ = reader.Discard(2)
			continue
		}
		line = append(line, b)
	}
}

func (s *Stick) reboot() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.commands = append(s.commands, "reboot")
	s.active = maps.Clone(s.stored)
}

func (s *Stick) execute(command string) (output string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if text, found := strings.CutPrefix(command, "echo "); found {
		return strings.ReplaceAll(text, `"`, "") + "\n"
	}
	s.commands = append(s.commands, command)
	if s.OtherDevice {
		return "-sh: " + command + ": not found\n"
	}

	words := strings.Fields(command)
	switch {
	case len(words) == 3 && words[0] == "flash" && words[1] == "get":
		value, found := s.stored[words[2]]
		if !found {
			return "get fail\n"
		}
		return words[2] + "=" + value + "\n"
	case len(words) == 4 && words[0] == "flash" && words[1] == "set":
		if !s.ReadOnly {
			s.stored[words[2]] = words[3]
		}
		return words[2] + "=" + words[3] + "\n"
	case command == "diag gpon get onu-state":
		// The tool leaves its own prompt at the end, without a new line.
		return "gpon get onu-state\nONU state: " + s.state() + "\nRTK.0> command:"
	case command == "omcicli mib get 131":
		return "OltG\n=================================\nEntityId: 0x00\nOltVendorId: " + s.OLTVendorID +
			"\nEquipId:\nVersion: 0\nToDInfo:\n        Sequence number of GEM superframe: 0x0\n=================================\n"
	}
	return "-sh: " + words[0] + ": not found\n"
}

func (s *Stick) state() string {
	switch {
	case s.NoLight:
		return "Initial State(O1)"
	case s.active["GPON_SN"] != s.SerialNumber:
		return "Standby State(O2)"
	default:
		return "Operation State(O5)"
	}
}
