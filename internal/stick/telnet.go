package stick

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"
)

// Commands and options of the telnet protocol: RFC 854, 857 and 858.
const (
	telnetSE   = 240
	telnetSB   = 250
	telnetWill = 251
	telnetWont = 252
	telnetDo   = 253
	telnetDont = 254
	telnetIAC  = 255

	optionEcho            = 1
	optionSuppressGoAhead = 3
)

const (
	dialTimeout = 5 * time.Second
	// negotiationGrace is the time given to a started negotiation when the user stops
	// GO-BOX. The stick blocks telnet until its restart if it is interrupted.
	negotiationGrace = 2 * time.Second
	// maxOutput is much more than what the commands of GO-BOX display.
	maxOutput = 256 << 10
)

var errTooLong = errors.New("the stick sent too much text")

// escapePattern matches the codes for a terminal. The shell of the stick may send
// one after its prompt, to ask for the size of the screen.
var escapePattern = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-z]`)

// telnet is a telnet connection, without the commands of the protocol.
type telnet struct {
	conn     net.Conn
	reader   *bufio.Reader
	answered map[[2]byte]bool
	// negotiated tells that the connection can be closed at any time.
	negotiated func()
	// release forgets the function that closes the connection with the context.
	release func() bool
}

// dialTelnet opens a connection, which is closed when the context is done.
func dialTelnet(ctx context.Context, address string) (*telnet, error) {
	dialer := net.Dialer{Timeout: dialTimeout}
	conn, err := dialer.DialContext(ctx, "tcp", address)
	if err != nil {
		return nil, err
	}
	negotiation, negotiated := context.WithTimeout(context.WithoutCancel(ctx), dialTimeout+commandTimeout)
	return &telnet{
		conn:       conn,
		reader:     bufio.NewReader(conn),
		answered:   map[[2]byte]bool{},
		negotiated: negotiated,
		release: context.AfterFunc(ctx, func() {
			select {
			case <-negotiation.Done():
			case <-time.After(negotiationGrace):
			}
			_ = conn.Close()
		}),
	}, nil
}

func (t *telnet) close() {
	t.negotiated()
	t.release()
	_ = t.conn.Close()
}

// sendLine types a line. The stick expects the end of line of telnet.
func (t *telnet) sendLine(line string) error {
	_, err := t.conn.Write([]byte(line + "\r\n"))
	return err
}

// readUntil returns the text sent by the stick up to the pattern, included.
func (t *telnet) readUntil(pattern *regexp.Regexp, timeout time.Duration) (string, error) {
	if err := t.conn.SetReadDeadline(time.Now().Add(timeout)); err != nil {
		return "", err
	}
	var text strings.Builder
	for text.Len() < maxOutput {
		b, err := t.readByte()
		if err != nil {
			return text.String(), fmt.Errorf("the stick stopped answering: %w", err)
		}
		if b != '\r' && b != 0 {
			text.WriteByte(b)
		}
		// Only search once everything that was received is read.
		if t.reader.Buffered() == 0 {
			if visible := escapePattern.ReplaceAllString(text.String(), ""); pattern.MatchString(visible) {
				return visible, nil
			}
		}
	}
	return text.String(), errTooLong
}

// readByte returns the next byte of text, and answers the commands before it.
func (t *telnet) readByte() (byte, error) {
	for {
		b, err := t.reader.ReadByte()
		if err != nil || b != telnetIAC {
			return b, err
		}
		command, err := t.reader.ReadByte()
		if err != nil {
			return 0, err
		}
		switch command {
		case telnetIAC:
			return telnetIAC, nil
		case telnetWill, telnetWont, telnetDo, telnetDont:
			option, err := t.reader.ReadByte()
			if err != nil {
				return 0, err
			}
			if err := t.answer(command, option); err != nil {
				return 0, err
			}
		case telnetSB:
			if err := t.skipSubnegotiation(); err != nil {
				return 0, err
			}
		}
	}
}

// answer accepts that the stick displays what is typed, and refuses the rest.
// Each command is only answered once, so that two programs never answer each
// other without end.
func (t *telnet) answer(command, option byte) error {
	if t.answered[[2]byte{command, option}] {
		return nil
	}
	t.answered[[2]byte{command, option}] = true

	var reply byte
	switch {
	case command == telnetWill && (option == optionEcho || option == optionSuppressGoAhead):
		reply = telnetDo
	case command == telnetWill:
		reply = telnetDont
	case command == telnetDo:
		reply = telnetWont
	default:
		return nil
	}
	_, err := t.conn.Write([]byte{telnetIAC, reply, option})
	return err
}

func (t *telnet) skipSubnegotiation() error {
	for previous := byte(0); ; {
		b, err := t.reader.ReadByte()
		if err != nil {
			return err
		}
		if previous == telnetIAC && b == telnetSE {
			return nil
		}
		previous = b
	}
}
