<p align="center"><img src="docs/img/logo.png" alt="Aktar" width="360"></p>

# Aktar

**Send files between your phone and computer over Wi-Fi. No app, no cloud, original quality.**

*Aktar* comes from the Turkish verb "aktarmak", which means to carry or convey: to pass or send something from one place to another. Türkçe: [README.tr.md](README.tr.md) · *Gönder gelsin.*

Run one small program on your computer, scan the QR code with your phone, and move photos, videos and files in both directions at full quality. Nothing is installed on the phone and nothing leaves your local network.

<p align="center"><img src="docs/img/en-pc-pair.png" alt="Aktar on the computer, showing the pairing QR code" width="820"></p>

## Download (ready to use, nothing to install)

Do **not** use the green "Code › Download ZIP" button: that only contains the source code. Download the ready-made program for your system instead:

| System | Download |
|---|---|
| **Windows** (most PCs) | [**aktar-windows.zip**](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-windows.zip) |
| Windows on ARM | [aktar-windows-arm64.zip](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-windows-arm64.zip) |
| **Mac** with Apple chip (M1, M2, M3 …) | [aktar-mac-apple-silicon.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-mac-apple-silicon.tar.gz) |
| Mac with Intel chip | [aktar-mac-intel.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-mac-intel.tar.gz) |
| Linux (64-bit) | [aktar-linux.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-linux.tar.gz) |

All versions and checksums: [Releases](https://github.com/ozguryetkin/aktar/releases). On Windows: unzip, then double-click `aktar.exe`.

## Features

- **Original quality**: files are never re-compressed or resized.
- **No phone app**: the phone uses its browser (Android and iPhone/iPad).
- **Private**: traffic stays on your Wi-Fi and is encrypted with TLS. Pairing uses a single-use QR code that expires after 15 minutes.
- **Big files are fine**: chunked, resumable uploads; downloads support ranges.
- **Windows, macOS and Linux**: a single small binary, nothing to install.
- **Runs quietly**: no console window on Windows; it closes itself when you close its browser tab.
- **17 languages**: Turkish and other Turkic languages first (Turkish, Azerbaijani, Kazakh, Uzbek, Turkmen, Kyrgyz), then Spanish, English, German, French, Italian, Russian, Ukrainian, Polish, Estonian, Japanese, Chinese. Detected automatically; change it with the globe button.

## Quick start

1. **Download** the file for your system (see above) and run it. On Windows, unzip and double-click `aktar.exe`. Your browser opens the Aktar page with a QR code.
2. **Scan** the QR code with your phone's camera (the phone must be on the same Wi-Fi).
3. **Trust the certificate once.** Aktar creates its own security certificate, so the phone shows a warning the first time (see [Phone warning](#phone-warning)). The connection is still encrypted.
4. **Transfer.** The computer page now says the phone is connected.

<p align="center"><img src="docs/img/en-pc-connected.png" alt="Aktar on the computer after the phone connected" width="820"></p>

### Phone → computer

On the phone, tap **Choose files, photos or videos**. Files arrive in the `Aktar/Gelenler` folder in your home directory ("Received"); the **Open folder** button on the computer page opens it.

<p align="center"><img src="docs/media/aktar-demo-en-phone-to-pc.gif" alt="Phone to computer demo" width="820"></p>

<p align="center"><img src="docs/img/en-phone-send.png" alt="Aktar on the phone, Send tab" width="300"></p>

### Computer → phone

Drag files onto the computer page (or paste them, or press **Choose files**). On the phone open the **Receive** tab and tap **Download** (or **Save** to put photos and videos into the gallery).

<p align="center"><img src="docs/media/aktar-demo-en-pc-to-phone.gif" alt="Computer to phone demo" width="820"></p>

<p align="center"><img src="docs/img/en-phone-receive.png" alt="Aktar on the phone, Receive tab" width="300"></p>

To stop, just close the browser tab. Aktar waits a few seconds (so a page reload does not stop it), makes sure no transfer is running, and then quits by itself. Use `-keep` if you want it to keep running.

## iPhone and iPad

Yes, it works with iPhone and iPad exactly the same way, from Safari, with a Windows PC, a Mac or Linux. Nothing is installed on the phone. Two iPhone-specific notes:

- **Original photos:** the iOS photo picker can convert HEIC photos to JPEG. To keep originals, turn on *Settings › Photos › Transfer to Mac or PC › Keep Originals*. Files chosen from the **Files** app are always sent untouched.
- **Saving to Photos:** use the **Save** button (opens the share sheet, then *Save Image / Save Video*). **Download** saves the file into the Files app.

## Phone warning

Because Aktar generates its own certificate, the phone's browser says the connection is not private the first time. This is expected.

| Phone | What to tap |
|---|---|
| iPhone / iPad (Safari) | *Show Details* › *visit this website* › *Visit Website* |
| Android (Chrome) | *Advanced* › *Proceed to … (unsafe)* |

## macOS: "Apple could not verify…"

On the first launch macOS says **"aktar" Not Opened: Apple could not verify "aktar" is free of malware**. Aktar is open source but not signed with a paid Apple Developer certificate (US$99 a year), so macOS shows this for every unsigned program. It does not mean something is wrong with the file. Pick one of these:

**Easiest: double-click `Aktar-Mac.command`** (included in the folder from release v1.0.2 or newer). If macOS asks, choose *Open*.

**Terminal (works for every version):**
1. Open the **Terminal** app (press `⌘ Space`, type *Terminal*, press Return).
2. Type `cd ` (with a space), drag the extracted Aktar folder from Finder into the Terminal window, and press Return.
3. Run these two lines:

```bash
xattr -cr .
./aktar
```

**Or via System Settings:** try to open `aktar` once, then go to *System Settings › Privacy & Security*, scroll down to *Security*, click **Open Anyway** next to "aktar" and confirm with your password.

After the first time, it opens normally. A browser page with the QR code appears.

## First run

- **Windows:** if the firewall asks, allow access on **Private networks**. SmartScreen may warn about an unsigned app: *More info › Run anyway*.
- **macOS:** allow incoming connections when asked. macOS will block the first launch, see [macOS: "Apple could not verify…"](#macos-apple-could-not-verify).
- **Can't connect?** Make sure both devices are on the same Wi-Fi (not a guest network with "client isolation"). The computer page has a *Phone can't connect?* section with alternative network addresses.

## Options

`-dir <folder>` data folder · `-port 8443` · `-no-browser` (and keep running) · `-keep` (do not quit when the tab closes) · `-http` (no TLS, not recommended)

On Windows the program has no console window; start it from a terminal if you want to see its output.

## Security

- The QR token is single-use and valid for 15 minutes; a new one is issued after each pairing.
- Only the local computer can open the control page; paired phones can only send files and fetch what you made available. **Disconnect all** revokes every session.
- Filenames are sanitized, so nothing can be written outside the data folder.

See [SECURITY.md](SECURITY.md) to report a vulnerability.

## Build

Go 1.22 or newer.

```bash
go build        # current platform
./build.sh      # all platforms into dist/
```

Pushing a tag such as `v1.0.0` builds every platform with GitHub Actions and publishes a release.

## Translations

Translations are AI-assisted first drafts and corrections are very welcome. To fix a string, edit `web/i18n/<code>.json`. To add a language, copy `web/i18n/en.json` to `web/i18n/<code>.json`, translate the values (keep `{placeholders}` and HTML tags), add one line to the `LANGS` list in `web/index.html`, and run `python3 scripts/check-i18n.py`.

## Built with AI

Aktar was designed and built by **Özgür Yetkin** together with an AI assistant ([Claude](https://claude.ai/code) by Anthropic, used through Claude Code). The code, the interface and the translations were written with AI assistance; the author directed the work, tested it and is responsible for it. It has been tested by hand on a Windows PC with an Android phone. macOS and iPhone are less tested, so reports are very welcome. The 16 non-English translations are AI-written first drafts that no native speaker has reviewed yet.

## Author

Created by **Özgür Yetkin**.

## License

[MIT](LICENSE) © 2026 Özgür Yetkin
