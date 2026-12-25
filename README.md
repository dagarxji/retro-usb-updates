# RetroUSB for Windows x64

**Standalone updater preview for the desktop Build 2 layout.** There is no public player release yet. This tool checks for software updates. It cannot install a new library or convert an older player.

## Check for updates

1. Save your game, exit the emulator and close RetroUSB.
2. Open **Update.exe** beside the **USB-Ready** folder. If you need a copy, [download Update.exe](https://github.com/dagarxji/retro-usb-updates/raw/main/Update.exe). Keep it outside USB-Ready.
3. If a newer compatible build is offered, choose **Yes**. Leave the drive connected until the completion message appears.
4. Open **USB-Ready** and start **PLAY.exe**.

You can always play offline. No GitHub account or Git installation is required for the public channel. Build 2's Settings menu still checks the private channel. Use the separate tool for this public channel. Only use it on the desktop layout with USB-Ready alongside Update.exe. Other launcher variants and installations with PLAY.exe at the root of the drive are unsupported.

The preview executable has no Windows publisher signature. Obtain it from the drive owner or verify its SHA-256 against a copy from the owner. Follow Windows security warnings.

## If something goes wrong

Close RetroUSB and reopen Update.exe. If it detects an interrupted replacement, choose recovery. Keep backup folders until you know the player works. If you see an error, contact the drive owner. Do not erase or reformat the drive. Back up personal files separately.

For an offline release the owner can provide an **Offline update** folder beside Update.exe with the public signed stable.json and Player.zip. Move that folder away once finished to return to online checks.

## Scope and privacy

Checks contact GitHub for a fixed public notice and, after confirmation, a versioned package. The updater sends no game list, profile, save, or device identifier. Standard web request metadata such as the IP address is visible to the host.

The updater verifies the installed signed inventory and four player components. It stages their replacements and verification records on the same volume. Only PLAY.exe, Runtime/Lounge.exe, Runtime/_internal/Main.qml, Runtime/_internal/base_library.zip and the three Setup verification records are managed. The full inventory stays on the drive. Incompatible layouts or inventory changes require a separately reviewed migration.

File checks and interrupted replacement recovery do not test whether a new game or launcher works. Keep previous backups. This preview has been tested with simulated releases. A physical USB pilot is still needed before broad distribution.

## Maintainers

Build on Windows x64 with Go. Run **go test ./...** and **go vet ./...**. Build with:

    go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o Update.exe .

Set RETROUSB_TEST_ROOT to an existing player folder for a read-only signed installation check. Set RETROUSB_ONLINE_TEST=1 to include a public network check. See [the release procedure](RELEASING.md). Go runtime license included in GO-LICENSE.txt.
