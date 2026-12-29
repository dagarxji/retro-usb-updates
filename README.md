# RetroUSB • Build 9.4 for Windows

## Keep your recordings and screenshots

RetroUSB 9.4 fixes a startup error that could appear after recording a game or taking a screenshot. Recognized captures can stay in place, including RetroArch recordings that contain WAV audio under an MKV filename.

- Keep MKV, WebM, MP4, AVI and WAV recordings directly in **Windows/recordings**.
- Keep PNG, JPEG and BMP screenshots in **Windows/screenshots**, **Saves/Screenshots** or your profile’s **Screenshots** folder.

The player checks the folder, filename and file header. Unexpected programs, scripts, shortcuts and installers still block startup. Save locations and state slots work as in 9.3.

## Find your saves

Start a game from the RetroUSB library. The player checks the main save folder and the emulator subfolder for the selected profile. It checks in-game saves and state slots separately across all 16 systems. New saves normally go into emulator subfolders.

If both locations have competing saves, choose **Yes** for the emulator subfolder or **No** for the main folder. **Cancel** leaves both untouched. The choice applies to this session. RetroUSB keeps both folders in place. On PlayStation, a populated card takes priority over a formatted empty one.

The standalone RetroArch menu uses one folder layout for the session. Launch from the RetroUSB library for automatic matching.

## Take your collection to a Windows PC

Open **Play Windows.exe** on your USB and choose **Install on this PC** from the opening menu.

- **Full** copies the built-in library and your selected additions. Once installation finishes, close the USB player and open the installed copy to play without the drive.
- **Light** installs the player and emulators on your PC. Keep the USB connected for the built-in games and any linked **My Games** and **Expansion Packs** folders.

Choose whether to include personal games, signed expansion packs, downloaded covers, profiles and favorites, saves and screenshots, and controller mappings. The space estimate changes with your selections. Choose a new folder. If any files are skipped, check **Installation report.txt** beside the installed launcher.

Profiles and saves are copied once. Progress on the PC and USB stays separate. Each copy checks for player updates independently.

Build 9.2 also repairs two NES controller filenames if a copy lost the initial space and the file still matches the signed original.

## Update to 9.4

Open **Play Windows.exe** while online. When the update is ready, close RetroUSB normally and keep the drive connected until installation finishes. Reopen the player and check **Settings → Updates** for **9.4**. Earlier builds may need intermediate updates.

The updater may display **Build 16**, the internal revision for 9.4. The two .bin files are downloaded automatically. Leave them on GitHub.

## Choose where your games play sound

Open **Settings → Audio output** to choose speakers, headphones or a controller. **Automatic** skips recognized PS4 and PS5 controllers. To use headphones plugged into a controller’s 3.5 mm jack, connect the controller by USB and select its audio output.

The same choice applies to the welcome video and games across all profiles on this installation. If the selected device is missing, RetroUSB tries another regular output and remembers your choice for when it returns. If only controller outputs are available, Automatic stays silent.

## Open the RetroArch Quick Menu

The game screen now shows the shortcut beside Select and Back, with button icons for supported controllers. During play, press **F1** or **Start + Select** together. On Switch Pro use **Plus and Minus**, on PS4 use **Options + Share**, and on PS5 use **Options + Create**.

For a live audio change, open **Settings → Audio → Output → Device** in RetroArch. Exit normally to save the new device for future launches.

## Automatic startup recovery on Windows

Open **Play Windows.exe** as usual. Starting with Build 9, if the library or menu fails to open, Play checks for a newer signed release. When one is available, it installs the required updates in order and reopens the player automatically. Keep the drive connected until the menu returns.

If no update is available, Play shows the build number, installation folder and original error. Keep your saves in place and report that message. If the launcher itself cannot start, use **Update.exe** beside **Play Windows.exe**.

## Get Build 9.2 on Windows x64

1. Save your game, exit the emulator and close RetroUSB.
2. **Coming from Build 2?** Open **Update.exe** beside **USB-Ready**. Accept Build 3 when offered, wait for completion and close the message. If you already have Build 3 or later, continue below.
3. Double-click **Play Windows.exe** at the top of the drive. Build 3 installs Build 4 before opening the library when the update is available.
4. Builds 4 through 8 download one update at a time in the background. Close RetroUSB normally and leave the drive connected while the update installs. Reopen **Play Windows.exe** after each step. The sequence is 4 → 5 → 6 → 7 → 8 → 9 → 9.1 → 9.2. Builds 6 and later show a notice when an update is ready.
5. Check **Settings → Updates** for the installed build. If the download was still running when you closed the library, open it again when online. You can also choose **Check for updates**.

No GitHub account or Git installation is required. Existing Mac and Linux players are unchanged by Build 9.2.

## Windowed mode for Windows

Open **Graphics & gameplay** to set **Game selection** and **Emulator** independently. You can browse in a resizable window and launch games fullscreen, or keep both in windows.

- **Game selection** changes immediately for the current profile.
- **Emulator** takes effect on the next launch. Choose **All consoles** for the default, or select one console to override it. Choose **Use global** to inherit the default again.
- **Edit controls** can show a still image of the paused game behind the editor. Hold both stick buttons during Quick Play, choose **Edit controls**, then go back and select **Resume**. The image stays in memory until you resume or exit. Some video drivers may show a dark background instead.

## More Windows features

- **Use the stick and the D-pad together.** Select a game, open **Edit controls → Stick as D-pad**, choose the left or right stick and save with **S** or the controller Menu button. The D-pad stays active. Choose Off to restore analog movement.
- **Try five CRT filters.** In a game, press **F1** or Start + Select. Open **Shaders**, enable **Video Shaders** and choose **Load Preset**. Use Save Game Preset or Save Core Preset to keep your choice. The filters are optional and require a compatible video driver.
- **Change any cover.** Choose **Find artwork → Search online** and pick an edition. Repeat to change it again. RetroUSB saves the selected image for offline use and leaves original artwork intact.
## Make the library yours

Open RetroUSB once, then close the player before changing files. Leave the original `USB-Ready/Games` folder intact.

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

Online artwork lookup is optional. It requests a console index from [Libretro Thumbnails](https://github.com/libretro-thumbnails) on GitHub and matches titles locally. GitHub receives the request for the cover you select. Your games and library list stay on your drive.

## Intro sound credits

The walkthrough uses edited effects marked CC0 by their creators on Freesound. Thanks to [5ro4](https://freesound.org/people/5ro4/sounds/611108/), [Wastefield](https://freesound.org/people/Wastefield/sounds/691288/), pumodi ([move](https://freesound.org/people/pumodi/sounds/150216/) and [select](https://freesound.org/people/pumodi/sounds/150222/)), [el_boss](https://freesound.org/people/el_boss/sounds/677861/) and [SkySpeira](https://freesound.org/people/SkySpeira/sounds/715067/).

## Maintainers

Build on Windows x64 with Go. Run **go test ./...** and **go vet ./...**. Build the original updater with the following command.

    go build -trimpath -buildvcs=false -ldflags "-s -w -H windowsgui" -o Update.exe .

Set RETROUSB_TEST_ROOT to an existing player folder for a read-only signed installation check. Set RETROUSB_ONLINE_TEST=1 to include a public network check. See [the release procedure](RELEASING.md). Go runtime license included in GO-LICENSE.txt.
