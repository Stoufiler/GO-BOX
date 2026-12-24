<div align="center">
<img src="images/logo.png" width="50%">
<h1>GO-BOX</h1>
<small><i>Tool to help you to bypass your Livebox or Funbox</i></small></br>

![GitHub all releases](https://img.shields.io/github/downloads/Stoufiler/GO-BOX/total?style=for-the-badge)
</div>

# Overview
GO-BOX is an application written in GO that allows you to automatically generate commands to help you to bypass your Livebox or Funbox

This idea came to me while looking for how to replace my Livebox with my UDM SE.

I've spent so much time to find how to configure the SFP GPON and DHCP Options, so to learn GO and share to community I decided to create this simple app

# Setup
## Use binaries
Download the [latest release](https://github.com/Stoufiler/GO-BOX/releases/latest) according to your OS, along with `checksums.txt`

```bash
sha256sum --check --ignore-missing checksums.txt # macOS: shasum -a 256
tar -xzf GO-BOX_Linux_x86_64.tar.gz
./GO-BOX --help
```

Releases later than v0.1.8 are built by GitHub Actions. To check that a file comes from this repository, use the [GitHub CLI](https://cli.github.com/):
```bash
gh attestation verify GO-BOX_Linux_x86_64.tar.gz --repo Stoufiler/GO-BOX
```

## Compile by yourself
You need Go 1.26 or later
```bash
git clone https://github.com/Stoufiler/GO-BOX.git
cd GO-BOX
go build -o GO-BOX .
./GO-BOX --help
```

# Usage
```bash
NAME:
   GO-BOX - CLI tool to fetch infos from Livebox/Funbox

USAGE:
   GO-BOX [global options] command [command options]

COMMANDS:
   livebox  Fetch infos from Livebox
   funbox   Fetch infos from Funbox
   help, h  Shows a list of commands or help for one command

GLOBAL OPTIONS:
   --ip string        IP address of box (use https://<ip> if the box requires HTTPS)
   --password string  Password of box [$GOBOX_PASSWORD]
   --insecure-tls     Accept the self-signed HTTPS certificate of the box
   --debug            Print the responses of the box without their private values, to report a bug
   --help, -h         show help
   --version, -v      print the version
```

The password is asked interactively. For a script, set the `GOBOX_PASSWORD` environment variable. Avoid `--password`: the other users of the computer can see it, and it stays in the history of your shell.

## Windows

Open a powershell terminal or cmd and go to executable file
```powershell
.\GO-BOX.exe --ip 192.168.1.1 livebox
```

## Linux / MacOS

Open a terminal and go to executable file
```bash
./GO-BOX --ip 192.168.1.1 livebox
```

## HTTPS
Some firmwares redirect to HTTPS with a self-signed certificate. If you get a certificate error, and you are connected to your own network, add `--insecure-tls`:
```bash
./GO-BOX --ip https://192.168.1.1 --insecure-tls livebox
```

## Security
- Most boxes only support HTTP: the password is then readable on your local network. Run GO-BOX from a computer connected directly to the box.
- The password is only sent to the address given with `--ip`: GO-BOX ignores the proxy settings and refuses redirections to another host.
- The output contains your connection credentials (DHCP option 90, or the PPPoE password), and the error messages can contain the serial number of the box. Redact them before you share it, for example in an issue.

## Example
Do not copy, because some values are redacted due to security/privacy reasons and each modem has its own unique values
```bash
./GO-BOX --ip 192.168.1.1 livebox
Enter Password:

✅ Successfully connected to Livebox 5 (firmware XXXX) ! ✅

===========LEOX GPON COMMAND=============
flash set GPON_SN SMBS031E9F7D
flash set PON_VENDOR_ID SMBS

## Unplug fiber from Livebox and plug it into UDM and wait a minute ##

Execute this command -> omcicli mib get 131

OLT VENDOR ID (HWTC, ALCL, ...) : ALCL

Execute this command -> flash set OMCC_VER 128
flash set HW_HWVER SMBSSGLBF121
flash set OMCI_SW_VER1 SAHEOFR046600
flash set OMCI_SW_VER2 SAHEOFR045314
flash set OMCI_TM_OPT 0
flash set OMCI_OLT_MODE 1
=========================================

==========UDM PRO SE SETTINGS============
NAME              : LEOX GPON
VLAN ID           : 832
MAC Address Clone : XX:XX:XX:XX:XX:XX
DHCP OPTION 60    : sagem
DHCP OPTION 77    : FSVDSL_livebox.Internet.softathome.Livebox5
DHCP OPTION 90    : 00:00:00:00:00:00:00:00:00:00:00:1a:09:00:00:05:58:01:03:41:01:0D:66:74:69:2F:67:66:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX:XX
DHCP CoS          : 6 (Requires Network App 7.4.X or later)
=========================================
```
## Report a bug
Run the same command with `--debug` and add the output to your issue. The debug lines hide the serial numbers, the addresses and the credentials, but the rest of the output does not: only copy the lines that start with `[debug]`.
```bash
./GO-BOX --ip 192.168.1.1 --debug livebox
```

## Release a new version
Push a tag: GitHub Actions builds the binaries and publishes the release.
```bash
git tag v0.2.0
git push origin v0.2.0
```

## Contribution
If you encounter any OLT Vendors that are unknown to us please open an issue so we can figure it out together!

## Special thanks
I would never have been able to have all this information without the help of the [lafibre.info](https://lafibre.info/remplacer-livebox/mise-en-route-leox-lxt-010h-d/) forum as well as [iMordo](https://github.com/iMord0)

Thanks to them !
