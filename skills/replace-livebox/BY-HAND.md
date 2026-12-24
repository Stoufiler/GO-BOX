# Configure the stick by hand

For a person who prefers to type the commands, or when GO-BOX cannot configure the stick. It replaces the steps 5 and 6 of [SKILL.md](SKILL.md): come back there for step 7.

## Before the cut

1. Install `telnet` on the UDM and connect to the stick (guide, STEP 6). Installing it needs the Internet.
2. Run `GO-BOX livebox`, press Enter at the question about the stick, and press Enter again at the question about the `OltVendorId`. GO-BOX displays everything. They save it in a private file: it is their copy if the window closes.
3. Fill in the third part of GO-BOX in UniFi, as in step 5 of SKILL.md.
4. Run `GO-BOX livebox` a second time, and leave it waiting at the question about the `OltVendorId`, on a computer that does not go to sleep.
5. Paste the lines of the first part in telnet. The stick repeats each value: `PON_VENDOR_ID=...`.

Done when the copy is saved, the second window waits at the question, and the stick has repeated both values.

## Cut: the Internet is down

1. **Ask for their go-ahead: the Internet stops now.**
2. Turn off the Livebox, unplug the fiber from it, and plug it in the stick until it clicks.
3. Type `reboot` on the stick, wait 90 seconds, and open telnet again.
4. Run `diag gpon get onu-state` until it displays `O5`. It can take up to 5 minutes. For another state, see [TROUBLESHOOTING.md](TROUBLESHOOTING.md).
5. Run `omcicli mib get 131` and read `OltVendorId`.
6. They type it in the window of GO-BOX, which displays the next lines to paste. If it is empty, they press Enter.
7. They paste them, except the ones after "Only if the connection does not work at the end". If the `OltVendorId` was empty, they paste those too.
8. `reboot`, wait 90 seconds, open telnet again.

Done when the state is `O5` again.
