# RetroUSB for Windows x64

Use the updater supplied with your compatible RetroUSB drive. Release files may appear on GitHub before an update is offered. **Wait for the updater to offer an update.** Never extract a release archive over your drive or install individual component files by hand.

## Check for updates

1. Save your game, exit the emulator and close RetroUSB.
2. On a Build 2 drive, open **Update.exe** beside the **USB-Ready** folder. Leave the drive connected. If there is no update available, you can keep playing.
3. If you are offered Build 3, choose **Yes** and wait for the completion message. Close that message.
4. Double-click **Play Windows.exe** next to **Update.exe**. Use this launcher every time, even if the older updater mentions the USB-Ready folder. If Build 4 is available for your drive, setup can install it automatically before the library opens. Keep the drive connected throughout setup.

You can play offline. Public updates require no GitHub account or Git installation. Build 2's Settings menu checks a separate channel. These instructions apply to compatible Windows gift drives with both root programs and a USB-Ready folder. Contact the drive owner if your layout differs.

The original updater has no Windows publisher signature. The updater checks package signatures separately. Obtain it from the drive owner or verify its SHA-256 against a copy from the owner. Follow Windows security warnings.

## If something goes wrong

Close RetroUSB and reopen Update.exe. If it detects an interrupted replacement, choose recovery. Keep backup folders until you know the player works. If you see an error, contact the drive owner. Do not erase or reformat the drive. Back up personal files separately.

For an offline update, use the complete **Offline update** folder supplied by the drive owner. Keep it beside Update.exe until the player opens. Keep **RetroUSB-Application** intact. It contains recovery copies, including the Backups folder. An older updater may leave a backup beside USB-Ready until the next successful launch.

## Scope and privacy

Online update checks contact GitHub for signed notices and required software files. The updater sends no game list, profile, save, or device identifier. The host can see standard request metadata such as the IP address.

The original updater checks the signed inventory and replaces managed player files and verification records. The transition to Build 4 also updates Play Windows.exe and Update.exe. The full inventory stays on the drive. Incompatible layouts or modified files can stop the update. Keep your own independent backup of personal data.

## Maintainers

Build on Windows x64 with Go. Run **go test ./...** and **go vet ./...**. Build with:

    go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o Update.exe .

Set RETROUSB_TEST_ROOT to an existing player folder for a read-only signed installation check. Set RETROUSB_ONLINE_TEST=1 to include a public network check. See [the release procedure](RELEASING.md). Go runtime license included in GO-LICENSE.txt.
