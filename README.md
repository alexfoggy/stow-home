# STOW Home

Turn a Mac or Windows PC into a small, single-user S3-compatible store. Use it with a local S3 client, or connect it to [STOW](https://stowfolder.com) over HTTPS. STOW Home runs as a desktop app with a dashboard in your default browser. It works independently of the STOW sync client.

**Preview** · [Mac installer](https://github.com/alexfoggy/stow-home/releases/latest/download/STOW-Home-macOS.dmg) · [Windows installer](https://github.com/alexfoggy/stow-home/releases/latest/download/STOW-Home-Windows-x64.exe) · [SHA-256 checksums](https://github.com/alexfoggy/stow-home/releases/latest/download/SHA256SUMS)

## Install

1. Download the installer and compare its SHA-256 with the release checksums. On macOS use `shasum -a 256 STOW-Home-macOS.dmg`. On Windows use `Get-FileHash .\STOW-Home-Windows-x64.exe` in PowerShell.
2. On macOS 13 or later (Intel and Apple silicon), open the DMG and drag **STOW Home** to Applications. On Windows 10 or later (x64), run the installer and open STOW Home from Start. These previews are ad hoc signed on macOS and unsigned on Windows. The OS may block them. Build from source if required by your device policy.
3. Launch the app. It creates a new, empty bucket, generates keys in Keychain or Credential Manager and opens a local dashboard. Use **Open storage folder** to locate the data. Keep the directory exclusive to STOW Home. Do not put links, junctions or unrelated personal files there.
4. To use it on the same machine, set a path-style S3 client's endpoint to `http://127.0.0.1:19427`, region to `us-east-1` and bucket to `stow-home`. Copy the two keys from the dashboard. No account or network tunnel is required locally. For example, configure a dedicated AWS CLI profile with `aws configure --profile stow-home` and use `aws --profile stow-home --endpoint-url http://127.0.0.1:19427 s3 ls s3://stow-home/`.

## Check that storage is running

Click the yellow house next to **STOW** in the Mac menu bar or in the Windows system tray (check the hidden icons arrow). The menu shows **Local S3 running** and the internet connection status separately. Choose **Open Dashboard** to reopen a closed tab, **Open Storage Folder** to see your files, or **Quit STOW Home** to stop the app.

## Use it outside your home

1. Read the [Tailscale Funnel requirements](https://tailscale.com/docs/features/tailscale-funnel). Your Tailscale network needs MagicDNS, HTTPS certificates and permission to use Funnel. An administrator may need to enable them first. Traffic is subject to Tailscale's bandwidth limits.
2. Choose **Set up internet access**, confirm and follow the sign-in link. The app includes [tsnet](https://tailscale.com/docs/features/tsnet) and registers a separate machine. Keep its assigned name. No router changes or separate VPN client are needed.
3. Wait for the HTTPS address. Initial DNS and certificate setup can take a few minutes. The endpoint and its certificate hostname are public. The dashboard stays on loopback. Only S3 requests with signed headers can access objects. Never forward the dashboard or a local port.
4. In a STOW account without storage connected, open [Connect storage](https://stowfolder.com/app) in a browser and select **STOW Home**. Paste the HTTPS address, access key ID and secret. STOW saves encrypted credentials and can read, write and delete objects. Existing STOW clients can then sign in to that account. Existing buckets are never migrated automatically.
5. Keep the PC awake and online while using it. Closing the tab leaves storage running. Choose **Turn off** to stop the tunnel or **Quit STOW Home** to stop both endpoints. Finish uploads first. Internet access starts off every time. Keep the **Open STOW Home.html** shortcut in the app data directory private.

## Data and limits

- Data lives in `Storage/stow-home` under `~/Library/Application Support/STOW Home` on macOS or `%LOCALAPPDATA%\STOW Home` on Windows. Files are stored as ordinary files. Use disk encryption, lock your user account, monitor free space, and keep a separate backup. A single PC provides no redundancy. STOW folder names, notes metadata and shares also depend on STOW's database.
- Both keys together grant full object access. Protect the clipboard. If keys leak, select **Replace secret key** in the dashboard. This stops internet access and quits the app. Reopen it and update Storage credentials in STOW and in other clients. The access key ID, hostname and files stay the same. Keep the existing keys and Tailscale state safe during migrations.
- Internet access uses a dedicated node with state under `Network`. The app contacts Tailscale only when you turn this on. The release builds disable tsnet log uploads. Remove the machine in Tailscale when permanently retiring it.
- [rclone’s S3 server](https://rclone.org/commands/rclone_serve_s3/) handles SigV4 and storage. Use path-style, header-signed requests. Supports object operations, list, range reads and multipart uploads. Use 6 MiB parts for large files. Requests are capped at 64 MiB with 16 concurrent operations per endpoint. Incomplete multipart upload state and extra object metadata are transient. Restart interrupted transfers after quitting. Avoid case-only name differences on case-insensitive disks. Bucket administration, presigned links, lifecycle policies, versioning and multi-user isolation are outside this preview.
- To uninstall, quit and remove the app from Applications or Windows Installed apps. Uninstallation leaves storage and credentials intact. Back up files and verify recovery before deleting data, network state or the `com.stowfolder.home` credential.

## Development

Use the Go version in [go.mod](go.mod), a recent curl with AWS SigV4 support and Python 3 for notices. Run on a Mac with Xcode command line tools or a Windows x64 machine with Inno Setup 6.

```sh
go mod verify
go vet -tags ts_omit_logtail ./...
go test -tags ts_omit_logtail ./...
go build -tags ts_omit_logtail -trimpath .
```

Package macOS with `bash build/mac.sh 0.1.1`. The [workflow](.github/workflows/build.yml) contains the Windows packaging commands and tests a per-user install and uninstall. Publishing a GitHub release tagged `vX.Y.Z` builds both installers and uploads them with checksums.

STOW Home is available under the [MIT license](LICENSE). Dependencies retain their own licenses. Each installer includes their notices.
