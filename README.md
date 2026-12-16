# Aktar

Bilgisayar ↔ telefon arasında, **kalite kaybı olmadan**, yerel ağda dosya/foto/video aktarımı.
Telefona uygulama kurulmaz; QR kodu okutmak yeter. Hiçbir veri internete çıkmaz.

## Kullanım
1. Bilgisayarında programı çalıştır (Windows: `aktar-windows.exe`, Mac: `aktar-mac-apple-silicon` veya `aktar-mac-intel`).
2. Tarayıcıda açılan ekranda QR kod görünür. Telefonun kamerasıyla okut (aynı Wi-Fi).
3. Telefon ilk seferde "güvenli değil" uyarısı verir → *Gelişmiş › Devam et*. (Sertifikayı program üretir; bağlantı şifrelidir.)
4. Telefondan **Dosya / foto / video seç** → bilgisayarda `~/Aktar/Gelenler` klasörüne düşer.
   Bilgisayardan dosya sürükle → telefonda "Bilgisayardan gelenler" listesinden indirilir.

## İlk çalıştırmada
- **Windows:** Güvenlik Duvarı sorarsa *Özel ağlar* için **İzin ver**'i seç.
- **Mac:** "Gelen bağlantılara izin ver" sorusuna **İzin ver** de. İlk açılışta "doğrulanamadı" derse
  Terminalden: `chmod +x aktar-mac-*` ve `xattr -d com.apple.quarantine aktar-mac-*`.

## Seçenekler
`-dir <klasör>` ana klasör · `-port 8443` · `-no-browser` · `-http` (uyarısız ama şifresiz; önerilmez)

## Güvenlik
- QR'daki anahtar tek kullanımlık ve 15 dk geçerli; okutulunca yenisi üretilir.
- Trafik TLS ile şifrelenir. Bu bilgisayar dışındaki cihazlar yalnızca eşleşince erişir.
- Dosya adları temizlenir (klasör dışına yazma engelli). "Bağlantıları kes" tüm oturumları düşürür.

## Derleme
`go build` yeterli (Go 1.22+). Tüm platformlar için: `./build.sh`.
