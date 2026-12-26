(function () {
  "use strict";

  var STORAGE_KEY = "alafgadget_lang";

  var translations = {
    en: {
      "hero.badge": "v0.1.0 · Single Go Binary · Works Offline",
      "hero.title": "Find Security Risks in Your Projects Before They Become Problems.",
      "hero.subtitle": "AlafGadget checks your projects for security risks before you commit or deploy. It runs entirely on your computer, without connecting to a server or AI service. Your source code never leaves your machine.",
      "hero.copy": "Copy",
      "hero.copied": "Copied!",
      "hero.githubCta": "View on GitHub",
      "hero.trust": "100% Local · Standalone Terminal App & CLI · No AI Required · MIT License",
      "caps.heading": "Six Essential Checks. No Cloud. No AI.",
      "caps.subheading": "Every check runs directly on your computer. Sensitive information is masked, and results are available without an internet connection.",
      "caps.c1.title": "Secrets Detection",
      "caps.c1.desc": "Finds private keys, API tokens, passwords embedded in connection strings, and exposed .env files. Sensitive information is automatically masked with [REDACTED].",
      "caps.c2.title": "SQL Injection Detection",
      "caps.c2.desc": "Checks Go database/sql calls using AST analysis and scans JavaScript, TypeScript, Python, PHP, and Ruby code for potential SQL injection risks.",
      "caps.c3.title": "Docker & Compose Security",
      "caps.c3.desc": "Finds unpinned :latest images, root users in final build stages, secrets in ENV/ARG instructions, privileged containers, host networking, and docker.sock mounts.",
      "caps.c4.title": "File Permissions",
      "caps.c4.desc": "Checks file permissions on Unix systems to find exposed private keys, publicly readable sensitive files, files writable by everyone, and unnecessary executable permissions.",
      "caps.c5.title": "Configuration Security",
      "caps.c5.desc": "Finds disabled TLS verification, enabled debug settings, overly permissive wildcard CORS policies, and default credentials.",
      "caps.c6.title": "Dependency & AI Agent Checks",
      "caps.c6.desc": "Checks Go, Node.js, and Python dependency files. Provides JSON reports and exit codes that AI coding agents can use to identify risks before committing changes.",
      "footer.quote": "🤖 This project was proudly developed using Artificial Intelligence. As the legendary Turkish artist Orhan Gencebay says in his famous song: 'Hatasız kul olmaz, hatamla sev beni' ('No one is without faults; love me despite mine'). Neither humans nor AI can write flawless code. That's exactly why AlafGadget exists."
    },
    tr: {
      "hero.badge": "v0.1.0 · Tek Go Dosyası · Çevrimdışı Çalışır",
      "hero.title": "Projelerinizdeki Güvenlik Risklerini Önceden Tespit Edin.",
      "hero.subtitle": "AlafGadget, commit etmeden veya yayına almadan önce projelerinizi güvenlik risklerine karşı kontrol eder. Tamamen kendi bilgisayarınızda çalışır. Sunucuya bağlanmaz, yapay zekâ kullanmaz ve kaynak kodlarınızı hiçbir yere göndermez.",
      "hero.copy": "Kopyala",
      "hero.copied": "Kopyalandı!",
      "hero.githubCta": "GitHub'da Görüntüle",
      "hero.trust": "%100 Yerel · Bağımsız Terminal Uygulaması & CLI · Yapay Zekâ Gerektirmez · MIT Lisansı",
      "caps.heading": "Altı Temel Kontrol. Bulut Yok. Yapay Zekâ Yok.",
      "caps.subheading": "Bütün kontroller doğrudan bilgisayarınızda çalışır. Hassas bilgiler maskelenir. İnternet bağlantısı olmadan da sonuç alabilirsiniz.",
      "caps.c1.title": "Gizli Bilgi Tespiti",
      "caps.c1.desc": "Özel anahtarları, API token'larını, bağlantı adreslerine gömülmüş parolaları ve açıkta kalmış .env dosyalarını tespit eder. Hassas bilgileri otomatik olarak [REDACTED] ile maskeler.",
      "caps.c2.title": "SQL Enjeksiyonu Tespiti",
      "caps.c2.desc": "Go'daki database/sql çağrılarını AST analiziyle kontrol eder. JavaScript, TypeScript, Python, PHP ve Ruby kodlarında olası SQL enjeksiyonu risklerini tarar.",
      "caps.c3.title": "Docker ve Compose Güvenliği",
      "caps.c3.desc": "Sürümü sabitlenmemiş :latest imajlarını, son derleme aşamasında root kullanıcı kullanımını, ENV/ARG talimatlarına gömülmüş gizli bilgileri, ayrıcalıklı konteynerleri, host ağını ve docker.sock bağlantılarını tespit eder.",
      "caps.c4.title": "Dosya İzinleri",
      "caps.c4.desc": "Unix sistemlerindeki dosya izinlerini kontrol ederek erişime açık özel anahtarları, herkes tarafından okunabilen hassas dosyaları, herkesin değiştirebildiği dosyaları ve gereksiz çalıştırma izinlerini tespit eder.",
      "caps.c5.title": "Yapılandırma Güvenliği",
      "caps.c5.desc": "Devre dışı bırakılmış TLS doğrulamasını, açık debug ayarlarını, gereğinden geniş CORS izinlerini ve varsayılan erişim bilgilerini tespit eder.",
      "caps.c6.title": "Bağımlılık ve AI Ajanı Kontrolleri",
      "caps.c6.desc": "Go, Node.js ve Python bağımlılık dosyalarını kontrol eder. AI kodlama ajanlarının değişiklikleri commit etmeden önce riskleri görebilmesi için JSON raporları ve çıkış kodları sunar.",
      "footer.quote": "🤖 Bu proje yapay zekâ ile gururla geliştirilmiştir. Usta sanatçımız Orhan Gencebay'ın meşhur eserinde söylediği gibi: 'Hatasız kul olmaz, hatamla sev beni.' Ne insan ne de yapay zekâ hatasız kod yazabilir. AlafGadget tam da bu nedenle var."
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
