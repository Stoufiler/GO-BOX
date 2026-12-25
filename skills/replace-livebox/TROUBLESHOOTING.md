# Troubleshooting

Find the first checkpoint that fails, in this order: GO-BOX, access to the stick, state of the stick, `OltVendorId`, IP address. What comes after it cannot work yet.

Change one thing at a time, then `reboot` the stick, wait 90 seconds and check again.

## GO-BOX

GO-BOX explains its errors. For the others, and for a value "(not given by the box)", run `GO-BOX --debug`: the report hides the private values, and it can be sent in an [issue](https://github.com/Stoufiler/GO-BOX/issues/new/choose).

The identity of the stick is also on the administration page of the box, in the system information, ONT tab:

| Page of the box | Stick |
|---|---|
| Serial number | `GPON_SN` |
| Vendor ID | `PON_VENDOR_ID` |
| Hardware version | `HW_HWVER` |
| ONT software version 0 | `OMCI_SW_VER1` |
| ONT software version 1 | `OMCI_SW_VER2` |

## Access to the stick

`GO-BOX stick` tests it, and explains its errors.

| Symptom | Cause to check first |
|---|---|
| `no answer from the stick` | The stick is still starting (one minute), or port 11 does not use the network `CONF LEOX`, or UniFi shows this network as paused |
| `keeps an old telnet session`, or telnet closes immediately | The stick only accepts one session, and does not forget one interrupted before the login prompt (port scan, `nc`, closed window). Close the other telnet windows; if there are none, unplug the stick for 10 seconds, plug it back in, wait 2 minutes, and run `GO-BOX stick` first. If telnet still closes, install the firmware of the guide |
| `refuses telnet` | The stick is starting: wait 2 minutes. Otherwise, install the firmware of the guide from its web page |
| The firmware upgrade stops with `HW_VER ... inconsistent` | The upgrade needs the "HW version" `LXT-010S-H`, and the stick already has the one of the box. In `omci_info.asp`, note the value, write `LXT-010S-H`, upgrade, then write the noted value again |
| The stick disappears at random after months | Overheating: ask if it is very hot, and give it some air |

## State of the stick

`GO-BOX stick` gives the state, the light received, the `OltVendorId` and the settings of the stick, without changing anything. The light must be between -27 and -8 dBm. By hand, it is `diag gpon get onu-state`:

| State | Meaning | What to check |
|---|---|---|
| `O1` | No light | Color of the plugs at both ends, plug clicked in, clean connector, cap removed. Then try the fiber in the Livebox: if the Livebox does not connect either, the cable or the line is the problem |
| `O2` to `O4` | Orange sees the stick but does not accept it | `flash get GPON_SN` and `flash get PON_VENDOR_ID` against GO-BOX, and the Livebox turned off |
| `O5` | Accepted | Continue with the `OltVendorId` |

## `O5`, but the `OltVendorId` is empty

`O5` only means that the serial number is accepted. Complete the identity: paste the lines of GO-BOX after "Only if the connection does not work at the end" (`HW_HWVER`, `OMCI_SW_VER1`, `OMCI_SW_VER2`, `OMCI_TM_OPT`, `OMCI_OLT_MODE`), then `reboot`. The `OltVendorId` can stay empty on a connection that works: with `O5`, continue with step 7.

## No public IP address in UniFi

Start with what does not need to move a cable:

1. **Speed of port 10**: it must be `Auto`, in the settings of this port of the gateway. With `GbE`, UniFi turns off the auto-negotiation: the port is green, but the gateway receives nothing from the stick. After the change, the address arrives in less than a minute, without moving a cable.
2. **Settings of UniFi**, on the connection of port 10: VLAN ID of GO-BOX (`832` in France), cloned MAC address, DHCP CoS `6`, and the options 60, 77 and 90. The option 77 starts with `FSVDSL`: remove a `2` or a `+` before it. The option 90 is long: they compare its last characters with GO-BOX. A private address, like `172.16.152.14`, points to these settings: the stick works, since Orange answers through it.
3. **State of the stick**, which `GO-BOX stick` only reaches in port 11: unplug the fiber, move the stick to port 11, plug the fiber back, wait 90 seconds, and run `GO-BOX stick`. Without `O5`, see [State of the stick](#state-of-the-stick).
4. **Complete identity**, while the stick is in port 11: the lines of the section above, if they were not pasted. Then `reboot`, check `O5`, and go back to step 7.
5. **New values**: read the settings of the box again with GO-BOX. This needs the fiber back in the Livebox, so follow the way back first.
6. **Reported by users for some equipment of Orange**, one at a time, in port 11:
   - `flash set GPON_PLOAM_PASSWD DEFAULT012`
   - `flash set OMCI_FAKE_OK 1`
   - `flash set PON_VENDOR_ID HWTC`, only if the `OltVendorId` is `HWTC`. If it does not help, put the value of GO-BOX back

Still nothing: follow the way back, then help the person write an [issue](https://github.com/Stoufiler/GO-BOX/issues/new/choose) with the report of `GO-BOX --debug`, the model of the box and of the stick, the state, and what you tried.

## The Internet works, but

- **Slow, around 1 Gbit/s**: this is the limit of the SFP+ ports of the UDM with this stick.
- **No IPv6**: it needs UniFi OS 4.4 or later, and the last part of GO-BOX. The IPv4 connection does not depend on it.
