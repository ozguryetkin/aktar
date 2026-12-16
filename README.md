# Aktar

**Send files between your phone and computer over Wi-Fi. No app, no cloud, original quality.**

*Aktar* is Turkish for "transfer it" (pronounced **AK-tar**). Türkçe: [README.tr.md](README.tr.md) · *Gönder gelsin.*

Run one small program on your computer, scan the QR code with your phone, and move photos, videos and files in both directions at full quality. Nothing is installed on the phone and nothing leaves your local network.

## Features

- **Original quality**: files are never re-compressed or resized.
- **No phone app**: the phone uses its browser (Android and iPhone).
- **Private**: traffic stays on your Wi-Fi and is encrypted with TLS. Pairing uses a single-use QR code that expires after 15 minutes.
- **Big files are fine**: chunked, resumable uploads; downloads support ranges.
- **Windows, macOS and Linux**: a single static binary.
- **17 languages**: Turkish and other Turkic languages first (Turkish, Azerbaijani, Kazakh, Uzbek, Turkmen, Kyrgyz), then Spanish, English, German, French, Italian, Russian, Ukrainian, Polish, Estonian, Japanese, Chinese. The language is detected automatically and can be changed from the globe button.

## Usage

1. Run the program (`aktar-windows.exe`, `aktar-mac-apple-silicon`, `aktar-mac-intel` or `aktar-linux`). A page opens in your browser with a QR code.
2. Scan the QR code with your phone camera (same Wi-Fi).
3. The first time, the phone warns that the connection is not trusted because Aktar creates its own certificate. Tap *Advanced › Continue*. The connection is still encrypted.
4. On the phone choose files to send. They land in `~/Aktar/Gelenler` ("received"). Drag files onto the computer page to make them available on the phone.

### First run

- **Windows:** if the firewall asks, allow access on *Private networks*. SmartScreen may warn about an unsigned app: *More info › Run anyway*.
- **macOS:** allow incoming connections when asked. If Gatekeeper blocks the binary: `chmod +x aktar-mac-*` and `xattr -d com.apple.quarantine aktar-mac-*`.
- **iPhone, original photos:** enable *Settings › Photos › Transfer to Mac or PC › Keep Originals*, otherwise the photo picker may convert HEIC to JPEG.

### Options

`-dir <folder>` data folder · `-port 8443` · `-no-browser` · `-http` (no TLS, not recommended)

## Security

- The QR token is single-use and valid for 15 minutes; a new one is issued after each pairing.
- Only the local computer can open the control page; paired phones can only send files and fetch what you made available. "Disconnect all" revokes every session.
- Filenames are sanitized, so nothing can be written outside the data folder.

See [SECURITY.md](SECURITY.md) to report a vulnerability.

## Build

Go 1.22 or newer.

```bash
go build        # current platform
./build.sh      # all platforms into dist/
```

## Translations

Translations are AI-assisted first drafts and corrections are very welcome. To fix a string, edit `web/i18n/<code>.json`. To add a language, copy `web/i18n/en.json` to `web/i18n/<code>.json`, translate the values (keep `{placeholders}` and HTML tags), and add one line to the `LANGS` list in `web/index.html`.

## License

License to be added by the maintainer.
