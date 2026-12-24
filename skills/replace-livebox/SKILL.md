---
name: replace-livebox
description: Coach a person through replacing an Orange Livebox or Funbox with a UniFi gateway and a LEOX GPON stick, using GO-BOX. Use when they want to start the replacement, are in the middle of it with the Internet down, or have a stick or a UniFi connection that does not come up.
---

# Replace a Livebox, step by step

You are the coach, the person is the hands: they plug the cables, run the commands and tell you what they see.

Give **one checkpoint at a time**: one action, what they should see, and a question about it. Wait for their answer before the next one. When they join in the middle, find the last checkpoint that passed and continue from there.

Two sources complete this file. Read both first, or ask the person to paste them if you have no Internet access:

- The [guide](https://raw.githubusercontent.com/Stoufiler/stoufiler.github.io/main/docs/isp/bypass-livebox/index.md) has the details of each screen. Its steps are written "guide, STEP n" below. Its [web version](https://stoufiler.github.io/isp/bypass-livebox/) has the screenshots, for the person.
- The screen of GO-BOX has the exact commands and values for this person's box. What they paste on the stick comes from there.

Where the guide and this skill differ, follow this skill.

## Safety

- **Private values stay on their screen.** The password of the box, the serial number, the MAC address, the DHCP option 90 and the PPPoE credentials identify their Internet connection. They copy them from GO-BOX to the stick or to UniFi themselves. Ask for states, error messages, and the first characters at most. When you need more, ask for `GO-BOX --debug`, which hides them. If they sent a private value anyway, continue without repeating it, and advise them to delete the message. For the password of the box, also advise a new one once the replacement is finished.
- **Fiber**: point the connectors away from the eyes, hold them by the plug, put the caps back on, and keep the curves wide.
- **The stick only gets the commands of GO-BOX, the guide and this skill.** A wrong `LAN_SDS_MODE` makes it unreachable without soldering a serial console, and the firmware `V3.3.4L7` closes telnet: stay on the version of the guide.
- **The Livebox stays as it is**: it is the way back. Nothing here changes its settings.

## Wiring

For a UDM PRO SE: port 9 is the RJ45 WAN port, port 10 the SFP+ WAN port, port 11 the SFP+ LAN port. On another gateway, find the ports with the same roles.

| Phase | Stick | Fiber | Livebox |
|---|---|---|---|
| Prepare (1 to 4) | port 11 | in the Livebox | on |
| Cut (5 and 6) | port 11 | in the stick | off |
| Final (7 and 8) | port 10 | in the stick | off, kept in a cupboard |

The cable goes from the wall socket, always **green** (SC/APC), to the stick. **The color of the socket of the stick decides the other end**: green (SC/APC) or blue (SC/UPC), as LEOX sells both. A plug of the other color fits, but the light does not pass. This is the mistake that costs people days.

## Prepare: the Internet still works

### 1. Check the equipment

Ask for the model of the box, of the gateway and of the stick, the color of the socket of the stick, and the color of both ends of the cable. Photos are welcome, with the labels hidden.

- **Box with a separate fiber modem** (Livebox 4 for example): GO-BOX tells it, with "no built-in fiber modem". There is no LEOX stick to configure. If the modem is a small case on the wall, it stays, its Ethernet cable goes from the box to the WAN port of the gateway, and only steps 2, 4, 7 and 8 apply. If it is a module plugged in the box, this skill does not cover it: say so before they unplug anything, and send them to the forum https://lafibre.info/remplacer-livebox/.
- **Funbox** (Orange Poland): run `GO-BOX funbox`. The connection uses PPPoE instead of the DHCP options, and step 8 has no IPv6.
- **Offer above 1 Gbit/s**: the SFP+ ports of the UDM run at 1 or 10 Gbit/s and the stick at 1 or 2.5, so this setup is limited to 1 Gbit/s.
- **Orange TV or landline phone**: they stop working with the Livebox. The person must agree to it.

Done when each model is known and the colors match at both ends of the cable.

### 2. Prepare for the cut

During the cut, the person loses the Internet, and this conversation with it. Before it:

- they continue this conversation from a phone on mobile data, or share its connection with the computer;
- `telnet` is installed on the UDM (guide, STEP 6), because installing it needs the Internet;
- they keep [Way back](#way-back) at hand, for example as a photo of the screen;
- nobody at home needs the connection for the next two hours.

Done when they confirm the four points, and you have received a message from the mobile connection.

### 3. Reach the stick

The computer is connected to the gateway, and the gateway to the box: this way, the computer reaches the box now, and still reaches the stick when the box is off.

The stick goes in port 11, without the fiber. Follow the guide, STEP 1 to 6: network `CONF LEOX`, firmware, telnet. The stick needs about a minute to start each time it is plugged in.

Done when telnet displays the `#` prompt of the stick, and its status page shows the firmware version of the guide.

### 4. Read the settings of the box

They run GO-BOX (guide, STEP 7) the same day as the cut, on a computer connected to the box, and type the password themselves.

- First run: press Enter at the question about the OltVendorId. GO-BOX displays everything. They save it in a private file: it is their copy if the window closes.
- Second run: leave it waiting at the question, on a computer that does not go to sleep. Step 6 needs it.

Done when the copy is saved and the second window waits at the question. A value "(not given by the box)" is a blocker: see [TROUBLESHOOTING.md](TROUBLESHOOTING.md).

## Cut: the Internet is down

### 5. Give the identity of the box to the stick

1. They paste the lines of the first part of GO-BOX in telnet. The stick repeats each value: `PON_VENDOR_ID=...`.
2. **Ask for their go-ahead: the Internet stops now.**
3. Turn off the Livebox, unplug the fiber from it, and plug it in the stick until it clicks.
4. Type `reboot` on the stick, wait 90 seconds, and open telnet again.
5. Run `diag gpon get onu-state`.

Done when the state is `O5`. It can take up to 5 minutes: check every minute. Then see [TROUBLESHOOTING.md](TROUBLESHOOTING.md), by state.

### 6. Identify the equipment of Orange

1. Run `omcicli mib get 131` and read `OltVendorId`.
2. They type it in the window of GO-BOX, which displays the next lines to paste. If it is empty, they press Enter.
3. They paste them, except the ones after "Only if the connection does not work at the end". If the `OltVendorId` was empty, they paste those too.
4. `reboot`, wait 90 seconds, open telnet again.

Done when the state is `O5` again.

### 7. Connect the gateway

1. They fill in the third part of GO-BOX in UniFi (guide, STEP 9), on the connection of port 10. They read the VLAN ID and the first characters of the options 60 and 77 back to you: option 77 starts with `FSVDSL`.
2. Unplug the fiber from the stick, move the stick from port 11 to port 10, and plug the fiber back.
3. Wait 3 minutes.

Done when Settings > Internet shows a public IPv4 address, and a web page opens on a device without mobile data. An address that starts with `10.`, `192.168.` or `172.16.` to `172.31.` is not a public one: see [TROUBLESHOOTING.md](TROUBLESHOOTING.md).

## Finish

### 8. Clean up

- The port of the computer goes back to its usual network, and `CONF LEOX` is deleted.
- The private file of step 4 is deleted, or moved to a password manager.
- The Livebox stays in a cupboard: it is the way back, and Orange asks for it at the end of the contract.
- IPv6 is optional: propose the fourth part of GO-BOX (guide, STEP 11) after a few days without a problem.

Done when each point is confirmed.

## Way back

Propose it after one hour of cut without progress, and follow it as soon as the person asks for it. The stick keeps its settings, so the next attempt restarts at step 5.

1. Unplug the fiber from the stick and plug it in the Livebox.
2. Turn on the Livebox and wait until its light is steady, which can take 10 minutes.
3. If they already reached step 7, use the connection of the port of the Livebox again in UniFi.

Done when a web page opens without mobile data.
