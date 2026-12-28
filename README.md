# RetroUSB • Build 5

**Use the launcher on your drive.** The files under GitHub Releases are signed update components for the updater. Wait for your drive to offer the update. Keep the drive connected until the player has closed and the update has finished.

## Get Build 5 on Windows x64

1. Save your game, exit the emulator and close RetroUSB.
2. **Coming from Build 2?** Open **Update.exe** beside **USB-Ready**. Accept Build 3 when offered, wait for completion and close the message. If you already have Build 3 or later, continue below.
3. Double-click **Play Windows.exe** at the top of the drive. Build 3 installs Build 4 before opening the library when the update is available.
4. Build 4 checks for Build 5 in the background. Let it finish downloading, then close RetroUSB normally so it can install. Reopen **Play Windows.exe**. You can also use **Settings → Updates → Check GitHub** and choose **Update and close** when offered.
5. Check **Settings → Updates** for the build number. If it still says Build 4, check again when online. You can keep playing offline.

You do not need Git or a GitHub account. Use **Play Windows.exe** even if an older message mentions PLAY.exe inside USB-Ready. The update also refreshes the Mac and Linux launchers on the same drive. After updating on Windows, use **Play Mac.command** or **Play Linux.sh** on the corresponding system.

## Make the library yours

Open Build 5 once, then close the player before changing files. Leave the original `USB-Ready/Games` folder intact.

- **Personal games** go in the matching console folder under **My Games**, beside **USB-Ready**. For example, put a game you have permission to use at `My Games/NES/Orbit.nes`. Give each game a unique filename. Restart the player to see additions alongside the other games.
- **Optional artwork and details** belong beside the game. For this example, use `Orbit.cover.png`, `Orbit.snap.jpg` and `Orbit.json`. The JSON can contain `{"title":"Orbit Deluxe","genre":"Racing","players":2,"franchise":"Orbit"}`. Keep the game filename stable so the player can find its saves.
- **Signed expansion packs** come from the pack owner. Extract each trusted ZIP into its own new folder under **Expansion Packs**. A pack named Summer should have `Expansion Packs/Summer/pack.json`. Keep the files together and unchanged. There is no installer to run.
- **Missing a game?** Check `My Games/Import report.txt` for skipped files and conflicts. The Windows library shows additions in its menus. The separate RetroArch playlists still use the original collection.

## Get help or replay the intro

On Windows, choose **Help** on the start screen or press **F1** in the library. The guide covers file formats, adding games, artwork, settings, controllers, saves, backups and troubleshooting. During a game, F1 opens the emulator Quick Menu.

Choose **Replay intro** in Help for the 36-second Christmas walkthrough. Enter pauses or resumes, Left restarts and Esc skips. The walkthrough uses on-screen instructions and arcade sound effects. If you have already seen an earlier intro, you can replay this one from Help.

## If an update stops

Close RetroUSB and reopen **Update.exe**. Choose recovery if offered. Keep **RetroUSB-Application** and its **Backups** folder intact. If a file is reported as modified or missing, contact the drive owner before changing it. Do not erase or reformat the drive. Keep an independent backup of your saves and personal files.

For an offline update, follow the instructions included with the complete package from the drive owner. The original Windows updater has no Windows publisher signature. Its package signature checks are separate. Obtain the updater from the drive owner and follow Windows security warnings.

## Scope and privacy

The updater contacts GitHub for signed notices and software components. The full inventory stays on your drive. The updater sends no game list, profile, save or device identifier. GitHub can see standard request information such as the IP address. Game files and expansion packs are distributed separately from player updates.

## Intro sound credits

The walkthrough uses edited effects marked CC0 by their creators on Freesound. Thanks to [5ro4](https://freesound.org/people/5ro4/sounds/611108/), [Wastefield](https://freesound.org/people/Wastefield/sounds/691288/), pumodi ([move](https://freesound.org/people/pumodi/sounds/150216/) and [select](https://freesound.org/people/pumodi/sounds/150222/)), [el_boss](https://freesound.org/people/el_boss/sounds/677861/) and [SkySpeira](https://freesound.org/people/SkySpeira/sounds/715067/).

## Maintainers

Build on Windows x64 with Go. Run **go test ./...** and **go vet ./...**. Build the original updater with the following command.

    go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o Update.exe .

Set RETROUSB_TEST_ROOT to an existing player folder for a read-only signed installation check. Set RETROUSB_ONLINE_TEST=1 to include a public network check. See [the release procedure](RELEASING.md). Go runtime license included in GO-LICENSE.txt.
