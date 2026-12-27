# 🕵️‍♂️ AlafGadget

[![License: MIT](https://img.shields.io/badge/License-MIT-7B61FF.svg?style=flat-square)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.23+-00ADD8.svg?style=flat-square&logo=go)](https://go.dev/)
[![Mod: %100 Yerel](https://img.shields.io/badge/Mod-%25100_Yerel-00E5FF.svg?style=flat-square)](https://gadget.alafforge.com)
[![Web Sitesi](https://img.shields.io/badge/Web-gadget.alafforge.com-111520.svg?style=flat-square)](https://gadget.alafforge.com)
[![EN](https://flagcdn.com/24x18/gb.png)](README.md)
[![TR](https://flagcdn.com/24x18/tr.png)](ReadmeTr.md)

> 🤖 **Bu proje, yapay zekâ kullanılarak geliştirilmiştir.** *(Evet, bu doküman da!)*
>
> 🎵 *Usta sanatçımız Orhan Gencebay'ın meşhur eserinde söylediği gibi: **"Hatasız kul olmaz, hatamla sev beni."** Ne insan ne de yapay zekâ hatasız kod yazabilir. AlafGadget tam da bu nedenle var.*

## Projelerinizdeki Güvenlik Risklerini Önceden Tespit Edin

**AlafGadget**, kodunuzu commit etmeden veya yayına almadan önce projelerinizi güvenlik risklerine ve yapılandırma hatalarına karşı kontrol eder. Tamamen kendi bilgisayarınızda çalışır; bir sunucuya bağlanmaz, yapay zekâ servisi kullanmaz ve **kaynak kodlarınızı hiçbir yere göndermez.**

AlafGadget'ı iki farklı şekilde kullanabilirsiniz:
1. **Bağımsız Terminal Uygulaması (`alafgadget`):** Sistem durumunu, proje özetini, güvenlik taramalarını ve güncel güvenlik duyurularını gösteren kendi interaktif ekranını (`gadget >`) açar.
2. **Doğrudan Komut Satırı (`alafgadget scan .`):** Ekran açmadan doğrudan tarama yapar; otomasyonlar, CI/CD süreçleri ve AI kodlama ajanları için idealdir.

---

## ✨ Neden AlafGadget?

* **%100 Yerel ve Çevrimdışı Çalışır:** Buluta kod yükleme, üyelik veya kullanım takibi (telemetri) yoktur. Bütün kontroller doğrudan bilgisayarınızda çalışır.
* **Yapay Zekâ Tahmini Yok:** Tahminlere değil, net kurallara ve kod analizine dayanır. Aynı kodda her zaman aynı sonucu verir.
* **Salt Okunur ve Güvenli:** Dosyalarınızı asla değiştirmez, silmez veya kendi kendine düzeltmeye çalışmaz. Son karar her zaman sizdedir.
* **Otomatik Gizli Bilgi Maskeleme:** Dosyalarda tespit edilen parola, anahtar ve token'lar raporlarda otomatik olarak `[REDACTED]` ile gizlenir.
* **Geliştiriciler ve AI Ajanları İçin Uygun:** İnsanlar için şık bir terminal uygulaması, AI kodlama araçları (Antigravity, Claude Code, Cursor, Windsurf) içinse temiz `--format json` çıktısı ve standart çıkış kodları sunar.

---

## 🖥️ İki Farklı Kullanım Biçimi

### 1. İnteraktif Terminal Uygulaması

Hiçbir parametre vermeden `alafgadget` yazdığınızda uygulamanın kendi çalışma ekranı açılır:

```text
╔══════════════════════════════════════════════════════════════════════════╗
║                               ALAFGADGET                                 ║
║             v0.1.0 · Tek Go Dosyası · Çevrimdışı Çalışır                 ║
╚══════════════════════════════════════════════════════════════════════════╝

╭─ SYSTEM ─────────────────────────╮  ╭─ PROJECT ──────────────────────────╮
│  OS        Ubuntu 24.04          │  │  DIRECTORY  /home/user/my-api      │
│  ARCH      amd64                 │  │  STACKS     Go · Docker · Compose  │
│  CPU       12%                   │  │  FILES      1,284                  │
│  MEMORY    5.2 / 16.0 GB         │  │                                    │
╰──────────────────────────────────╯  ╰────────────────────────────────────╯

COMMANDS
  scan         Mevcut projeyi güvenlik risklerine karşı tara
  info         Anlık sistem bilgilerini göster (OS, CPU, RAM, Disk)
  advisories   Son 10 günün kritik güvenlik duyurularını kontrol et
  help         Kullanılabilir komutları ve kısayolları göster
  clear        Ekranı temizle
  exit         AlafGadget'tan çık

gadget > scan
```

*(Not: İnternet bağlantısı varsa `advisories` ve interaktif `scan` komutları, proje verilerinizi dışarı göndermeden yalnızca genel güvenlik bültenlerinden son 10 günün kritik duyurularını çekebilir. İnternet yoksa hata vermeden sessizce bu adımı atlar.)*

### 2. Doğrudan CLI Kullanımı (Terminal, CI ve AI Ajanları İçin)

Komutu doğrudan parametreyle çalıştırarak hızlıca rapor alabilirsiniz:

```text
  FAIL  HIGH  AG-SEC-002 · Potential exposed API key
  ├─ File      internal/config/settings.go:24:12
  ├─ Evidence  apiKey := "sk_live_[REDACTED]"
  ╰─ Detail    A known API token pattern was detected in source code.

  FAIL  HIGH  AG-SQL-001 · Dynamic SQL query concatenation
  ├─ File      internal/user/repository.go:48:18
  ├─ Evidence  db.Query("SELECT * FROM users WHERE id = " + userID)
  ╰─ Detail    Unsanitized string concatenation in database/sql call.

╭─ Verdict: BLOCKED (Exit 1) ──────────────────────────────────────────────╮
│  2 high-severity findings require attention before commit or deploy.     │
╰──────────────────────────────────────────────────────────────────────────╯
```

---

## 🚀 Kurulum

### Go ile Hızlı Kurulum (Go 1.23+)

```bash
go install github.com/mtntasci/AlafGadget/cmd/alafgadget@latest
```

### Kaynak Koddan Derleme

```bash
git clone https://github.com/mtntasci/AlafGadget.git
cd AlafGadget
go build -o alafgadget ./cmd/alafgadget
```

Tek bir bağımsız dosya (single binary) olarak **Linux** (`amd64`, `arm64`), **macOS** (`amd64`, `arm64` / Apple Silicon) ve **Windows** (`amd64`) üzerinde çalışır.

---

## 🛠️ Temel Komutlar ve Parametreler

```bash
# Bağımsız interaktif terminal uygulamasını aç
alafgadget

# Mevcut klasörü doğrudan komut satırından tara
alafgadget scan .

# Başka bir proje klasörünü tara
alafgadget scan ./projem

# Saf JSON raporu al (AI kodlama ajanları ve CI/CD için)
alafgadget scan . --format json

# Tarama sonucunu doğrudan JSON dosyasına aktar
alafgadget scan . --output report.json
alafgadget scan . -o reports/scan.json

# Yalnızca yüksek ve kritik önemdeki riskleri göster
alafgadget scan . --severity high

# Belirli klasör veya dosya kalıplarını tarama dışı bırak
alafgadget scan . --exclude testdata --exclude "*.gen.go"

# Renkli çıktıyı kapat
alafgadget scan . --no-color

# Sürüm ve yardım bilgilerini göster
alafgadget version
alafgadget help
```

### CLI Parametreleri (`scan`)

| Parametre | Değerler / Varsayılan | Ne İşe Yarar? |
| :--- | :--- | :--- |
| `--format` | `text` (varsayılan), `json` | Görsel terminal raporu veya saf JSON çıktısı seçer. |
| `--severity` | `critical`, `high`, `medium`, `low`, `info` (varsayılan) | Hem terminal hem de JSON raporunda gösterilecek minimum risk seviyesini belirler. |
| `--exclude` | Klasör veya dosya kalıbı | Varsayılan hariç tutulan klasörlere (`.git`, `node_modules`, `vendor`, `dist`, `build` vb.) ek olarak atlanacak yolları belirler. |
| `--no-color` | `false` | Terminal renklerini kapatır (`NO_COLOR=1` değişkenini de tanır). |

### Çıkış Kodları (Exit Codes)

| Kod | Anlamı |
| :--- | :--- |
| **`0`** | **Temiz:** Tarama tamamlandı, hiçbir `CRITICAL` veya `HIGH` risk bulunmadı. |
| **`1`** | **Risk Bulundu:** En az bir adet `CRITICAL` veya `HIGH` seviyesinde bulgu tespit edildi. |
| **`2`** | **Çalıştırma Hatası:** Geçersiz komut parametresi veya hedef proje klasörü açılamadı. |

*(Tarama sırasında okunamayan veya bozuk tekil bir dosya olursa AlafGadget çökmez; ilgili kontrolü `UNKNOWN` olarak işaretler ve `errors` listesinde gösterir. Böylece kontrol edilemeyen hiçbir dosya yanlışlıkla "güvenli" sayılmaz.)*

---

## 🔍 Altı Temel Kontrol. Bulut Yok. Yapay Zekâ Yok.

Bütün kontroller doğrudan bilgisayarınızda çalışır, hassas bilgileri maskeler ve internet bağlantısı olmadan sonuç verir.

### 1. Gizli Bilgi Tespiti (`secrets`)
Özel anahtarları, API token'larını, bağlantı adreslerine gömülmüş parolaları ve açıkta kalmış `.env` dosyalarını tespit eder.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-SEC-001` | `CRITICAL` | Açıkta kalmış özel anahtar blokları (`RSA`, `EC`, `OPENSSH`, `DSA`, `PGP`). |
| `AG-SEC-002` | `HIGH` | Bilinen servislere ait API anahtarları ve token'lar (AWS, GitHub, Stripe, Slack, OpenAI, Anthropic vb.). |
| `AG-SEC-003` | `HIGH` | Bağlantı adreslerine gömülmüş parolalar (`postgres://`, `mysql://`, `mongodb+srv://`, `smtp://`). |
| `AG-SEC-004` | `MEDIUM` | Kod içine sabit yazılmış parola ve sırlar (`os.Getenv`, `${VAR}` ve örnek değerler hariç tutulur). |
| `AG-SEC-005` | `MEDIUM` | `.gitignore` listesine eklenmemiş gerçek `.env` / `.env.production` dosyaları. |

### 2. SQL Enjeksiyonu Tespiti (`sql`)
Go'daki `database/sql` çağrılarını AST analiziyle kontrol eder; JavaScript, TypeScript, Python, PHP ve Ruby kodlarında güvensiz SQL sorgularını tarar.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-SQL-001` | `HIGH` | **Go AST:** `database/sql` sorguları içinde doğrudan metin birleştirme (`+`) veya `fmt.Sprintf` kullanımı. |
| `AG-SQL-002` | `MEDIUM` | **Go AST:** SQL sorgu metinlerine dışarıdan dinamik değişken eklenmesi. |
| `AG-SQL-003` | `HIGH` | **Çoklu Dil:** `.js`, `.ts`, `.py`, `.php` ve `.rb` dosyalarındaki SQL sorgularında güvensiz değişken birleştirme. |

### 3. Docker ve Compose Güvenliği (`docker`)
`Dockerfile` ve `docker-compose.yml` dosyalarındaki riskli konteyner ayarlarını yakalar.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-DOC-001` | `MEDIUM` | `FROM` satırında sürümü sabitlenmemiş veya `:latest` etiketli imaj kullanımı (`scratch` hariç). |
| `AG-DOC-002` | `MEDIUM` | Son derleme aşamasında `USER` tanımlanmaması veya `root` kullanıcısıyla çalışılması. |
| `AG-DOC-003` | `HIGH` | `ENV` veya `ARG` satırlarına sabit yazılmış gizli bilgiler. |
| `AG-DOC-004` | `LOW` | Dışarıya açılmış `22` veya `2375` gibi hassas yönetim portları. |
| `AG-DOC-005` | `CRITICAL` | `docker-compose` içinde `privileged: true` (tam yetkili konteyner) kullanımı. |
| `AG-DOC-006` | `HIGH` | `network_mode: host`, `/var/run/docker.sock` bağlantısı veya aşırı yetkili `cap_add` (`SYS_ADMIN`, `ALL`) ayarları. |

### 4. Dosya İzinleri (`permissions`)
Unix/Linux/macOS sistemlerindeki dosya izinlerini kontrol eder *(Windows üzerinde yanlış uyarı üretmemek için güvenle atlanır)*.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-PRM-001` | `CRITICAL` | Diğer kullanıcıların erişimine açık özel anahtar dosyaları (`*.pem`, `*.key`, `id_rsa`, `id_ed25519`). |
| `AG-PRM-002` | `HIGH` | Herkes tarafından okunabilen veya yazılabilen hassas dosyalar (`.env*`, `*secret*`, `*credentials*`). |
| `AG-PRM-003` | `HIGH` | Herkesin değiştirme iznine sahip olduğu (`world-writable`) dosyalar. |
| `AG-PRM-004` | `LOW` | Kaynak kod veya ayar dosyalarına (`.go`, `.json`, `.yaml`, `.md`, `.sql`, `.env`) verilmiş gereksiz çalıştırma izni. |

### 5. Yapılandırma Güvenliği (`configuration`)
Geliştirme sırasında unutulmuş güvensiz uygulama ayarlarını bulur.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-CFG-001` | `HIGH` | Kapatılmış TLS/SSL doğrulaması (`InsecureSkipVerify: true`, `NODE_TLS_REJECT_UNAUTHORIZED=0`, `verify=False`, `sslmode=disable`). |
| `AG-CFG-002` | `MEDIUM` | Açık unutulmuş debug ayarları (`DEBUG=true`, `APP_DEBUG=true`). |
| `AG-CFG-003` | `MEDIUM` | Gereğinden geniş (`*`) CORS erişim izinleri. |
| `AG-CFG-004` | `HIGH` | Değiştirilmemiş varsayılan kullanıcı ve şifreler (`admin:admin`, `root:root`, `postgres:postgres`). |

### 6. Bağımlılık Kontrolleri (`dependencies`)
Go, Node.js ve Python bağımlılık dosyalarını paket listenizi internete göndermeden yerel olarak inceler.

| Kural | Seviye | Neyi Tespit Eder? |
| :--- | :--- | :--- |
| `AG-DEP-001` | `MEDIUM` | `go.mod` içinde unutulmuş yerel klasör (`../`, `./`) `replace` yönlendirmeleri. |
| `AG-DEP-002` | `HIGH` | `package.json` içinde sabitlenmemiş (`*`, `latest`) veya şifresiz (`http://`, `git://`) paket adresleri. |
| `AG-DEP-003` | `LOW` | `requirements.txt` veya `pyproject.toml` içinde sürümü belirtilmemiş paketler. |
| `AG-DEP-004` | `LOW` | Eksik kilit dosyaları (`go.sum`, `package-lock.json`, `yarn.lock`, `pnpm-lock.yaml`). |

---

## 🤖 AI Kodlama Ajanlarıyla Kullanım

AI kodlama araçları hızlıca çalışan kod üretir ancak güvenlik detaylarını gözden kaçırabilir. Projenizdeki `AGENTS.md` (veya `CLAUDE.md` / `.cursorrules`) dosyasına şu kuralları ekleyerek AI asistanınızın commit atmadan önce kendi kodunu denetlemesini sağlayabilirsiniz:

```markdown
## AlafGadget Güvenlik Kontrolü

`git commit` veya `git push` işleminden önce:

1. `alafgadget scan . --format json` komutunu çalıştır.
2. `status`, `summary`, `findings` ve `errors` alanlarını kontrol et.
3. En az bir `CRITICAL` veya `HIGH` bulgu varsa (Çıkış Kodu `1`), işlemi DURDUR ve commit atma.
4. Tespit edilen riskleri kullanıcıya açıkla ve nasıl devam edileceğini sor.
5. `UNKNOWN` durumundaki kontrolleri veya `errors` kayıtlarını temiz sonuç sayma.
```

---

## 🧪 Geliştirme ve Testler

```bash
gofmt -l .
go vet ./...
go test -race ./...
./alafgadget scan . --exclude testdata
```

---

## ⚖️ Açık Kaynak ve Lisans

> **AlafGadget**, **[AlafForge](https://alafforge.com)** geliştirici ekosisteminin ([gadget.alafforge.com](https://gadget.alafforge.com)) özgür ve açık kaynaklı bir parçasıdır. Kişisel veya ticari projelerinizde özgürce kullanabilir, inceleyebilir, çatallayabilir (fork) ve geliştirebilirsiniz.
>
> 📄 Kullanım hakları ve koşullar için **[MIT Lisansı (`LICENSE`)](./LICENSE)** dosyasına göz atabilirsiniz.  
> *Telif Hakkı © 2026 [Metin Taşçı (`@mtntasci`)](https://github.com/mtntasci) · [X / Twitter](https://x.com/mtntasci)*