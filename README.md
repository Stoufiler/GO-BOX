<div align="center">
<img src="images/logo.png" width="50%">
<h1>GO-BOX</h1>
<small><i>Replace your Livebox or your Funbox with your own router</i></small></br>

![GitHub all releases](https://img.shields.io/github/downloads/Stoufiler/GO-BOX/total?style=for-the-badge)
</div>

# What does it do?
Your Livebox (Orange France) or your Funbox (Orange Poland) contains the settings of your fiber connection. GO-BOX reads them, puts them on a LEOX GPON stick, and tells you what to copy in a UniFi UDM PRO SE, to use your own equipment instead.

GO-BOX only **reads** the settings of your box: it never changes anything in it. It changes the stick only if you accept, and shows each change first.

📖 **New to this? Follow the [step-by-step guide](https://stoufiler.github.io/isp/bypass-livebox/)**: it explains what to buy and what to do, from beginning to end.

# Quick start
**1. Download** the file for your computer from the [latest release](https://github.com/Stoufiler/GO-BOX/releases/latest), and extract it:

| Computer | File |
|---|---|
| Windows | `GO-BOX_Windows_x86_64.zip` |
| Mac (Apple chip) | `GO-BOX_Darwin_arm64.tar.gz` |
| Mac (Intel) | `GO-BOX_Darwin_x86_64.tar.gz` |
| Linux | `GO-BOX_Linux_x86_64.tar.gz` |

**2. Connect** your computer to your box, and open a terminal in the folder that contains GO-BOX.

**3. Run** the command for your box:

| | Livebox | Funbox |
|---|---|---|
| Windows | `.\GO-BOX.exe livebox` | `.\GO-BOX.exe funbox` |
| Mac / Linux | `./GO-BOX livebox` | `./GO-BOX funbox` |

**4. Type the password** of the administration page of your box (http://192.168.1.1). Nothing appears while you type, this is normal.

**5. Follow the instructions** on the screen. Answer `y` to let GO-BOX configure the stick, or press Enter to copy the commands yourself. What you have to copy is in green.

**6. Check the stick** at any time with `./GO-BOX stick`, once the fiber is in it. It tells if Orange accepts the stick, how much light it receives, and what to do if something is wrong. It does not change anything.

# Get help from an AI
An AI assistant can guide you step by step: what to plug, how long to wait, and what to check. Copy this into the one that you use:

```text
Read https://raw.githubusercontent.com/Stoufiler/GO-BOX/main/skills/replace-livebox/SKILL.md
and guide me, one step at a time, to replace my Livebox.
```

With an assistant that supports skills, like Claude Code, install it with `npx skills add Stoufiler/GO-BOX`.

Never give it your password or the values that GO-BOX displays: it does not need them.

# Example
Do not copy these values: each box has its own.

```
$ ./GO-BOX livebox
Password of the box 192.168.1.1 (hidden while you type):

⏳ Reading the settings of the box, please wait...

✅ Connected to Livebox 5 (firmware XXXX)
👉 What you have to copy is in green.

GO-BOX can configure a LEOX stick for you. It shows each change and asks before it writes.
Do you want GO-BOX to configure the stick? (y, or Enter to copy the commands yourself): y

===== 1. Configure the GPON stick =====
Leave the fiber in the box for now: the Internet keeps working.
...
✅ Connected to the stick

Changes on the stick (keep a copy of the current values, to be able to go back):

GPON_SN        : XXXXXXXXXXXX -> SMBSXXXXXXXX
PON_VENDOR_ID  : XXXX -> SMBS

Write these values on the stick? (y, or Enter to stop): y
✅ Written and checked
```

GO-BOX then gives the settings of the router, tells you when to move the fiber, and waits until Orange accepts the stick.

This is new: one complete installation worked with it, with a Livebox S, an LXT-010S-H stick (firmware V3.3.4L4rc5) and a UDM SE. If something goes wrong, put the fiber back in the box, and [tell us](https://github.com/Stoufiler/GO-BOX/issues/new/choose).

<details>
<summary>If you prefer to copy the commands yourself</summary>

```
===== 1. Configure the GPON stick =====
Connect to the stick (telnet 192.168.100.1) and paste these lines:

flash set GPON_SN SMBSXXXXXXXX
flash set PON_VENDOR_ID SMBS

===== 2. Identify the equipment of Orange (OLT) =====
Move the fiber from the box to the stick and wait a minute.
Then run this on the stick:

omcicli mib get 131

Which OltVendorId does it display? (ALCL, HWTC... or Enter if you do not know): ALCL

Paste this on the stick:

flash set OMCC_VER 128
flash set HW_HWVER SMBSXXXXXXXX
flash set OMCI_SW_VER1 SAHEOFRXXXXXX
flash set OMCI_SW_VER2 SAHEOFRXXXXXX
flash set OMCI_TM_OPT 0
flash set OMCI_OLT_MODE 1

===== 3. Configure the UDM PRO SE =====
In UniFi Network, open Settings > Internet and choose the connection of the stick.
Set Advanced to Manual, then copy these values:

Name                   : LEOX GPON
VLAN ID                : 832
MAC Address Clone      : XX:XX:XX:XX:XX:XX
IPv4 Connection        : DHCP
DHCP Client Option 60  : sagem
DHCP Client Option 77  : FSVDSL_livebox.Internet.softathome.Livebox5
DHCP Client Option 90  : 00:00:00:00:00:00:00:00:00:00:00:1a:09:00:00:05:58:01:03:41:01:0D:XX:XX:XX:XX...
DHCP CoS               : 6

===== 4. Optional: add IPv6 =====
Only once the Internet connection works, and with UniFi OS 4.4 or later, copy these values:

IPv6 Connection        : DHCPv6
DHCP Client Option 1   : 00:03:00:01:XX:XX:XX:XX:XX:XX
DHCP Client Option 11  : 00000000000000000000001a0900000558010341010DXXXXXXXX...
DHCP Client Option 15  : FSVDSL_livebox.Internet.softathome.Livebox5
DHCP Client Option 16  : 0000040E0005736167656D
DHCPv6 CoS             : 6
Prefix Delegation Size : 56
```

</details>

The names are the ones of UniFi Network. You need version 7.4 or later, and UniFi OS 4.4 or later for IPv6 (Livebox only).

# It does not work?
| Message or problem | What to do |
|---|---|
| `wrong password` | Use the password of the administration page of the box, not the one of the Wi-Fi |
| `no answer from...` | Connect your computer to the box. If it is on the network of the stick, check "Allow Internet Access" on this network in UniFi. If your box has another address, add it: `./GO-BOX --ip 192.168.1.254 livebox` |
| `the box uses an unknown certificate` | Boxes create their own certificate. If you are connected to your own box, add `--insecure-tls` |
| `This box has no built-in fiber modem` | Your fiber modem (ONT) is a separate device, as with the Livebox 4: only the settings of the router are displayed |
| `no answer from the stick` | Plug the stick in port 11, wait a minute, and put your computer on the same network ([guide](https://stoufiler.github.io/isp/bypass-livebox/), steps 1 to 3) |
| `keeps an old telnet session` | The stick only accepts one telnet session, and does not forget an interrupted one: close the other telnet windows, or unplug the stick for 10 seconds, plug it back in and wait 2 minutes |
| `refuses telnet` | The stick is starting: wait 2 minutes. Otherwise, install the firmware of the guide (step 4) |
| `O1: no light from the fiber` | Each plug must have the color of its socket, on the wall and on the stick: green with green, blue with blue |
| Orange accepts the stick (`O5`), port 10 is green, but there is no public IP address | In UniFi, set the speed of port 10 to `Auto`. With `GbE`, no data passes between the stick and the UDM |
| The option 77 starts with `2` | This is a mistake of the versions before 0.2.0: the value must start with `FSVDSL` |
| macOS refuses to open GO-BOX | Open System Settings > Privacy & Security and click "Open Anyway" |
| The vendor of the OLT is unknown | [Open an issue](https://github.com/Stoufiler/GO-BOX/issues/new/choose) so that we can figure it out together! |

## Still stuck?
Run GO-BOX with `--debug`:
```bash
./GO-BOX --debug
```
It tests everything and displays a report with the error messages and the answers of your box. Copy it in a [new issue](https://github.com/Stoufiler/GO-BOX/issues/new?template=bug_report.yml): this is what helps the most to fix the problem, because the developers do not have your model of box.

Your serial numbers, addresses, user names and passwords are hidden from the report. Do not send the normal output of GO-BOX: it contains them.

# Options
Put them before the command, for example `./GO-BOX --ip 192.168.1.254 livebox`.

| Option | Description |
|---|---|
| `--ip` | Address of the box, `192.168.1.1` by default. Use `https://192.168.1.1` if the box requires HTTPS |
| `--insecure-tls` | Accept the certificate of the box, even if it is unknown |
| `--stick-ip` | Address of the GPON stick, `192.168.100.1` by default |
| `--debug` | Display a report without your personal data, to send in an issue. `--issue` does the same |
| `--password` | Password of the box. Not recommended: it stays in the history of the terminal, and the other users of the computer can see it. In a script, use the `GOBOX_PASSWORD` environment variable instead |

# Security
- The password is only sent to the box: GO-BOX ignores the proxies and refuses to be redirected to another device.
- Over HTTP, the other devices of your network could read the password. If your box supports it, use `--ip https://192.168.1.1`.
- Do not share the normal output: it identifies your Internet connection. Use `--debug` to get a report that you can share. You can also share the result of `GO-BOX stick`: it hides the serial number.
- The stick only has telnet and a web page without encryption, with a password that is the same for all the LEOX sticks. Leave it on its own network, as in the guide.
- The releases later than v0.1.8 are signed by GitHub. To check a file, use the [GitHub CLI](https://cli.github.com/): `gh attestation verify GO-BOX_Linux_x86_64.tar.gz --repo Stoufiler/GO-BOX`

# Development
You need [Go](https://go.dev/dl/) 1.26 or later.
```bash
git clone https://github.com/Stoufiler/GO-BOX.git
cd GO-BOX
go build -o GO-BOX .
go test ./...
```

```
main.go              starts GO-BOX and displays the errors
internal/cli         commands, options and questions to the user
internal/box         connection to the box and reading of its settings
internal/stick       state of the GPON stick (web page) and its configuration (telnet)
internal/display     instructions displayed to the user
internal/safetext    cleaning of the texts sent by the box
```

The tests use a simulated box (`internal/box/boxtest`) and a simulated stick (`internal/stick/sticktest`), so you do not need real ones.

To publish a release, push a tag. GitHub Actions does the rest:
```bash
git tag v0.2.0
git push origin v0.2.0
```

# Special thanks
I had this idea while looking for how to replace my Livebox with my UDM SE. I spent so much time finding how to configure the GPON and the DHCP options that I decided to share this tool, and to learn Go at the same time.

I would never have been able to have all this information without the help of the [lafibre.info](https://lafibre.info/remplacer-livebox/mise-en-route-leox-lxt-010h-d/) forum as well as [iMordo](https://github.com/iMord0).

Thanks to them!
