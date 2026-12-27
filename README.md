# Türkiye geosite listesi

Xray kuralı `ext:geosite_TR.dat:tr` için derlenen dosya, V2Fly kategorilerini ve bu depodaki TR listesini içerir. Sunucuda dosya adını `geosite_TR.dat` olarak ayarlayın.

## Derleme

`tr-domains.txt` dosyasını düzenleyip ana dala gönderin. GitHub Actions değişikliklerde ve cuma günleri 20.12 UTC’de derler. Elle başlatmak için Actions sekmesini kullanın. Yerelde Git ve güncel Go ile `bash scripts/build.sh` çalıştırın.

Derleyici aynı kuralları birleştirir. Doğrulayıcı çıktıdaki TR kategorisini protobuf olarak okur, benzersiz kuralları kaynakla karşılaştırır ve düzenli ifadeleri derler. Benzersiz kural sayısı iş günlüğündedir. Hata olursa yeni çıktı yayımlanmaz. Eski Python tarifi yalnızca tarihçe amacıyla `build.yml.legacy.txt` dosyasında durur.

## İndirme ve doğrulama

```bash
set -e
url=https://raw.githubusercontent.com/tarihcituranx/deneme/main
curl -fsSLO "$url/geosite.dat"
curl -fsSLO "$url/geosite.dat.sha256"
sha256sum -c geosite.dat.sha256
```
