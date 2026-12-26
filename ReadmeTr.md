# 🕵️‍♂️ AlafGadget

[🇬🇧 Click here for English documentation (README.md)](README.md)

> 🤖 **Bu proje, gururla ve onurla yapay zekâ kullanılarak geliştirilmiştir.** *(Evet, bu doküman da!)*
>
> 🎵 *Projeyi incelerken ünlü Türk sanatçı Orhan Gencebay'ın o ölümsüz parçasındaki sözleri unutmayalım: **"Hatasız kul olmaz, hatamla sev beni."*** *(Ve tabii ki hatasız kod da olmaz; AlafGadget tam da bu yüzden var!)*

**Modern kod tabanları ve yapay zekâ kodlama ajanları için yerel, deterministik güvenlik ve yapılandırma denetçisi.**

Yapay zekâ destekli yazılım geliştirme araçları, çalışan kod üretmeyi her zamankinden daha hızlı hale getirdi. **Ancak bir kodun derlenmesi ve çalışıyor olması; güvenli olduğu, doğru yapılandırıldığı veya canlı (production) ortama hazır olduğu anlamına gelmez.**

**AlafGadget** (`alafgadget`), tam olarak bu boşluğu kapatır. Proje dizininizde yerel olarak çalışır; kaynak kodunuzun tek bir baytını bile dışarıya yüklemeden deterministik statik güvenlik ve yapılandırma denetimleri gerçekleştirir. Hem geliştiriciler hem de yapay zekâ kodlama ajanları için net ve uygulanabilir raporlar üretir.

## ✨ Temel Prensipler

* **%100 Yerel ve Çevrimdışı:** Kaynak kodunuz asla bilgisayarınızdan dışarı çıkmaz. Buluta yükleme yok, üyelik yok, telemetri yok ve harici API çağrısı yok.
* **Deterministik Analiz:** Olasılıksal LLM tahminlerine değil; kesin kurallara, AST (Soyut Sözdizimi Ağacı) ayrıştırmasına ve yapısal konfigürasyon analizine dayanır. Aynı girdi her zaman birebir aynı çıktıyı üretir.
* **Salt Okunur (Read-Only) Güvenlik:** AlafGadget dosyalarınızı asla değiştirmez, silmez veya otomatik olarak yeniden yazmaz. Kontrol tamamen sizdedir.
* **İnsanlar ve AI Ajanları İçin Tasarlandı:** Geliştiriciler için modern bir TrueColor terminal arayüzü; yapay zekâ ajanları (Antigravity, Claude Code, Cursor, Windsurf) ve CI/CD süreçleri içinse standart çıkış kodlarına sahip saf `--format json` çıktısı sunar.
* **Tasarımdan Gelen Sır Maskeleme:** Tespit edilen anahtarlar, parolalar ve token'lar ikincil veri sızıntılarını önlemek amacıyla hem terminal hem de JSON çıktılarında otomatik olarak maskelenir (`[REDACTED]`).

## 🖥️ Terminal Önizlemesi

```text
   ▄▀█ █░░ ▄▀█ █▀▀ █▀▀ ▄▀█ █▀▄ █▀▀ █▀▀ ▀█▀
   █▀█ █▄▄ █▀█ █▀░ █▄█ █▀█ █▄▀ █▄█ ██▄ ░█░   v0.1.0 · local deterministic code inspector

╭─ Scan Context ───────────────────────────────────────────────────────────╮
│  Target     ./payment-service                                            │
│  Stacks     Go · Docker · Docker Compose                                 │
│  Scanned    142 files  ·  6 checks executed  ·  38ms                     │
╰──────────────────────────────────────────────────────────────────────────╯

  CRITICAL  0    │  HIGH  2    │  MEDIUM  1    │  LOW  0    │  UNKNOWN  0

  FAIL  HIGH  AG-SEC-002 · Potential exposed API key
  ├─ File      internal/config/settings.go:24:12
  ├─ Evidence  apiKey := "sk_live_[REDACTED]"
  ╰─ Detail    A known provider secret token pattern was detected in source code.

  FAIL  HIGH  AG-SQL-001 · Dynamic SQL query concatenation
  ├─ File      internal/user/repository.go:48:18
  ├─ Evidence  db.Query("SELECT * FROM users WHERE id = " + userID)
  ╰─ Detail    Unsanitized dynamic string construction in database/sql call.

╭─ Verdict: BLOCKED (Exit 1) ──────────────────────────────────────────────╮
│  2 high-severity findings require attention before commit or deploy.     │
╰──────────────────────────────────────────────────────────────────────────╯
```

## 🚀 Kurulum

### Kaynak Koddan Derleme (Go 1.23+)

```bash
git clone https://github.com/mtntasci/AlafGadget.git
cd AlafGadget
go build -o alafgadget ./cmd/alafgadget
```

Veya doğrudan `go install` ile kurulum:

```bash
go install github.com/mtntasci/AlafGadget/cmd/alafgadget@latest
```

### Çapraz Platform Desteği

AlafGadget ana işletim sistemleri için tek bir bağımsız çalıştırılabilir (binary) dosyaya derlenir:

* **Linux:** `amd64`, `arm64`
* **macOS:** `amd64`, `arm64` (Apple Silicon)
* **Windows:** `amd64`

## 🛠️ Kullanım

AlafGadget **iki çalışma modunu** destekler:

1. **Bağımsız İnteraktif Terminal Uygulaması (`alafgadget`):** Etkileşimli bir terminalde parametresiz çalıştırıldığında canlı `SYSTEM` & `PROJECT` kartları, geçmiş + `Tab` tamamlamalı `gadget >` komut çubuğu ve kaydırılabilir ekranıyla tam ekran Bubble Tea TUI uygulamasını açar.
2. **Headless CLI / AI Ajan Modu (`alafgadget scan ...`):** Argüman verildiğinde doğrudan tarama motorunu çalıştırır; saf `--format json` çıktısı ve `0 / 1 / 2` çıkış kodları üretir.

### İnteraktif Uygulama Komutları (`alafgadget`)

| Komut | Açıklama |
| :--- | :--- |
| `scan [yol]` | 6 güvenlik kontrolü + son 10 gün duyuruları + sistem özeti + performans raporu |
| `info` | Canlı sistem telemetrisi (OS, CPU, RAM, Disk, Sıcaklık) |
| `advisories` | Son 10 günün kritik/yüksek genel güvenlik duyuruları (çevrimdışında sessiz) |
| `help` | Komut rehberi ve klavye kısayolları (`↑/↓`, `Tab`, `PgUp/PgDn`, `Ctrl+L`, `Ctrl+C`) |
| `clear` | Çıktı geçmişini temizleyip ana dashboard'a döner |
| `exit` | Terminal uygulamasından temizce çıkar |

### Doğrudan CLI Komutları

```bash
# Bağımsız interaktif terminal uygulamasını başlat
alafgadget

# Mevcut proje dizinini tara
alafgadget scan .

# Belirli bir hedef dizini tara
alafgadget scan ./projem

# Saf JSON çıktısı üret (AI ajanları ve CI/CD için idealdir)
alafgadget scan . --format json

# Minimum önem derecesine göre çıktıyı filtrele (critical, high, medium, low, info)
alafgadget scan . --severity high

# Ek dizin veya dosya desenlerini tarama dışı bırak
alafgadget scan . --exclude testdata --exclude "*.gen.go"

# ANSI terminal renklerini kapat
alafgadget scan . --no-color

# Sürüm veya yardım bilgisini göster
alafgadget version
alafgadget help
```

> **Not:** Konumsal argümanlar ve bayraklar sıra bağımsızdır. Hem `alafgadget scan . --format json` hem de `alafgadget scan --format json .` aynı şekilde çalışır.

### CLI Parametreleri

| Parametre | Değerler / Varsayılan | Açıklama |
| :--- | :--- | :--- |
| `--format` | `text` (varsayılan), `json` | Çıktı formatı. `json` seçildiğinde logo, animasyon ve ANSI renk kodları kapatılır. |
| `--severity` | `critical`, `high`, `medium`, `low`, `info` (varsayılan) | Hem terminal hem de JSON çıktısındaki bulguları minimum seviyeye göre filtreler. |
| `--exclude` | Tekrarlanabilir metin / glob | Varsayılan hariç tutma listesine yeni yol veya desenler ekler. |
| `--no-color` | Mantıksal (`false`) | Renkli terminal çıktısını kapatır (`NO_COLOR=1` ortam değişkenini de destekler). |

Varsayılan olarak hariç tutulan dizinler: `.git/`, `node_modules/`, `vendor/`, `dist/`, `build/`, `coverage/`, `.next/`, `.cache/`, `tmp/`.

### Çıkış Kodları (Exit Codes)

| Çıkış Kodu | Anlamı |
| :--- | :--- |
| **`0`** | **Geçti (Passed):** Tarama tamamlandı ve hiçbir `CRITICAL` veya `HIGH` bulguya rastlanmadı. |
| **`1`** | **Engellendi (Blocked):** En az bir adet `CRITICAL` veya `HIGH` önem dereceli bulgu tespit edildi. |
| **`2`** | **Hata (Error):** Geçersiz CLI argümanı veya hedef proje kök dizinine erişilemedi. |

*(Tekil dosya okuma veya sözdizimi ayrıştırma hataları taramayı `exit 2` ile çökertmez; bunun yerine ilgili kontrol `UNKNOWN` olarak işaretlenir ve `errors` dizisinde raporlanır. Böylece kontrol edilemeyen hiçbir dosya sessizce güvenli sayılmaz.)*

## 🔍 Çekirdek Denetim Modülleri (MVP)

AlafGadget birbirinden tamamen bağımsız ve hata izoleli **6 çekirdek kontrol modülü** çalıştırır:

### 1. Gizli Bilgi Tespiti (`secrets`)

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-SEC-001` | `CRITICAL` | İfşa olmuş özel anahtar (private key) blokları (`RSA`, `EC`, `OPENSSH`, `DSA`, `PGP`). |
| `AG-SEC-002` | `HIGH` | Bilinen sağlayıcı API anahtarları ve token'ları (AWS, GitHub, Stripe, Slack, OpenAI, Anthropic vb.). |
| `AG-SEC-003` | `HIGH` | Bağlantı dizgileri (connection string) içine gömülü parolalar (`postgres://`, `mysql://`, `mongodb+srv://`, `smtp://`). |
| `AG-SEC-004` | `MEDIUM` | Kod içine sabit yazılmış (hardcoded) parola/sır atamaları (`os.Getenv`, `${VAR}` ve örnek değerler filtrelenir). |
| `AG-SEC-005` | `MEDIUM` | `.gitignore` ile hariç tutulmamış ve gerçek değerler içeren `.env` / `.env.production` dosyaları. |

### 2. SQL Injection Tespiti (`sql`)

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-SQL-001` | `HIGH` | **Go AST:** `database/sql` sorgu/çalıştırma metodları içinde doğrudan dinamik metin birleştirme (`+`) veya `fmt.Sprintf` kullanımı. |
| `AG-SQL-002` | `MEDIUM` | **Go AST:** SQL ifadeleri taşıyan değişkenlere çalışma zamanı değişkenlerinin dinamik olarak eklenmesi. |
| `AG-SQL-003` | `HIGH` | **Çoklu Dil Regex:** `.js`, `.ts`, `.py`, `.php` ve `.rb` dosyalarındaki SQL sorgularında doğrudan değişken interpolasyonu/birleştirmesi. |

### 3. Docker ve Compose Güvenliği (`docker`)

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-DOC-001` | `MEDIUM` | `FROM` satırında sabitlenmemiş imaj veya `:latest` etiketi kullanımı (`scratch` hariç). |
| `AG-DOC-002` | `MEDIUM` | Son derleme aşamasında (final stage) `USER` tanımlanmaması veya `root` / `0` kullanıcısıyla çalışılması. |
| `AG-DOC-003` | `HIGH` | Dockerfile `ENV` veya `ARG` talimatları içine sabit yazılmış gizli bilgiler. |
| `AG-DOC-004` | `LOW` | Hassas yönetim portlarının (`22`, `2375` vb.) dışa açılması. |
| `AG-DOC-005` | `CRITICAL` | `docker-compose` servislerinde `privileged: true` yetkisinin açılması. |
| `AG-DOC-006` | `HIGH` | Host ağ modu, `/var/run/docker.sock` bağlanması veya tehlikeli `cap_add` (`SYS_ADMIN`, `ALL`) kullanımı. |

### 4. Dosya İzinleri (`permissions`)

*(Unix/Linux/macOS sistemlerde çalıştırılır; POSIX izin bitlerinin geçerli olmadığı Windows ortamında yanlış pozitif üretmemek için güvenle atlanır.)*

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-PRM-001` | `CRITICAL` | Grup veya diğer kullanıcılara açık özel anahtar dosyaları (`*.pem`, `*.key`, `id_rsa`, `id_ed25519`). |
| `AG-PRM-002` | `HIGH` | Herkes tarafından okunabilir veya yazılabilir hassas yapılandırma dosyaları (`.env*`, `*secret*`, `*credentials*`). |
| `AG-PRM-003` | `HIGH` | Proje ağacında herkese yazma izni (`0002`) verilmiş dosyalar. |
| `AG-PRM-004` | `LOW` | Betik olmayan kaynak veya veri dosyalarında (`.go`, `.json`, `.yaml`, `.md`, `.sql`, `.env`) gereksiz çalıştırma izni. |

### 5. Yapılandırma Güvenliği (`configuration`)

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-CFG-001` | `HIGH` | TLS sertifika doğrulamasının kapatılması (`InsecureSkipVerify: true`, `NODE_TLS_REJECT_UNAUTHORIZED=0`, `verify=False`, `sslmode=disable`). |
| `AG-CFG-002` | `MEDIUM` | Hata ayıklama (debug) modunun veya detaylı yığın izi (stack trace) ifşasının açık bırakılması (`DEBUG=true`, `APP_DEBUG=true`). |
| `AG-CFG-003` | `MEDIUM` | Kimlik bilgileriyle birlikte kullanılan aşırı izin verici (`*`) CORS politikaları. |
| `AG-CFG-004` | `HIGH` | Yapılandırma dosyalarında unutulmuş varsayılan kullanıcı/şifre bilgileri (`admin:admin`, `root:root`, `postgres:postgres`). |

### 6. Bağımlılık Yapılandırması (`dependencies`)

*(Çevrimdışı manifest yapılandırma denetimi — MVP sürümünde harici CVE ağ sorgusu yapılmaz.)*

| Kural Kodu | Seviye | Açıklama |
| :--- | :--- | :--- |
| `AG-DEP-001` | `MEDIUM` | `go.mod` içerisinde unutulmuş yerel dosya yolu (`../`, `./`) gösteren `replace` tanımları. |
| `AG-DEP-002` | `HIGH` | `package.json` içerisinde joker (`*`, `latest`) veya güvensiz (`http://`, `git://`) bağımlılık tanımları. |
| `AG-DEP-003` | `LOW` | `requirements.txt` veya `pyproject.toml` içinde sürümü sabitlenmemiş paketler. |
| `AG-DEP-004` | `LOW` | Eksik kilit dosyası (`go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`). |

## 🤖 Yapay Zekâ Kodlama Ajanlarıyla Entegrasyon

AlafGadget; **Antigravity (`agy`)**, **Claude Code**, **Cursor**, **Windsurf** ve **GitHub Copilot** gibi yapay zekâ kodlama asistanları için bağımsız bir doğrulama kapısı olarak tasarlanmıştır.

Projenizdeki `AGENTS.md` (veya `.cursorrules` / `CLAUDE.md`) dosyasına aşağıdaki kuralları ekleyebilirsiniz:

```markdown
## AlafGadget Doğrulama Kapısı

Git commit oluşturmadan veya değişiklikleri push etmeden önce:

1. `alafgadget scan . --format json` komutunu çalıştır.
2. `status`, `summary`, `findings` ve `errors` alanlarını incele.
3. En az bir `CRITICAL` veya `HIGH` bulgu varsa (Çıkış Kodu `1`), işlemi DERHAL DURDUR.
4. Bulguları kullanıcıya açıkça raporla ve nasıl ilerlenmesi gerektiğini sor.
5. `UNKNOWN` durumundaki kontrolleri veya `errors` kayıtlarını asla temiz sonuç olarak kabul etme.
6. Kullanıcının açık onayı olmadan bulguları susturmak amacıyla dosyaları değiştirme.
```

## 📄 JSON Çıktı Şeması

```json
{
  "tool": "alafgadget",
  "version": "0.1.0",
  "project": "payment-service",
  "status": "FAIL",
  "min_severity": "info",
  "duration_ms": 38,
  "summary": {
    "files_scanned": 142,
    "checks_executed": 6,
    "checks_passed": 4,
    "checks_failed": 2,
    "checks_unknown": 0,
    "critical": 0,
    "high": 2,
    "medium": 0,
    "low": 0,
    "info": 0,
    "total_findings": 2,
    "filtered_out": 0,
    "error_count": 0
  },
  "checks": [
    { "id": "secrets", "status": "FAIL" },
    { "id": "sql", "status": "FAIL" },
    { "id": "docker", "status": "PASS" },
    { "id": "permissions", "status": "PASS" },
    { "id": "configuration", "status": "PASS" },
    { "id": "dependencies", "status": "PASS" }
  ],
  "findings": [
    {
      "check_id": "secrets",
      "rule_id": "AG-SEC-002",
      "severity": "high",
      "file": "internal/config/settings.go",
      "line": 24,
      "column": 12,
      "title": "Potential exposed API key",
      "description": "A known API key token pattern was detected in source code.",
      "evidence": "apiKey := \"sk_live_[REDACTED]\""
    }
  ],
  "errors": []
}
```

## 🏗️ Mimari ve Katkıda Bulunma

AlafGadget, sıkı bağımlılık disiplinine sahip temiz bir modüler monolit mimarisi izler (öncelik Go standart kütüphanesindedir; yalnızca YAML/TOML/`go.mod` ayrıştırma ve Lipgloss terminal arayüzü için rüştünü kanıtlamış minimal paketler kullanılır):

```text
cmd/alafgadget/     # Minimal CLI giriş noktası
internal/
  ├── app/          # Uçtan uca çalışma akışı ve çıkış kodu yönetimi
  ├── cli/          # Konum bağımsız argüman ayrıştırıcı sarmalayıcı
  ├── ui/           # Lipgloss TrueColor logo, tema ve TTY durum göstergesi
  ├── scanner/      # Akış tabanlı dosya okuyucu, binary tespiti ve symlink koruması
  ├── project/      # Çoklu teknoloji yığını tespiti
  ├── engine/       # Kontrol kayıt sistemi, panik izolasyonu ve deterministik sıralama
  ├── checks/       # Bağımsız kontrol modülleri ve merkezi maskeleme (redaction)
  └── report/       # Önem derecesi filtreleme, görsel terminal ve JSON raporlayıcıları
testdata/           # İzole pozitif, negatif ve sınır durumu (edge-case) test verileri
```

### Kalite Kontrollerini Çalıştırma

Her kontrol modülü; pozitif, negatif, maskeleme, determinizm ve hata yönetimi senaryolarını kapsayan Test Odaklı Geliştirme (TDD) testlerine sahip olmalıdır:

```bash
gofmt -l .
go vet ./...
go test -race ./...
./alafgadget scan . --exclude testdata
```

## 🗺️ Yol Haritası

* [x] Deterministik yerel denetim motoru ve 6 çekirdek güvenlik kontrolü (`v0.1.0`)
* [ ] İsteğe bağlı Git `pre-commit` / `pre-push` kancası (hook) kurucusu
* [ ] Değişiklik odaklı hızlı tarama (`--changed` ile Git çalışma ağacı analizi)
* [ ] Davranışsal Test Eksikliği Analizi katmanı (test edilmemiş kritik modül senaryolarının tespiti)

## 📜 Lisans

[MIT Lisansı](LICENSE) altında yayımlanmıştır.