(function () {
  "use strict";

  var STORAGE_KEY = "alafgadget_lang";

 
var translations = {
  en: {
    "hero.badge": "v0.1.0 · Single Go Binary · Offline-First",
    "hero.title": "Deterministic Security Checks for Modern Code & AI Agents",
    "hero.subtitle": "Code that compiles isn't necessarily safe to run in production. AlafGadget scans your repository locally using strict rules and AST analysis before you commit or deploy. No source code leaves your machine, and no telemetry is collected.",
    "hero.copy": "Copy",
    "hero.copied": "Copied!",
    "hero.githubCta": "View on GitHub",
    "hero.trust": "100% Local · Deterministic · Zero Telemetry · MIT License",
    "caps.heading": "Six Core Checks. No Cloud Dependencies.",
    "caps.subheading": "Each check runs locally in an isolated stage, with redacted evidence and deterministic exit codes.",
    "caps.c1.title": "Secrets Detection",
    "caps.c1.desc": "Detects private keys, API tokens, passwords embedded in connection strings, and exposed .env files, automatically masking sensitive evidence with [REDACTED].",
    "caps.c2.title": "Hybrid SQL Injection Detection",
    "caps.c2.desc": "Combines Go AST analysis of database/sql calls with regex-based heuristics for JavaScript, TypeScript, Python, PHP, and Ruby.",
    "caps.c3.title": "Docker & Compose Security",
    "caps.c3.desc": "Detects unpinned :latest images, root users in final build stages, secrets baked into ENV/ARG instructions, privileged containers, host networking, and docker.sock mounts.",
    "caps.c4.title": "File Permissions",
    "caps.c4.desc": "Audits POSIX file permissions on Unix systems to detect exposed private keys, world-readable secret files, world-writable files, and unnecessary executable permissions.",
    "caps.c5.title": "Configuration Security",
    "caps.c5.desc": "Detects disabled TLS verification, enabled debug flags, overly permissive wildcard CORS policies, and default credentials.",
    "caps.c6.title": "Dependency & AI Agent Safeguards",
    "caps.c6.desc": "Checks Go, Node.js, and Python dependency manifests. Helps prevent AI coding agents from committing unsafe changes through structured --format json output and deterministic exit codes.",
    "footer.quote": "🤖 This project was developed with the help of Artificial Intelligence. As the legendary Turkish artist Orhan Gencebay says in his famous song: 'Hatasız kul olmaz, hatamla sev beni' ('No one is without faults; love me despite mine'). Neither humans nor AI can write flawless code. That's exactly why AlafGadget exists."
  },
  tr: {
    "hero.badge": "v0.1.0 · Tek Go Çalıştırılabilir Dosyası · Çevrimdışı Öncelikli",
    "hero.title": "Modern Yazılım Projeleri ve AI Ajanları için Deterministik Güvenlik Kontrolleri",
    "hero.subtitle": "Kodun derlenmesi, canlı ortamda güvenle çalışacağı anlamına gelmez. AlafGadget, commit veya yayına alma öncesinde kod deponuzu belirlenmiş kurallar ve AST analiziyle yerel olarak tarar. Kaynak kodunuz bilgisayarınızın dışına çıkmaz, telemetri toplanmaz.",
    "hero.copy": "Kopyala",
    "hero.copied": "Kopyalandı!",
    "hero.githubCta": "GitHub'da Görüntüle",
    "hero.trust": "%100 Yerel · Deterministik · Sıfır Telemetri · MIT Lisansı",
    "caps.heading": "Altı Temel Kontrol. Bulut Bağımlılığı Yok.",
    "caps.subheading": "Her kontrol, hassas bilgiler maskelenerek ve deterministik çıkış kodları üretilerek birbirinden yalıtılmış aşamalarda yerel olarak çalışır.",
    "caps.c1.title": "Gizli Bilgi Tespiti",
    "caps.c1.desc": "Özel anahtarları, API token'larını, bağlantı adreslerine gömülmüş parolaları ve dışarıda kalmış .env dosyalarını tespit eder. Hassas kanıtları otomatik olarak [REDACTED] ile maskeler.",
    "caps.c2.title": "Hibrit SQL Enjeksiyonu Tespiti",
    "caps.c2.desc": "Go'daki database/sql çağrıları için AST analizini; JavaScript, TypeScript, Python, PHP ve Ruby için düzenli ifade tabanlı analizle birleştirir.",
    "caps.c3.title": "Docker ve Compose Güvenliği",
    "caps.c3.desc": "Sürümü sabitlenmemiş :latest imajlarını, son derleme aşamasında root kullanıcı kullanımını, ENV/ARG talimatlarına gömülmüş gizli bilgileri, ayrıcalıklı konteynerleri, host ağını ve docker.sock bağlamalarını tespit eder.",
    "caps.c4.title": "Dosya İzinleri",
    "caps.c4.desc": "Unix sistemlerinde POSIX dosya izinlerini denetleyerek erişime açık özel anahtarları, herkes tarafından okunabilen gizli bilgi dosyalarını, herkes tarafından yazılabilen dosyaları ve gereksiz çalıştırma izinlerini tespit eder.",
    "caps.c5.title": "Yapılandırma Güvenliği",
    "caps.c5.desc": "Devre dışı bırakılmış TLS doğrulamasını, etkin debug ayarlarını, gereğinden geniş wildcard CORS politikalarını ve varsayılan erişim bilgilerini tespit eder.",
    "caps.c6.title": "Bağımlılık ve AI Ajanı Güvenliği",
    "caps.c6.desc": "Go, Node.js ve Python bağımlılık dosyalarını denetler. Yapılandırılmış --format json çıktısı ve deterministik çıkış kodlarıyla AI kodlama ajanlarının riskli değişiklikleri commit etmesini önlemeye yardımcı olur.",
    "footer.quote": "🤖 Bu proje, yapay zekâ desteğiyle geliştirilmiştir. Usta sanatçımız Orhan Gencebay'ın meşhur eserinde söylediği gibi: 'Hatasız kul olmaz, hatamla sev beni.' Ne insan ne de yapay zekâ hatasız kod yazabilir. AlafGadget tam da bu nedenle var."
  }
};

  var currentLang = "en";
  var copyTimer = null;

  function applyLanguage(lang, persist) {
    if (!translations[lang]) {
      lang = "en";
    }
    currentLang = lang;
    document.documentElement.lang = lang;

    var dict = translations[lang];
    var nodes = document.querySelectorAll("[data-i18n]");
    for (var i = 0; i < nodes.length; i++) {
      var key = nodes[i].getAttribute("data-i18n");
      if (dict[key]) {
        nodes[i].textContent = dict[key];
      }
    }

    var buttons = document.querySelectorAll(".lang-btn");
    for (var j = 0; j < buttons.length; j++) {
      var isActive = buttons[j].getAttribute("data-lang") === lang;
      buttons[j].classList.toggle("active", isActive);
      buttons[j].setAttribute("aria-pressed", String(isActive));
    }

    if (persist) {
      try {
        window.localStorage.setItem(STORAGE_KEY, lang);
      } catch (_) {
        // Ignore storage errors in restricted browsing contexts.
      }
    }
  }

  function initLanguage() {
    var saved = null;
    try {
      saved = window.localStorage.getItem(STORAGE_KEY);
    } catch (_) {
      saved = null;
    }
    applyLanguage(saved === "tr" ? "tr" : "en", false);

    var buttons = document.querySelectorAll(".lang-btn");
    for (var i = 0; i < buttons.length; i++) {
      buttons[i].addEventListener("click", function (e) {
        var nextLang = e.currentTarget.getAttribute("data-lang");
        applyLanguage(nextLang, true);
      });
    }
  }

  function initCopyButton() {
    var btn = document.getElementById("copy-btn");
    var label = document.getElementById("copy-label");
    var cmdEl = document.getElementById("install-cmd");
    if (!btn || !label || !cmdEl) {
      return;
    }

    btn.addEventListener("click", function () {
      var text = cmdEl.textContent.trim();
      var onCopied = function () {
        btn.classList.add("copied");
        label.textContent = translations[currentLang]["hero.copied"];
        if (copyTimer) {
          window.clearTimeout(copyTimer);
        }
        copyTimer = window.setTimeout(function () {
          btn.classList.remove("copied");
          label.textContent = translations[currentLang]["hero.copy"];
        }, 1800);
      };

      if (navigator.clipboard && navigator.clipboard.writeText) {
        navigator.clipboard.writeText(text).then(onCopied).catch(function () {
          fallbackCopy(text, onCopied);
        });
      } else {
        fallbackCopy(text, onCopied);
      }
    });
  }

  function fallbackCopy(text, done) {
    var ta = document.createElement("textarea");
    ta.value = text;
    ta.setAttribute("readonly", "");
    ta.style.position = "absolute";
    ta.style.left = "-9999px";
    document.body.appendChild(ta);
    ta.select();
    try {
      document.execCommand("copy");
      done();
    } catch (_) {
      // Ignore copy errors if blocked.
    }
    document.body.removeChild(ta);
  }

  document.addEventListener("DOMContentLoaded", function () {
    initLanguage();
    initCopyButton();
  });
})();
