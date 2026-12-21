<p align="center"><img src="docs/img/logo.png" alt="Aktar" width="360"></p>

# Aktar

**Telefon ile bilgisayar arasında Wi-Fi üzerinden dosya aktar. Uygulama yok, bulut yok, orijinal kalite.**

*Aktar*, Türkçede "aktarmak" fiilinden gelir ve taşımak, iletmek anlamlarına gelir; bir şeyin bir yerden başka bir yere geçirilmesi, gönderilmesi olarak kullanılır. English: [README.md](README.md) · *Gönder gelsin.*

Bilgisayarda küçük bir programı çalıştır, telefonla QR kodu okut; fotoğraf, video ve dosyaları iki yönde, kalite kaybı olmadan aktar. Telefona hiçbir şey kurulmaz, hiçbir veri yerel ağdan dışarı çıkmaz.

<p align="center"><img src="docs/img/tr-pc-pair.png" alt="Bilgisayardaki Aktar ekranı ve eşleştirme QR kodu" width="820"></p>

## İndir (hazır, kurulum yok)

Yeşil "Code › Download ZIP" düğmesini **kullanma**: o yalnızca kaynak kodu içerir. Bunun yerine sistemine uygun hazır programı indir:

| Sistem | İndir |
|---|---|
| **Windows** (çoğu bilgisayar) | [**aktar-windows.zip**](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-windows.zip) |
| Windows ARM | [aktar-windows-arm64.zip](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-windows-arm64.zip) |
| **Mac**, Apple çipli (M1, M2, M3 …) | [aktar-mac-apple-silicon.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-mac-apple-silicon.tar.gz) |
| Mac, Intel çipli | [aktar-mac-intel.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-mac-intel.tar.gz) |
| Linux (64 bit) | [aktar-linux.tar.gz](https://github.com/ozguryetkin/aktar/releases/latest/download/aktar-linux.tar.gz) |

Tüm sürümler ve sağlama toplamları: [Sürümler](https://github.com/ozguryetkin/aktar/releases). Windows’ta: zip’i ayıkla, `aktar.exe`’ye çift tıkla.

## Özellikler

- **Orijinal kalite**: dosyalar yeniden sıkıştırılmaz, küçültülmez.
- **Telefona uygulama yok**: telefon tarayıcısı yeter (Android ve iPhone/iPad).
- **Özel**: trafik Wi-Fi’ında kalır ve TLS ile şifrelenir. Eşleşme, 15 dakika geçerli, tek kullanımlık QR ile yapılır.
- **Büyük dosyalar sorun değil**: parçalı, kaldığı yerden devam eden yükleme.
- **Windows, macOS ve Linux**: kurulum gerektirmeyen tek küçük dosya.
- **Sessiz çalışır**: Windows’ta siyah pencere açılmaz; tarayıcı sekmesini kapatınca kendiliğinden kapanır.
- **17 dil**: önce Türkçe ve Türk dilleri (Türkçe, Azerbaycanca, Kazakça, Özbekçe, Türkmence, Kırgızca), sonra İspanyolca, İngilizce, Almanca, Fransızca, İtalyanca, Rusça, Ukraynaca, Lehçe, Estonca, Japonca, Çince. Dil otomatik seçilir; küre düğmesinden değişir.

## Hızlı başlangıç

1. Sistemine uygun dosyayı **indir** (yukarıya bak) ve çalıştır. Windows’ta zip’i ayıklayıp `aktar.exe`’ye çift tıkla. Tarayıcında QR kodlu Aktar sayfası açılır.
2. Telefonunun kamerasıyla QR kodu **okut** (telefon aynı Wi-Fi’da olmalı).
3. **Sertifikaya bir kez güven.** Aktar kendi güvenlik sertifikasını ürettiği için telefon ilk seferde uyarı verir ([Telefon uyarısı](#telefon-uyarısı)). Bağlantı yine şifrelidir.
4. **Aktar.** Bilgisayardaki sayfa "Telefon bağlı" der.

<p align="center"><img src="docs/img/tr-pc-connected.png" alt="Telefon bağlandıktan sonra bilgisayardaki Aktar ekranı" width="820"></p>

### Telefondan bilgisayara

Telefonda **Dosya, foto veya video seç**’e dokun. Dosyalar kullanıcı klasöründeki `Aktar/Gelenler` klasörüne düşer; bilgisayar sayfasındaki **Klasörü aç** düğmesi onu açar.

<p align="center"><img src="docs/media/aktar-demo-tr-phone-to-pc.gif" alt="Telefondan bilgisayara demo" width="820"></p>

<p align="center"><img src="docs/img/tr-phone-send.png" alt="Telefonda Aktar, Gönder sekmesi" width="300"></p>

### Bilgisayardan telefona

Dosyaları bilgisayar sayfasına sürükle (ya da yapıştır, ya da **Dosya seç**). Telefonda **Al** sekmesini aç, **İndir**’e dokun (fotoğraf ve videoları galeriye eklemek için **Kaydet**).

<p align="center"><img src="docs/media/aktar-demo-tr-pc-to-phone.gif" alt="Bilgisayardan telefona demo" width="820"></p>

<p align="center"><img src="docs/img/tr-phone-receive.png" alt="Telefonda Aktar, Al sekmesi" width="300"></p>

Bitirmek için tarayıcı sekmesini kapatman yeter. Aktar birkaç saniye bekler (sayfayı yenilersen kapanmasın diye), aktarım sürmüyorsa kendiliğinden kapanır. Açık kalmasını istersen `-keep` kullan.

## iPhone ve iPad

Evet, iPhone ve iPad ile de aynı şekilde çalışır; Safari yeterli, bilgisayar Windows, Mac ya da Linux olabilir. Telefona bir şey kurulmaz. iPhone için iki not:

- **Orijinal fotoğraflar:** iOS fotoğraf seçici HEIC’i bazen JPEG’e çevirir. Orijinal kalsın diye *Ayarlar › Fotoğraflar › Mac’e veya PC’ye aktar › Orijinalleri koru* seçili olsun. **Dosyalar** uygulamasından seçilenler her zaman olduğu gibi gider.
- **Fotoğraflara kaydetme:** **Kaydet** düğmesini kullan (paylaşım menüsü açılır, *Görüntüyü Kaydet / Videoyu Kaydet*). **İndir** dosyayı Dosyalar uygulamasına kaydeder.

## Telefon uyarısı

Aktar kendi sertifikasını ürettiği için telefon tarayıcısı ilk bağlanışta "bağlantı gizli değil" der. Bu beklenen bir durumdur.

| Telefon | Dokunacakların |
|---|---|
| iPhone / iPad (Safari) | *Ayrıntıları Göster* › *bu web sitesini ziyaret et* › *Web Sitesini Ziyaret Et* |
| Android (Chrome) | *Gelişmiş* › *… sitesine ilerle (güvenli değil)* |

## macOS: "Apple doğrulayamadı"

İlk açılışta macOS **"aktar" Açılmadı: Apple, "aktar" öğesinin Mac'inize zarar verebilecek bir kötü amaçlı yazılım içermediğini doğrulayamadı** der. Aktar açık kaynaktır ama yıllık 99 dolarlık Apple Developer sertifikasıyla imzalı değildir; macOS imzasız her programda bu uyarıyı gösterir. Dosyada bir sorun olduğu anlamına gelmez. Şunlardan birini yap:

**En kolayı: `Aktar-Mac.command` dosyasına çift tıkla** (v1.0.2 ve sonrası sürümlerde klasörün içinde). macOS sorarsa *Aç*'ı seç.

**Terminal (her sürümde çalışır):**
1. **Terminal** uygulamasını aç (`⌘ Boşluk`, *Terminal* yaz, Return).
2. `cd ` yaz (sonunda boşluk olsun), Finder'dan ayıkladığın Aktar klasörünü Terminal penceresine sürükle ve Return'e bas.
3. Şu iki satırı çalıştır:

```bash
xattr -cr .
./aktar
```

**Ya da Sistem Ayarları'ndan:** `aktar`'ı bir kez açmayı dene, sonra *Sistem Ayarları › Gizlilik ve Güvenlik* bölümünde aşağı in, *Güvenlik* altında "aktar" yanındaki **Yine de Aç** düğmesine bas ve parolanla onayla.

İlk seferden sonra normal açılır. Tarayıcıda QR kodlu sayfa görünür.

## İlk çalıştırma

- **Windows:** Güvenlik Duvarı sorarsa **Özel ağlar** için izin ver. SmartScreen imzasız uygulama uyarısı verebilir: *Ek bilgi › Yine de çalıştır*.
- **macOS:** "Gelen bağlantılara izin ver" sorusuna izin ver. macOS ilk açılışı engeller, bkz. [macOS: "Apple doğrulayamadı"](#macos-apple-doğrulayamadı).
- **Bağlanamıyor mu?** İkisinin de aynı Wi-Fi’da olduğundan emin ol ("istemci yalıtımı" olan misafir ağı olmasın). Bilgisayar sayfasındaki *Telefon bağlanamıyor mu?* bölümünde başka ağ adresleri de var.

## Seçenekler

`-dir <klasör>` ana klasör · `-port 8443` · `-no-browser` (açık kalır) · `-keep` (sekme kapanınca kapanma) · `-http` (şifresiz, önerilmez)

Windows’ta programın konsol penceresi yoktur; çıktısını görmek istersen bir terminalden başlat.

## Güvenlik

- QR’daki anahtar tek kullanımlıktır ve 15 dakika geçerlidir; her eşleşmeden sonra yenisi üretilir.
- Kontrol sayfasını yalnızca bu bilgisayar açabilir; eşleşen telefonlar yalnızca dosya gönderebilir ve senin hazırladıklarını alabilir. **Bağlantıları kes** tüm oturumları düşürür.
- Dosya adları temizlenir; ana klasör dışına yazılamaz.

Güvenlik açığı bildirmek için [SECURITY.md](SECURITY.md).

## Derleme

Go 1.22 veya üstü.

```bash
go build        # bulunduğun platform
./build.sh      # tüm platformlar, dist/ içine
```

`v1.0.0` gibi bir etiket gönderildiğinde GitHub Actions tüm platformları derler ve sürüm yayınlar.

## Çeviriler

Çeviriler yapay zekâ destekli ilk taslaklardır; düzeltmeler çok değerlidir. Bir metni düzeltmek için `web/i18n/<kod>.json` dosyasını düzenle. Yeni dil eklemek için `web/i18n/en.json`’u `web/i18n/<kod>.json` olarak kopyala, değerleri çevir (`{yer tutucuları}` ve HTML etiketlerini koru), `web/index.html` içindeki `LANGS` listesine bir satır ekle ve `python3 scripts/check-i18n.py` çalıştır.

## Yapay zekâ ile geliştirildi

Aktar, **Özgür Yetkin** tarafından bir yapay zekâ asistanıyla ([Anthropic'in Claude'u](https://claude.ai/code), Claude Code üzerinden) birlikte tasarlanıp geliştirildi. Kod, arayüz ve çeviriler yapay zekâ desteğiyle yazıldı; geliştirici işi yönlendirdi, test etti ve sorumluluğunu taşıyor. Bir Windows bilgisayar ve Android telefonla elle denendi. macOS ve iPhone daha az test edildi, geri bildirimler çok değerli. İngilizce dışındaki 16 çeviri, anadil konuşuru tarafından henüz gözden geçirilmemiş yapay zekâ taslaklarıdır.

## Geliştirici

**Özgür Yetkin** tarafından geliştirildi.

## Lisans

[MIT](LICENSE) © 2026 Özgür Yetkin
