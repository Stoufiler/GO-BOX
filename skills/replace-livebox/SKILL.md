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
- **The stick only gets the commands of GO-BOX, the guide and this skill.** A wrong `LAN_SDS_MODE` makes it unreachable without soldering a serial console, and the firmware `V3.3.4L7` is known to close telnet: stay on the version of the guide. A port scan or `nc` on port 23 blocks telnet until the stick restarts: check the stick with `GO-BOX stick`.
- **The Livebox stays as it is**: it is the way back. Nothing here changes its settings.

## Wiring

For a UDM PRO SE: port 9 is the RJ45 WAN port, port 10 the SFP+ WAN port, port 11 the SFP+ LAN port. On another gateway, find the ports with the same roles.

| Phase | Stick | Fiber | Livebox |
|---|---|---|---|
| Prepare (1 to 5) | port 11 | in the Livebox | on |
| Cut (6) | port 11 | in the stick | off |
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
- GO-BOX 0.5.0 or later is on the computer that they will use, and this computer does not go to sleep;
- they keep [Way back](#way-back) at hand, for example as a photo of the screen;
- nobody at home needs the connection for the next two hours.

Done when they confirm the four points, and you have received a message from the mobile connection.

### 3. Reach the stick

The computer is connected to the gateway, and the gateway to the box: this way, the computer reaches the box now, and still reaches the stick when the box is off.

The stick goes in port 11, without the fiber. Follow the guide, STEP 1 to 5: network `CONF LEOX`, and firmware. On this network, **Allow Internet Access** stays checked: without it, the computer loses the Internet and the box as soon as it joins the network. The stick needs about a minute to start each time it is plugged in. Then they run `GO-BOX stick`, which changes nothing and hides the serial number, so they can paste its result here.

Done when `GO-BOX stick` displays `O1: no light`, which is normal without the fiber, the firmware version of the guide, and "GO-BOX can configure this stick".

### 4. Give the identity of the box to the stick

They run `GO-BOX livebox` (guide, STEP 7) the same day as the cut, type the password themselves, and answer `y` when GO-BOX offers to configure the stick. GO-BOX displays the changes: they keep a copy of the current values, then answer `y`.

Done when GO-BOX displays "Written and checked". If it cannot configure the stick, it displays the commands to copy: follow [BY-HAND.md](BY-HAND.md) instead of the steps 5 and 6. A value "(not given by the box)" is a blocker: see [TROUBLESHOOTING.md](TROUBLESHOOTING.md).

### 5. Prepare the gateway

GO-BOX displays the settings of the gateway. They fill them in UniFi (guide, STEP 9), on the connection of port 10, and save them in a private file. They read the VLAN ID and the first characters of the options 60 and 77 back to you: option 77 starts with `FSVDSL`.

They also check that the speed of port 10 is `Auto`, in the settings of this port of the gateway: with `GbE`, the port is green but no data passes.

Done when UniFi has every value, port 10 is on `Auto`, and the private file is saved. Then they press Enter, and GO-BOX displays how to move the fiber.

## Cut: the Internet is down

### 6. Move the fiber

1. **Ask for their go-ahead: the Internet stops now.**
2. Turn off the Livebox, unplug the fiber from it, and plug it in the stick until it clicks. The stick stays in port 11.
3. They press Enter. GO-BOX restarts the stick and waits for Orange, for about 5 minutes.
4. At `O5`, GO-BOX may propose other changes, for the equipment of Orange. They answer `y`, and it restarts the stick again.

Done when GO-BOX displays `O5` after the last restart, then "Move the stick to the Internet port". For another state, see [TROUBLESHOOTING.md](TROUBLESHOOTING.md): fix the cause, then press Enter to check again.

### 7. Move the stick

1. Unplug the fiber from the stick, move the stick from port 11 to port 10, and plug the fiber back.
2. Wait 3 minutes.

Done when Settings > Internet shows a public IPv4 address, and a web page opens on a device without mobile data. An address that starts with `10.`, `192.168.` or `172.16.` to `172.31.` is not a public one: see [TROUBLESHOOTING.md](TROUBLESHOOTING.md).

## Finish

### 8. Clean up

- The port of the computer goes back to its usual network, and `CONF LEOX` is deleted.
- The private file of step 5 is deleted, or moved to a password manager.
- The Livebox stays in a cupboard: it is the way back, and Orange asks for it at the end of the contract.
- IPv6 is optional: propose the last part of GO-BOX (guide, STEP 11) after a few days without a problem.

Done when each point is confirmed.

## Way back

Propose it after one hour of cut without progress, and follow it as soon as the person asks for it. The stick keeps its settings, so the next attempt restarts at step 4.

1. Unplug the fiber from the stick and plug it in the Livebox.
2. Turn on the Livebox and wait until its light is steady, which can take 10 minutes.
3. If they already reached step 7, use the connection of the port of the Livebox again in UniFi.

Done when a web page opens without mobile data.
