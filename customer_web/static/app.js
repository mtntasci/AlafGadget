(function () {
  "use strict";

  var STORAGE_KEY = "alafgadget_lang";

  var translations = {
    en: {
      "brand.by": "by AlafForge",
      "hero.badge": "v0.1.0 · Single Go Binary · Offline First",
      "hero.title": "Deterministic Security Gate for Modern Code & AI Agents",
      "hero.subtitle": "Code that compiles isn't automatically production-safe. AlafGadget inspects repositories locally with strict rules, AST analysis, and zero telemetry before you commit or ship.",
      "hero.copy": "Copy",
      "hero.copied": "Copied!",
      "hero.githubCta": "View on GitHub",
      "hero.trust": "100% Local · Deterministic · Zero Telemetry · MIT License",
      "caps.heading": "Six Core Checks. Zero Cloud Dependencies.",
      "caps.subheading": "Every check runs locally in panic-isolated stages with redacted evidence and deterministic exit codes.",
      "caps.c1.title": "Secrets Detection",
      "caps.c1.desc": "Catches private keys, provider API tokens, embedded URI passwords, and unignored .env leaks with automatic [REDACTED] masking.",
      "caps.c2.title": "Hybrid SQL Injection",
      "caps.c2.desc": "Combines Go AST parsing for database/sql calls with multi-language regex heuristics for JS, TS, Python, PHP, and Ruby.",
      "caps.c3.title": "Docker & Compose Security",
      "caps.c3.desc": "Flags unpinned :latest images, root final stages, baked ENV/ARG secrets, privileged containers, host networking, and docker.sock mounts.",
      "caps.c4.title": "File Permissions",
      "caps.c4.desc": "Audits POSIX mode bits on Unix systems for exposed private keys, world-readable secrets, world-writable files, and stray executable bits.",
      "caps.c5.title": "Configuration Security",
      "caps.c5.desc": "Detects disabled TLS verification, active debug flags, permissive wildcard CORS policies, and default credential pairs.",
      "caps.c6.title": "Dependency & AI Gatekeeper",
      "caps.c6.desc": "Validates Go, Node.js, and Python manifests while blocking unsafe AI agent commits via strict --format json output and exit codes.",
      "footer.quote": "\uD83E\uDD16 This project was proudly and honorably developed using Artificial Intelligence. And as legendary Turkish artist Orhan Gencebay says in his classic song: 'Hatas\u0131z kul olmaz, hatamla sev beni' ('No soul is without fault, love me with my flaws') \u2014 neither humans nor AI write flawless code, which is exactly why AlafGadget exists.",
      "footer.authorGithub": "Author GitHub",
      "footer.authorX": "Author X",
      "footer.repo": "Repository",
      "footer.ecosystem": "AlafForge",
      "footer.license": "MIT License"
    },
    tr: {
      "brand.by": "AlafForge ürünü",
      "hero.badge": "v0.1.0 · Tek Go Binary · %100 Çevrimdışı",
      "hero.title": "Modern Kod ve AI Ajanları için Deterministik Güvenlik Kapısı",
      "hero.subtitle": "Derlenen kod otomatik olarak prodüksiyona hazır değildir. AlafGadget, commit ve deploy öncesinde kod tabanınızı yerel olarak katı kurallar, AST analizi ve sıfır telemetri ile denetler.",
      "hero.copy": "Kopyala",
      "hero.copied": "Kopyalandı!",
      "hero.githubCta": "GitHub'da İncele",
      "hero.trust": "%100 Yerel · Deterministik · Sıfır Telemetri · MIT Lisansı",
      "caps.heading": "Altı Çekirdek Kontrol. Sıfır Bulut Bağımlılığı.",
      "caps.subheading": "Her kontrol yerel olarak panik-izole adımlarda, maskelenmiş kanıtlar ve deterministik çıkış kodlarıyla çalışır.",
      "caps.c1.title": "Sır ve Token Tespiti",
      "caps.c1.desc": "Private key bloklarını, sağlayıcı API token'larını, gömülü bağlantı parolalarını ve .gitignore dışı .env dosyalarını [REDACTED] maskesiyle yakalar.",
      "caps.c2.title": "Hibrit SQL Injection Analizi",
      "caps.c2.desc": "Go dosyaları için database/sql AST analizini; JS, TS, Python, PHP ve Ruby için çoklu dil regex kurallarıyla birleştirir.",
      "caps.c3.title": "Docker & Compose Güvenliği",
      "caps.c3.desc": "Sabitlenmemiş :latest imajları, root son aşamaları, ENV/ARG sırlarını, privileged servisleri, host ağını ve docker.sock bağlamalarını tespit eder.",
      "caps.c4.title": "Dosya İzinleri",
      "caps.c4.desc": "Unix sistemlerde açık private key'leri, herkese açık sır dosyalarını, world-writable dosyaları ve gereksiz çalıştırma izinlerini denetler.",
      "caps.c5.title": "Yapılandırma Güvenliği",
      "caps.c5.desc": "Devre dışı TLS doğrulamasını, açık debug bayraklarını, güvensiz wildcard CORS kurallarını ve varsayılan kimlik bilgilerini yakalar.",
      "caps.c6.title": "Bağımlılık & AI Ajan Kapısı",
      "caps.c6.desc": "Go, Node.js ve Python manifestlerini denetler; --format json çıktısı ve çıkış kodlarıyla güvensiz AI ajan commit'lerini durdurur.",
      "footer.quote": "\uD83E\uDD16 Bu proje, gururla ve onurla yapay zek\u00E2 kullan\u0131larak geli\u015Ftirilmi\u015Ftir. Ve Orhan Gencebay'\u0131n o me\u015Fhur par\u00E7as\u0131nda dedi\u011Fi gibi: 'Hatas\u0131z kul olmaz, hatamla sev beni' \u2014 ne insan ne de yapay zek\u00E2 hatas\u0131z kod yazar; AlafGadget tam da bu y\u00FCzden var.",
      "footer.authorGithub": "Geliştirici GitHub",
      "footer.authorX": "Geliştirici X",
      "footer.repo": "Repo",
      "footer.ecosystem": "AlafForge",
      "footer.license": "MIT Lisansı"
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
