<picture>
  <source media="(prefers-color-scheme: dark)" srcset="assets/logo-white.png">
  <source media="(prefers-color-scheme: light)" srcset="assets/logo-black.png">
  <img alt="a logo for iran sing-box rules in both dark and light mode" src="assets/logo-black.png">
</picture>

<p align="center">
<img alt="GitHub Workflow Status" src="https://img.shields.io/github/actions/workflow/status/FDeghy/Iran-sing-box-rules/release.yml?event=schedule&style=for-the-badge&logo=github&cacheSeconds=3600">
<img alt="GitHub release" src="https://img.shields.io/github/v/release/FDeghy/Iran-sing-box-rules?style=for-the-badge&cacheSeconds=3600">
<img alt="GitHub Release Date" src="https://img.shields.io/github/release-date/FDeghy/Iran-sing-box-rules?display_date=published_at&style=for-the-badge&cacheSeconds=3600">
<img alt="License" src="https://img.shields.io/github/license/FDeghy/Iran-sing-box-rules?style=for-the-badge&color=blue&cacheSeconds=3600">
</p>

# :writing_hand: معرفی

مجموعه ای از قوانین مسیریابی بهبود یافته و جامع که برای کاربران ایرانی بهینه شده و قابل استفاده در هسته sing-box و کلیه کلاینت های آن میباشد.

:bulb: برای قوانین مسیریابی v2ray به اینجا مراجعه کنید [Iran V2Ray Rules](https://github.com/FDeghy/Iran-v2ray-rules)<br>
:bulb: برای قوانین مسیریابی Clash به اینجا مراجعه کنید [Iran Clash Rules](https://github.com/Chocolate4U/Iran-clash-rules)

# :arrow_down: نحوه دانلود

## <picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/github/white"><source media="(prefers-color-scheme: light)" srcset="https://cdn.simpleicons.org/github/dark"><img height="32" width="32" alt="github logo in dark and light mode." src="https://cdn.simpleicons.org/github/dark"></picture> از گیت هاب

### استفادهٔ سریع در sing-box 1.14 و جدیدتر

در [تنظیمات راه دور](examples/remote.json) هر دسته را یک بار در `route.rule_set` معرفی کنید. sing-box به جای `{tag}` نام دسته را می‌گذارد و فایل را روزانه به‌روزرسانی می‌کند. در `route.rules` فقط نام دسته را بنویسید. برای نمونه، دامنه‌های تبلیغاتی را قبل از قوانین ایران رد کنید.

```json
{
  "http_clients": [{"tag": "rules"}],
  "route": {
    "rule_set": [
      {
        "type": "remote",
        "tag": ["geosite-ir", "geoip-ir", "geosite-category-ads-all"],
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/{tag}.srs"
      }
    ],
    "rules": [
      {"rule_set": "geosite-category-ads-all", "action": "reject"},
      {"rule_set": ["geosite-ir", "geoip-ir"], "action": "route", "outbound": "direct"}
    ]
  },
  "outbounds": [{"type": "direct", "tag": "direct"}],
  "experimental": {"cache_file": {"enabled": true}}
}
```

این نمونه را با تنظیمات فعلی ادغام کنید. خروجی `direct` باید تعریف شده باشد. مسیر پیش‌فرض پروکسی و ورودی‌های خودتان را حفظ کنید. برای افزودن یک [دسته](https://github.com/FDeghy/Iran-sing-box-rules/tree/rule-set) مثل `geosite-sanctioned` نام آن را به آرایهٔ `tag` اضافه کنید و در قانون موردنظر به همان نام ارجاع دهید.

- **آفلاین** — [rule-set.zip](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/rule-set.zip) را در پوشهٔ کاری sing-box باز کنید. [نمونهٔ محلی](examples/local.json) از مسیر `rule-set/{tag}.srs` استفاده می‌کند.
- **سازگاری** — مولد رسمی sing-box نسخهٔ ۱٫۱۴٫۱۰ برای این قواعد [SRS نسخهٔ ۲](https://sing-box.sagernet.org/en/docs/configuration/rule-set/source-format/) می‌سازد. از نسخهٔ ۱٫۱۰ خوانده می‌شود. در نسخه‌های قبل از ۱٫۱۴ باید هر فایل را [جداگانه](v2rayN/singbox_rule_sets.json) تعریف کنید. پشتیبانی از GeoIP و GeoSite قدیمی در ۱٫۱۲ حذف شد.
- **Xray و V2Ray** — فایل‌های [geoip.dat](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/geoip.dat) و [geosite.dat](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/geosite.dat) برای این دو هسته هستند. برای نمونه، معادل `geosite:ir-domains` در sing-box نام `geosite-ir-domains` است. در صورت استفاده از فهرست دقیق، قانون عمومی `geosite-ir` را هم عوض کنید.

### انتخاب قوانین

- `geosite-ir.srs` همهٔ دامنه‌های فهرست ایران، زیردامنه‌های آن‌ها و پسوندهای ‎.ir و ‎.ایران را پوشش می‌دهد. `geosite-category-ir.srs` نسخهٔ کم‌حجم‌تر با همان پسوندهاست.
- برای تطبیق دقیق فقط با نام‌های فهرست‌شده، `geosite-ir-domains.srs` را جایگزین قانون عمومی ایران کنید. فعال بودن هر دو قانون همچنان زیردامنه‌ها را پوشش می‌دهد.
- `geosite-sanctioned.srs` دامنه‌های DynX و DNSPro را ترکیب می‌کند. استثناهای تبلیغاتی در [فورک مبدأ](https://github.com/FDeghy/Iran-v2ray-rules/blob/main/scripts/ads-exclusions.txt) نگهداری می‌شوند.
- `geoip-cdn.srs` شبکه‌های CDN داخلی و خارجی را یکجا دارد. برای مسیریابی ایران از `geoip-ir.srs` استفاده کنید که IP پیام‌رسان‌ها را هم دارد.

در [انتشارها](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest)، فایل `geosite-ir.db` شامل `ir`، `category-ir`، `ir-domains` و `sanctioned` است. فایل‌های `cdn-ip.db`، `geoip-services.db`، `geoip.db.gz` و `geosite.db.gz` هم همراه با SHA-256 منتشر می‌شوند. فایل‌های gzip را قبل از استفاده باز کنید.

### DB (legacy)

`GeoIP` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip.db)<br>
`GeoSite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite.db)

`GeoIP-Lite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip-lite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip-lite.db)<br>
`GeoSite-Lite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite-lite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite-lite.db)

`Security-IP` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security-ip.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security-ip.db)<br>
`Security` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security.db)

## <picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/jsdelivr/white"><source media="(prefers-color-scheme: light)" srcset="https://cdn.simpleicons.org/jsdelivr/dark"><img height="32" width="32" alt="github logo in dark and light mode." src="https://cdn.simpleicons.org/jsdelivr/dark"></picture> از سرویس توزیع محتوای jsDelivr

### Rule-Set

`Rule-Set` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@rule-set/geoip-ir.srs](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@rule-set/geoip-ir.srs)<br>
`Rule-Set` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@rule-set/geosite-ir.srs](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@rule-set/geosite-ir.srs)

### DB (legacy)

`GeoIP` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geoip.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geoip.db)<br>
`GeoSite` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geosite.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geosite.db)

`GeoIP-Lite` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geoip-lite.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geoip-lite.db)<br>
`GeoSite-Lite` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geosite-lite.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/geosite-lite.db)

`Security-IP` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/security-ip.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/security-ip.db)<br>
`Security` [https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/security.db](https://cdn.jsdelivr.net/gh/FDeghy/Iran-sing-box-rules@release/security.db)

# :computer: نحوه استفاده

## v2rayN

برای sing-box نسخهٔ ۱٫۱۲ به بالا [پروفایل مسیریابی](v2rayN/template.json) و [تنظیمات DNS](v2rayN/sing_box.json) را وارد کنید. [فایل قوانین](v2rayN/singbox_rule_sets.json) را دانلود و در هر پروفایل به عنوان فایل محلی قوانین سفارشی sing-box انتخاب کنید. تنظیمات DNS به خروجی `proxy` نیاز دارد. در نسخهٔ ۱٫۱۴، در بخش `route` مقدار `default_domain_resolver` را روی `local` بگذارید.

## هسته sing-box

<details>
  <summary><strong>با استفاده از Rule-Set (نیاز به ورژن 1.11 تا 1.13)</strong></summary>

قسمت زیر را به قسمت مسیریابی فایل کانفیگ خود اضافه کنید:

```
"outbounds": [
  {
    "type": "direct",
    "tag": "direct"
  }
],
"route": {
    "rules": [
      {
        "ip_is_private": true,
        "outbound": "direct"
      },
      {
        "rule_set": [
          "geosite-category-ads-all",
          "geosite-malware",
          "geosite-phishing",
          "geosite-cryptominers",
          "geoip-malware",
          "geoip-phishing"
        ],
        "action": "reject"
      },
      {
        "rule_set": [
          "geosite-ir",
          "geoip-ir"
        ],
        "outbound": "direct"
      }
    ],
    "rule_set": [
      {
        "tag": "geosite-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geosite-ir.srs"
      },
      {
        "tag": "geosite-category-ads-all",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geosite-category-ads-all.srs"
      },
      {
        "tag": "geosite-malware",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geosite-malware.srs"
      },
      {
        "tag": "geosite-phishing",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geosite-phishing.srs"
      },
      {
        "tag": "geosite-cryptominers",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geosite-cryptominers.srs"
      },
      {
        "tag": "geoip-ir",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geoip-ir.srs"
      },
      {
        "tag": "geoip-malware",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geoip-malware.srs"
      },
      {
        "tag": "geoip-phishing",
        "type": "remote",
        "format": "binary",
        "url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/rule-set/geoip-phishing.srs"
      }
    ]
  },
  "experimental": {
    "cache_file": {
      "enabled": true
    }
  }
```
</details>

<details>
  <summary><strong>با استفاده از فایل‌های DB</strong></summary>

قسمت زیر را به قسمت مسیریابی فایل کانفیگ خود اضافه کنید:

```
"outbounds": [
  {
    "type": "direct",
    "tag": "direct"
  },
  {
    "type": "block",
    "tag": "block"
  }
],
"route": {
  "geoip": {
      "download_url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip.db"
  },
  "geosite": {
    "download_url": "https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite.db"
  },
  "rules": [
    {
      "geosite": [
        "category-ads-all",
        "malware",
        "phishing",
        "cryptominers"
      ],
      "outbound": "block"
    },
    {
      "geoip": [
        "malware",
        "phishing"
      ],
      "outbound": "block"
    },
    {
      "geosite": "ir",
      "outbound": "direct"
    },
    {
      "geoip": [
        "ir",
        "private"
      ],
      "outbound": "direct"
    }
  ]
}
```
</details>

# :page_with_curl: دسته بندی ها

<h2 dir="rtl">GeoIP</h2>
<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>geoip.db</code></strong></summary>

<ul dir="rtl">
<li>شامل کلیه IP های تمامی کشورها از هر دو دیتابیس Maxmind و IP2Location.</li>

<li><code>geoip:ir</code></li>
  <p align="right">دربر گیرنده IP های ایران استخراج شده از دیتابیس Maxmind و IP2Location به علاوه IP های پیامرسان های ایرانی از جمله "ایتا"، "روبیکا" و غیره.</p>

<li><code>geoip:private</code></li>
  <p align="right">دربر گیرنده IP های ایالات متحده استخراج شده از دیتابس MaxMind.</p>

<li><code>geoip:arvancloud</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ابرآروان. :information_source: این دسته بندی در "geoip:ir" ادغام شده و در صورت استفاده از "geoip:ir"، نیازی به این دسته بندی نیست.</p>

<li><code>geoip:derakcloud</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ابردراک. :information_source: این دسته بندی در "geoip:ir" ادغام شده و در صورت استفاده از "geoip:ir"، نیازی به این دسته بندی نیست.</p>

<li><code>geoip:iranserver</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ایران سرور. :information_source: این دسته بندی در "geoip:ir" ادغام شده و در صورت استفاده از "geoip:ir"، نیازی به این دسته بندی نیست.</p>

<li><code>geoip:parspack</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای پارس پک. :information_source: این دسته بندی در "geoip:ir" ادغام شده و در صورت استفاده از "geoip:ir"، نیازی به این دسته بندی نیست.</p>

<li><code>geoip:cloudflare</code></li>
  <p align="right">دربرگیرنده IP های سرویس توزیع محتوای کلودفلر.</p>

<li><code>geoip:google</code></li>
  <p align="right">دربر گیرنده IP های گوگل، گوگل کلود و گوگل بات.</p>

<li><code>geoip:amazon</code></li>
  <p align="right">در برگیرنده IP های آمازون و سرویس ابری آمازون(AWS).</p>

<li><code>geoip:microsoft</code></li>
  <p align="right">دربر گیرنده IP های مایکروسافت و سرویس ابری آژور.</p>

<li><code>geoip:bing</code></li>
  <p align="right">دربر گیرنده IP های موتور جستجوی بینگ.</p>

<li><code>geoip:github</code></li>
  <p align="right">دربر گیرنده IP های گیت هاب.</p>

<li><code>geoip:facebook</code></li>
  <p align="right">دربر گیرنده IP های اکوسیستم متا، از جمله فیسبوک، اینستاگرام و واتس اپ.</p>

<li><code>geoip:twitter</code></li>
  <p align="right">دربر گیرنده IP های توییتر (یا به عبارتی X!).</p>

<li><code>geoip:telegram</code></li>
  <p align="right">دربر گیرنده IP های تلگرام.</p>

<li><code>geoip:oracle</code></li>
  <p align="right">دربر گیرنده IP های سرویس ابری اوراکل.</p>

<li><code>geoip:digitalocean</code></li>
  <p align="right">دربر گیرنده IP سرویس های ابری دیجیتال اوشن.</p>

<li><code>geoip:linode</code></li>
  <p align="right">دربر گیرنده IP سرویس ابری لینود.</p>

<li><code>geoip:openai</code></li>
  <p align="right">دربر گیرنده IP های OpenAI و ChatGPT.</p>

<li><code>geoip:phishing</code></li>
  <p align="right">دربر گینده IP های فیشینگ.</p>

<li><code>geoip:malware</code></li>
  <p align="right">دربر گیرنده IP های بدافزار.</p>
</ul>
</details>

<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>geoip-lite.db</code></strong></summary>

<ul dir="rtl">
<li><code>geoip:ir</code></li>
  <p align="right">دربر گیرنده IP های ایران استخراج شده از دیتابیس Maxmind و IP2Location به علاوه IP های پیامرسان های ایرانی از جمله "ایتا"، "روبیکا" و غیره.</p>

<li><code>geoip:private</code></li>
  <p align="right">دربر گیرنده IP های شبکه محلی (LAN).</p>
</ul>
</details>

<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>security-ip.db</code></strong></summary>

<ul dir="rtl">
<li><code>geoip:phishing</code></li>
  <p align="right">دربر گینده IP های فیشینگ.</p>

<li><code>geoip:malware</code></li>
  <p align="right">دربر گیرنده IP های بدافزار.</p>
</ul>
</details>

<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>geoip-services.db</code></strong></summary>

<ul dir="rtl">
<li><code>geoip:arvancloud</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ابرآروان.</p>

<li><code>geoip:derakcloud</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ابردراک.</p>

<li><code>geoip:iranserver</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای ایران سرور.</p>

<li><code>geoip:parspack</code></li>
  <p align="right">دربر گیرنده IP های سرویس توزیع محتوای پارس پک.</p>

<li><code>geoip:cloudflare</code></li>
  <p align="right">دربرگیرنده IP های سرویس توزیع محتوای کلودفلر.</p>

<li><code>geoip:google</code></li>
  <p align="right">دربر گیرنده IP های گوگل، گوگل کلود و گوگل بات.</p>

<li><code>geoip:amazon</code></li>
  <p align="right">در برگیرنده IP های آمازون و سرویس ابری آمازون(AWS).</p>

<li><code>geoip:microsoft</code></li>
  <p align="right">دربر گیرنده IP های مایکروسافت و سرویس ابری آژور.</p>

<li><code>geoip:bing</code></li>
  <p align="right">دربر گیرنده IP های موتور جستجوی بینگ.</p>

<li><code>geoip:github</code></li>
  <p align="right">دربر گیرنده IP های گیت هاب.</p>

<li><code>geoip:facebook</code></li>
  <p align="right">دربر گیرنده IP های اکوسیستم متا، از جمله فیسبوک، اینستاگرام و واتس اپ.</p>

<li><code>geoip:twitter</code></li>
  <p align="right">دربر گیرنده IP های توییتر (یا به عبارتی X!).</p>

<li><code>geoip:telegram</code></li>
  <p align="right">دربر گیرنده IP های تلگرام.</p>

<li><code>geoip:oracle</code></li>
  <p align="right">دربر گیرنده IP های سرویس ابری اوراکل.</p>

<li><code>geoip:digitalocean</code></li>
  <p align="right">دربر گیرنده IP سرویس های ابری دیجیتال اوشن.</p>

<li><code>geoip:linode</code></li>
  <p align="right">دربر گیرنده IP سرویس ابری لینود.</p>

<li><code>geoip:openai</code></li>
  <p align="right">دربر گیرنده IP های OpenAI و ChatGPT.</p>
</ul>
</details>

<h2 dir="rtl">GeoSite</h2>
<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>geosite.db</code></strong></summary>

<ul dir="rtl">
<li>کلیه دسته بندی ها موجود در مخزن <a href="https://github.com/v2fly/domain-list-community">domain-list-community</a> پشتبانی می شوند، به علاوه موارد زیر:</li>

<li><code>geosite:ir</code></li>
  <p align="right">فهرست کامل دامنه‌های ایران و قوانین پسوندی در هر دو بسته یکسان است.</p>

<li><code>geosite:ads</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های تبلیغاتی ایرانی.</p>

<li><code>geosite:category-ads-all</code></li>
  <p align="right">دربر گیرنده لیستی سفارشی شده از دامنه های تبلیغاتی ایرانی و خارجی. این لیست به گونه ای بهینه شده که تا حد امکان خالی از اشتباه باشد در حالی که سبک بودن و موثر بودن خود را نیز حفظ کند.</p>

<li><code>geosite:malware</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های حاوی بدافزار.</p>

<li><code>geosite:phishing</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های تقلبی و فیشینگ.</p>

<li><code>geosite:cryptominers</code></li>
  <p align="right">دربر گیرنده لیستی از استخراج کننده های رمزارز که در پس زمینه مرورگر شروع به استخراج کرده و بر کارایی سیستم کاربر تاثیر منفی می گزارند.</p>

<li><code>geosite:social</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های شبکه های اجتماعی از جمله "Facebook", "Instagram", "Whatsapp", "Twitter", "LinkedIn", "MySpace", "Pinterest", "Tumblr", "Reddit", "TikTok", "clubhouse".</p>

<li><code>geosite:nsfw</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های محتوای بزرگسال و قمار.</p>
</ul>
</details>

<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>geosite-lite.db</code></strong></summary>

<ul dir="rtl">
<li><code>geosite:ir</code></li>
<p align="right">فهرست کامل دامنه‌های ایران و قوانین پسوندی در هر دو بسته یکسان است.</p>

<li><code>geosite:ads</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های تبلیغاتی ایرانی.</p>
</ul>
</details>

<details dir="rtl">
  <summary><strong>دسته‌های موجود در<code>security.db</code></strong></summary>

<ul dir="rtl">
<li><code>geosite:category-ads-all</code></li>
  <p align="right">دربر گیرنده لیستی سفارشی شده از دامنه های تبلیغاتی ایرانی و خارجی. این لیست به گونه ای بهینه شده که تا حد امکان خالی از اشتباه باشد در حالی که سبک بودن و موثر بودن خود را نیز حفظ کند.</p>

<li><code>geosite:malware</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های حاوی بدافزار.</p>

<li><code>geosite:phishing</code></li>
  <p align="right">دربر گیرنده لیستی از دامنه های تقلبی و فیشینگ.</p>

<li><code>geosite:cryptominers</code></li>
  <p align="right">دربر گیرنده لیستی از استخراج کننده های رمزارز که در پس زمینه مرورگر شروع به استخراج کرده و بر کارایی سیستم کاربر تاثیر منفی می گزارند.</p>
</ul>
</details>

# :information_desk_person: این ها چطوری ساخته شدن؟

مبدل از یک انتشار [فورک V2Ray](https://github.com/FDeghy/Iran-v2ray-rules) استفاده می‌کند و SHA-256 هر ورودی را می‌سنجد. قوانین SRS از DAT ساخته می‌شوند تا هر IP بتواند در چند دسته باشد. پایگاه قدیمی GeoIP اولویت MMDB را حفظ می‌کند. برای ساخت محلی با Go، Python 3، Bash و GitHub CLI واردشده، از یک پوشهٔ پروژهٔ تمیز استفاده کنید.

```bash
go test ./...
bash scripts/download.sh
go run .
bash scripts/package.sh
(cd rule-set && sha256sum -c SHA256SUMS)
```

# :handshake: مشارکت

هرگونه مشارکتی در این مخزن مورد استقبال قرار میگیرد. شما به دو روش میتوانید در این مخزن مشارکت داشته باشید:

1. مشارکت در سورس های مورد استفاده این مخزن  
   دامنه ای میشناسید که باید بایپس شود؟ به اینجا گزارش بدهید [Iran Hosted Domains](https://github.com/FDeghy/iran-hosted-domains)<br>
   دامنه تبلیغاتی ایرانی میشناسید که باید مسدود شود؟ به اینجا گزارش بدهید [PersianBlocker](https://github.com/PersianBlocker/PersianBlocker)<br>
   دامنه ای میشناسید که... خیلی خوب فکر کنم متوجه منظورم شدید!
2. مستقیما در این مخزن مشارکت داشته باشید  
   مشکلات را گزارش کنید، سورس های جدید پیشنهاد بدهید، و یا هر گونه ایده که به بهتر شدن این مخزن کمک میکند را با ما به اشتراک بگذارید.

:raising_hand_man: یک مورد دیگه، اگر این مخزن برای شما مفید واقع شده لطفا یک ستاره در بالای این صفحه از خودتون به جا بگذارین تا به بیشتر دیده شدن این لیست کمک بشه.

# :copyright: لایسنس

این پروژه، به جز منابع مورد استفاده، تحت لایسنس GNU GPLv3 قرار دارد. برای جزئیات بیشتر اینجا را ببینید [لایسنس](LICENSE)

تمامی حقوق برای منابع استفاده شده بر اساس لایسنس های مربوطه شان محفوظ است. لطفا برای اطلاعات بیشتر به قسمت منابع مراجعه کنید.

# :package: منابع

## GeoIP

| Source                 | Maintainer           | Home Page                                                                                 | License                                                                              | Category          |
| ---------------------- | -------------------- | ----------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------ | ----------------- |
| GeoLite2               | MaxMind              | [Home Page](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data)                 | [CC BY-SA 4.0](https://dev.maxmind.com/geoip/geolite2-free-geolocation-data#license) | Country IPs       |
| IP2Location LITE       | IP2Location          | [Home Page](https://lite.ip2location.com/ip2location-lite)                                | [CC BY-SA 4.0](https://lite.ip2location.com/terms-of-use)                            | Country IPs       |
| ITO GOV                | ITO GOV              | [Home Page](https://github.com/FDeghy/iran-hosted-domains/blob/main/ito-messengers.csv)                            | N/A                                                                                  | ir(messenger IPs) |
| V2ray-rules-dat        | Loyalsoldier         | [Home Page](https://github.com/Loyalsoldier/v2ray-rules-dat)                              | [GPL-3.0](https://github.com/Loyalsoldier/v2ray-rules-dat/blob/master/LICENSE)       | cn                |
| Arvan Cloud            | Arvan Cloud          | [Home Page](https://www.arvancloud.ir/en/dev/ips)                                         | All rights reserved                                                                  | arvancloud        |
| Derak Cloud            | Derak Cloud          | [Home Page](https://derak.cloud/لیست-بازه-های-ip)                                         | All rights reserved                                                                  | derakcloud        |
| IranServer             | IranServer           | [Home Page](https://docs.iranserver.com/irserver-cloud/cdn/allow-iranserver-ip-addresses) | All rights reserved                                                                  | iranserver        |
| ParsPack               | ParsPack             | [Home Page](https://parspack.com/cdnips.txt)                                              | All rights reserved                                                                  | parspack          |
| Cloudflare             | Cloudflare           | [Home Page](https://www.cloudflare.com/ips)                                               | All rights reserved                                                                  | cloudflare        |
| Telegram               | Telegram             | [Home Page](https://core.telegram.org/resources/cidr.txt)                                 | All rights reserved                                                                  | Telegram          |
| URLhaus                | abuse.ch             | [Home Page](https://urlhaus.abuse.ch)                                                     | [CC0](https://urlhaus.abuse.ch/api/#tos)                                             | malware           |
| Phishing URL Blocklist | malware-filter Group | [Home Page](https://gitlab.com/malware-filter/phishing-filter)                            | [MIT](https://gitlab.com/malware-filter/phishing-filter/-/blob/main/LICENSE)         | phishing          |
| IPRanges               | lord-alfred          | [Home Page](https://github.com/lord-alfred/ipranges)                                      | [CC0 1.0](https://github.com/lord-alfred/ipranges/blob/main/LICENSE)                 | everything else   |

## GeoSite

| Source                      | Maintainer            | Home Page                                                      | License                                                                         | Category        |
| --------------------------- | --------------------- | -------------------------------------------------------------- | ------------------------------------------------------------------------------- | --------------- |
| Iran Hosted Domains         | bootmortis            | [Home Page](https://github.com/FDeghy/iran-hosted-domains) | [MIT](https://github.com/bootmortis/iran-hosted-domains/blob/main/LICENSE)      | ir              |
| PersianBlocker              | MasterKia             | [Home Page](https://github.com/PersianBlocker/PersianBlocker)       | [AGPL-3.0](https://github.com/PersianBlocker/PersianBlocker/blob/main/LICENSE)       | ads             |
| DNS Blocklists              | Hagezi                | [Home Page](https://github.com/hagezi/dns-blocklists)          | All rights reserved                                                             | ads             |
| Reject list | Loyalsoldier | [GitHub](https://github.com/Loyalsoldier/v2ray-rules-dat) | GPL-3.0 | category-ads-all |
| DynX | FDeghy | [GitHub](https://github.com/FDeghy/DynX-AntiBan-Domains) | MIT | sanctioned |
| DNSPro | DNSProIR | [GitHub](https://github.com/DNSProIR/DNSPro) | See source | sanctioned |
| AdGuard DNS filter          | Adguard Team          | [Home Page](https://github.com/AdguardTeam/AdGuardSDNSFilter)  | [GPL-3.0](https://github.com/AdguardTeam/AdGuardSDNSFilter/blob/master/LICENSE) | ads             |
| URLhaus                     | abuse.ch              | [Home Page](https://urlhaus.abuse.ch)                          | [CC0](https://urlhaus.abuse.ch/api/#tos)                                        | malware         |
| Phishing URL Blocklist      | malware-filter Group  | [Home Page](https://gitlab.com/malware-filter/phishing-filter) | [MIT](https://gitlab.com/malware-filter/phishing-filter/-/blob/main/LICENSE)    | phishing        |
| NoCoin adblock list         | hoshsadiq             | [Home Page](https://github.com/hoshsadiq/adblock-nocoin-list)  | [MIT](https://github.com/hoshsadiq/adblock-nocoin-list/blob/master/LICENSE)     | cryptominers    |
| Unified Hosts               | StevenBlack           | [Home Page](https://github.com/StevenBlack/hosts)              | [MIT](https://github.com/StevenBlack/hosts/blob/master/license.txt)             | social, nsfw    |
| Domain list community       | Domain list community | [Home Page](https://github.com/v2fly/domain-list-community)    | [MIT](https://github.com/v2fly/domain-list-community/blob/master/LICENSE)       | everything else |

# :warning: سلب مسئولیت

این مخزن هیچگونه همکاری، ارتباط، مجوز، و یا به طور کلی به هیچ طریقی هیچ گونه ارتباطی به طور رسمی با هریک از منابع ذکر شده اعم از وبسایت ها، سرویس ها و یا هر چیزی که ممکن است به آن ارتباط داشته باشد، ندارد.  
اطلاعات موجود در این مخزن از منابع در دسترس عموم جمع آوری گردیده و فقط به منظور اطلاع رسانی بدون هیچ ضمانتی مبنی بر دقیق بودن و یا در دسترس بودن عرضه شده است. همچنین ما هیچگونه مسئولیتی در برابر هر گونه خسارت ناشی از استفاده از اطلاعات این مخزن که ممکن است به وجود بیاید، نداریم. لطفا قبل از استفاده از اطلاعات این مخزن، تحقیقات لازم را به عمل بیاورید.

# :pray: تشکر ویژه

- همه maintainer های نامبرده شده در این مخزن
- [Chocolate4U](https://github.com/Chocolate4U/Iran-sing-box-rules)
- [Project S](https://github.com/SagerNet)
