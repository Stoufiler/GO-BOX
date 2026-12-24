package api

// DeviceInfo describes the box.
type DeviceInfo struct {
	Model    string `json:"ProductClass"`
	Firmware string `json:"SoftwareVersion"`
}

// PPPInfo holds the PPPoE credentials.
type PPPInfo struct {
	Username string `json:"Username"`
	Password string `json:"Password"`
}

// OntInfo holds the identity of the ONT of the box.
type OntInfo struct {
	SerialNumber        string `json:"SerialNumber"`
	VendorID            string `json:"VendorId"`
	HardwareVersion     string `json:"HardwareVersion"`
	ONTSoftwareVersion0 string `json:"ONTSoftwareVersion0"`
	ONTSoftwareVersion1 string `json:"ONTSoftwareVersion1"`
}

// DHCPInfo holds the DHCP options.
type DHCPInfo struct {
	Option60 string
	Option77 string
	Option90 string
}

type deviceResponse struct {
	Status DeviceInfo `json:"status"`
}

type pppResponse struct {
	Status PPPInfo `json:"status"`
}

type ontResponse struct {
	Status struct {
		Gpon struct {
			Veip0 OntInfo `json:"veip0"`
		} `json:"gpon"`
	} `json:"status"`
}

type macAddressResponse struct {
	Data struct {
		MACAddress string `json:"MACAddress"`
	} `json:"data"`
}

type vlanResponse struct {
	Status int `json:"status"`
}

type dhcpOption struct {
	Value string `json:"Value"`
}

type dhcpResponse struct {
	Status struct {
		Dhcp struct {
			DhcpData struct {
				SentOption struct {
					Num60 dhcpOption `json:"60"`
					Num77 dhcpOption `json:"77"`
					Num90 dhcpOption `json:"90"`
				} `json:"SentOption"`
			} `json:"dhcp_data"`
		} `json:"dhcp"`
	} `json:"status"`
}
