package stick

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"
)

const (
	webTimeout = 10 * time.Second
	// maxPage is much more than the size of the pages of a stick.
	maxPage = 1 << 20
)

// Status is what the web pages of a stick display. They work even when the stick
// refuses telnet. A value is empty if the page does not have it.
type Status struct {
	Model    string
	Firmware string
	State    State
	// ReceivedPower is the light received from Orange, for example "-21.5 dBm", or
	// "-inf dBm" without light.
	ReceivedPower string
	Temperature   string
	Settings      []Setting
}

var (
	commentPattern = regexp.MustCompile(`(?s)<!--.*?-->`)
	cellPattern    = regexp.MustCompile(`(?is)<th[^>]*>([^<]*)</th>\s*<td[^>]*>([^<]*)</td>`)
	scriptPattern  = regexp.MustCompile(`(?m)^\s*var (\w+)_value = "?([^";\n]*)"?;`)
	oltModePattern = regexp.MustCompile(`(?is)name="omci_olt_mode".*?<option value="(\d+)"\s+selected`)
)

// ReadStatus reads the web pages of a stick. It never changes anything.
func ReadStatus(ctx context.Context, address string) (Status, error) {
	client := &http.Client{
		Timeout: webTimeout,
		// The stick is on the local network: no proxy, and no other device.
		Transport:     &http.Transport{DisableKeepAlives: true},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	pages := map[string]string{}
	for _, name := range []string{"status", "status_pon", "gpon", "omci_info"} {
		page, err := readPage(ctx, client, "http://"+address+"/"+name+".asp")
		if err != nil {
			return Status{}, err
		}
		pages[name] = page
	}

	system, pon, gpon := cells(pages["status"]), cells(pages["status_pon"]), cells(pages["gpon"])
	if system["Firmware Version"] == "" || pon["ONU State"] == "" {
		return Status{}, ErrNotLEOX
	}
	omci := map[string]string{}
	for _, match := range scriptPattern.FindAllStringSubmatch(pages["omci_info"], -1) {
		omci[match[1]] = strings.TrimSpace(match[2])
	}
	mode := ""
	if match := oltModePattern.FindStringSubmatch(pages["gpon"]); match != nil {
		mode = match[1]
	}
	return Status{
		Model:         system["Device Name"],
		Firmware:      system["Firmware Version"],
		State:         State(pon["ONU State"]),
		ReceivedPower: strings.Join(strings.Fields(pon["Rx Power"]), " "),
		Temperature:   pon["Temperature"],
		Settings: []Setting{
			{SerialNumber, gpon["Serial Number"]},
			{VendorID, omci["omci_vendor_id"]},
			{omccVersion, omci["omcc_ver"]},
			{hardwareVersion, omci["cwmp_hw_ver"]},
			{softwareVersion0, omci["omci_sw_ver1"]},
			{softwareVersion1, omci["omci_sw_ver2"]},
			{trafficMode, omci["omci_tm_opt"]},
			{oltMode, mode},
		},
	}, nil
}

func readPage(ctx context.Context, client *http.Client, url string) (string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	request.SetBasicAuth(username, password)
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	defer func() { _ = response.Body.Close() }()
	switch response.StatusCode {
	case http.StatusOK:
	case http.StatusUnauthorized:
		return "", ErrLogin
	default:
		return "", ErrNotLEOX
	}
	body, err := io.ReadAll(io.LimitReader(response.Body, maxPage))
	if err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return "", fmt.Errorf("%w: %w", ErrNoAnswer, err)
	}
	return commentPattern.ReplaceAllString(string(body), ""), nil
}

// cells returns the values of the tables of a page, by name.
func cells(page string) map[string]string {
	values := map[string]string{}
	for _, match := range cellPattern.FindAllStringSubmatch(page, -1) {
		values[strings.TrimSuffix(strings.TrimSpace(match[1]), ":")] = strings.TrimSpace(match[2])
	}
	return values
}
