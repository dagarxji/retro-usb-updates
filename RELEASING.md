# Owner release procedure

Build and sign the player on the private development machine. Keep keys, approved inventories and private packages out of this repository. Use the original trusted signing identity. The public key in public.txt is embedded into Update.exe.

1. Prepare an isolated signed desktop build. Keep all library records byte-identical and in order. Only the four managed software records may change their size and uppercase SHA-256. Review the actual binaries and Python resources for embedded private content, permissions, license requirements and distribution suitability.
2. In a private working copy set RETROUSB_BASE to the absolute Build 2 USB-Ready path, RETROUSB_TARGET to the new signed player directory, RETROUSB_BUILD to its integer build number and RETROUSB_OUT to a new absolute folder outside the repository. Run **go test -run ^TestPrepareRelease$ -v -count=1**. Verify the test ran and produced Player.zip and payload.json. This rejects other changes. Never substitute a private release ZIP.
3. Sign the exact payload.json bytes locally using RSA PKCS#1 v1.5 and SHA-256 with the pinned key. Encode the original bytes and signature as standard Base64 in a JSON object with fields Payload and Signature. Save this as stable.json. The empty object is reserved for a channel with no releases and authorizes no installation.
4. Test the two public files in an Offline update folder on disposable copies of every supported baseline. Test startup, games, controls, rollback and interrupted updates on real removable storage. Check that personal files are unchanged. Use a PC without Git or GitHub credentials too.
5. After explicit release approval, attach only the reviewed Player.zip to the GitHub release tagged build-N, replacing N with the signed build number. Verify the anonymous download against the signed digest. Then commit the matching stable.json to main. Never overwrite old release assets or reuse a build number.
6. Confirm an anonymous check and upgrade. If a correction is needed, issue a new higher signed build. Keep previous working copies for recovery.

The tool checks one fixed public channel. It does not accept arbitrary download locations. A signed release is limited to 128 MiB compressed and expanded. Migrating the updater itself or changing its trusted key requires separate planning.
