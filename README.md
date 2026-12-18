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

[فارسی](README.fa.md)

# :writing_hand: Introduction

This is an Enhanced and All-in-One set of geo-location routing files optimized for Iranian users to use in sing-box and all its compatible clients.

:bulb: For V2Ray geolocation rules please refer to [Iran V2Ray Rules](https://github.com/FDeghy/Iran-v2ray-rules)<br>
:bulb: For Clash geolocation rules please refer to [Iran Clash Rules](https://github.com/Chocolate4U/Iran-clash-rules)

# :arrow_down: How to download

## <picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/github/white"><source media="(prefers-color-scheme: light)" srcset="https://cdn.simpleicons.org/github/dark"><img height="32" width="32" alt="github logo in dark and light mode." src="https://cdn.simpleicons.org/github/dark"></picture> From GitHub

### Quick start for sing-box 1.14+

Declare categories once in `route.rule_set`. The [remote example](examples/remote.json) uses the official [multi-tag syntax](https://sing-box.sagernet.org/en/docs/configuration/rule-set/). sing-box substitutes each name into `{tag}` and refreshes the files daily. Refer to those names in `route.rules`. Here ad blocking runs before direct routing.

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

Merge this example with your existing configuration. Keep your inbounds and default proxy route, and ensure the `direct` outbound exists. To add a [category](https://github.com/FDeghy/Iran-sing-box-rules/tree/rule-set) such as `geosite-sanctioned`, append its name to `tag` and reference it in the desired rule.

- **Offline** — Extract [rule-set.zip](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/rule-set.zip) in the sing-box working directory. The [local example](examples/local.json) reads `rule-set/{tag}.srs`.
- **Compatibility** — The official sing-box 1.14.10 writer targets [SRS v2](https://sing-box.sagernet.org/en/docs/configuration/rule-set/source-format/) for these rules. Readers from 1.10 onward support it. Before 1.14, [declare each file separately](v2rayN/singbox_rule_sets.json). Legacy GeoIP and GeoSite support was removed in 1.12.
- **Xray and V2Ray** — Use [geoip.dat](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/geoip.dat) and [geosite.dat](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest/download/geosite.dat) with those cores. For example, `geosite:ir-domains` corresponds to `geosite-ir-domains` in sing-box.

### Choosing rules

- `geosite-ir.srs` covers all listed Iranian domains, their subdomains, and the .ir and .ایران suffixes. `geosite-category-ir.srs` is a smaller list with the same suffixes.
- Use `geosite-ir-domains.srs` in place of the broad Iran rule to match only listed hosts. Keeping both still matches unlisted subdomains.
- `geosite-sanctioned.srs` combines DynX and DNSPro. The [upstream exclusions](https://github.com/FDeghy/Iran-v2ray-rules/blob/main/scripts/ads-exclusions.txt) apply to the ad lists.
- `geoip-cdn.srs` aggregates domestic and international CDN ranges. Use `geoip-ir.srs` for Iranian networks, including messenger IPs.

[Releases](https://github.com/FDeghy/Iran-sing-box-rules/releases/latest) include `geosite-ir.db` with `ir`, `category-ir`, `ir-domains` and `sanctioned`, plus `cdn-ip.db`, `geoip-services.db`, `geoip.db.gz` and `geosite.db.gz` with SHA-256 checksums. Decompress gzip files before use.

### DB (legacy)

`GeoIP` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip.db)<br>
`GeoSite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite.db)

`GeoIP-Lite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip-lite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geoip-lite.db)<br>
`GeoSite-Lite` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite-lite.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/geosite-lite.db)

`Security-IP` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security-ip.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security-ip.db)<br>
`Security` [https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security.db](https://raw.githubusercontent.com/FDeghy/Iran-sing-box-rules/release/security.db)

## <picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.simpleicons.org/jsdelivr/white"><source media="(prefers-color-scheme: light)" srcset="https://cdn.simpleicons.org/jsdelivr/dark"><img height="32" width="32" alt="github logo in dark and light mode." src="https://cdn.simpleicons.org/jsdelivr/dark"></picture> From jsdelivr CDN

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

# :computer: Usage

## v2rayN

For sing-box 1.12+, import the [routing profiles](v2rayN/template.json) and [DNS settings](v2rayN/sing_box.json). Download [singbox_rule_sets.json](v2rayN/singbox_rule_sets.json) and select it as the local custom sing-box rule set in each profile. DNS requires a `proxy` outbound. For 1.14, set `route.default_domain_resolver` to `local` in the host configuration.

## sing-box core

<details>
  <summary><strong>Using Rule-Set (Requires sing-box v1.11–1.13)</strong></summary>

Add the following to your sing-box client configuration:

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
  <summary><strong>Using DB Files</strong></summary>

Add the following to your sing-box client configuration:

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

# :page_with_curl: Categories

## GeoIP
<details>
  <summary><strong>Categories in <code>geoip.db</code></strong></summary>

- Contains IP Addresses of all countries from Maxmind and IP2Location databases.

- `geoip:ir`  
  Contains Iran IP addresses from Maxmind and IP2Location databases, IP addresses of Iranian messengers such as `eitaa`, `rubika`, etc. and IP addresses of `arvancloud`, `derakcloud`, `iranserver` and `parspack` CDNs.

- `geoip:private`  
  Contains a list of local (LAN) IP addresses.

- `geoip:arvancloud`  
  Contains the IP addresses of ArvanCloud.ir CDN. :information_source: Integrated in `geoip:ir` and no longer needed to be written as a separate rule.

- `geoip:derakcloud`  
  Contains the IP addresses of Derak.cloud CDN. :information_source: Integrated in `geoip:ir` and no longer needed to be written as a separate rule.

- `geoip:iranserver`  
  Contains the IP addresses of IranServer.com CDN. :information_source: Integrated in `geoip:ir` and no longer needed to be written as a separate rule.

- `geoip:parspack`  
  Contains the IP addresses of ParsPack.com CDN. :information_source: Integrated in `geoip:ir` and no longer needed to be written as a separate rule.

- `geoip:cloudflare`  
  Contains the IP addresses of Cloudflare CDN.

- `geoip:google`  
  Contains the IP addresses of Google, GoogleCloud and GoogleBot.

- `geoip:amazon`  
  Contains the IP addresses of Amazon and Amazon Web Services (AWS).

- `geoip:microsoft`  
  Contains the IP addresses of Microsoft and Azure Platform.

- `geoip:bing`  
  Contains the IP addresses of Bing and Bingbot.

- `geoip:github`  
  Contains the IP addresses of GitHub.

- `geoip:facebook`  
  Contains the IP addresses of the Meta ecosystem, including Facebook, Instagram and WhatsApp.

- `geoip:twitter`  
  Contains the IP addresses of Twitter (now called X!).

- `geoip:telegram`  
  Contains the IP addresses of Telegram Messenger.

- `geoip:oracle`  
  Contains the IP addresses of Oracle Cloud.

- `geoip:digitalocean`  
  Contains the IP addresses of DigitalOcean-related services.

- `geoip:linode`  
  Contains the IP addresses of Linode-related services.

- `geoip:openai`  
  Contains the IP addresses of OpenAI and ChatGPT.

- `geoip:phishing`  
  Contains Phishing IP addresses.

- `geoip:malware`  
  Contains Active Malware IP addresses.
</details>

<details>
  <summary><strong>Categories in <code>geoip-lite.db</code></strong></summary>

- `geoip:ir`  
  Contains Iran IP addresses from Maxmind and IP2Location databases, IP addresses of Iranian messengers such as `eitaa`, `rubika`, etc. and IP addresses of `arvancloud`, `derakcloud`, `iranserver` and `parspack` CDNs.

- `geoip:private`  
  Contains a list of local (LAN) IP addresses.
</details>

<details>
  <summary><strong>Categories in <code>security-ip.db</code></strong></summary>

- `geoip:phishing`  
  Contains Phishing IP addresses.

- `geoip:malware`  
  Contains Active Malware IP addresses.
</details>

<details>
  <summary><strong>Categories in <code>geoip-services.db</code></strong></summary>

- `geoip:arvancloud`  
  Contains the IP addresses of ArvanCloud.ir CDN.

- `geoip:derakcloud`  
  Contains the IP addresses of Derak.cloud CDN.

- `geoip:iranserver`  
  Contains the IP addresses of IranServer.com CDN.

- `geoip:parspack`  
  Contains the IP addresses of ParsPack.com CDN.

- `geoip:cloudflare`  
  Contains the IP addresses of Cloudflare CDN.

- `geoip:google`  
  Contains the IP addresses of Google, GoogleCloud and GoogleBot.

- `geoip:amazon`  
  Contains the IP addresses of Amazon and Amazon Web Services (AWS).

- `geoip:microsoft`  
  Contains the IP addresses of Microsoft and Azure Platform.

- `geoip:bing`  
  Contains the IP addresses of Bing and Bingbot.

- `geoip:github`  
  Contains the IP addresses of GitHub.

- `geoip:facebook`  
  Contains the IP addresses of the Meta ecosystem, including Facebook, Instagram and WhatsApp.

- `geoip:twitter`  
  Contains the IP addresses of Twitter (now called X!).

- `geoip:telegram`  
  Contains the IP addresses of Telegram Messenger.

- `geoip:oracle`  
  Contains the IP addresses of Oracle Cloud.

- `geoip:digitalocean`  
  Contains the IP addresses of DigitalOcean-related services.

- `geoip:linode`  
  Contains the IP addresses of Linode-related services.

- `geoip:openai`  
  Contains the IP addresses of OpenAI and ChatGPT.
</details>

## GeoSite
<details>
  <summary><strong>Categories in <code>geosite.db</code></strong></summary>

- All categories from [domain-list-community](https://github.com/v2fly/domain-list-community) are supported, plus the following categories:

- `geosite:ir`  
  Includes the same full Iran list and suffix rules in both bundles.

- `geosite:ads`  
  Contains a list of Persian advertisement and tracking domains.

- `geosite:category-ads-all`  
  Contains a curated list of Persian and Foreign advertisement and tracking domains based on multiple sources. It is optimized to have as low as possible false positives while also retaining a small size and efficiency.

- `geosite:malware`  
  Contains a list of active malware domains.

- `geosite:phishing`  
  Contains a list of scam and phishing domains.

- `geosite:cryptominers`  
  Contains a list of cryptocurrency miners that run in the background of a web browser and affect system performance.

- `geosite:social`  
  Contains Domain Addresses of popular social media platforms, including `Facebook`, `Instagram`, `Whatsapp`, `Twitter`, `LinkedIn`, `MySpace`, `Pinterest`, `Tumblr`, `Reddit`, `TikTok`, `clubhouse`.

- `geosite:nsfw`
  Contains a list of porn and gambling websites.
</details>

<details>
  <summary><strong>Categories in <code>geosite-lite.db</code></strong></summary>

- `geosite:ir`  
  Includes the same full Iran list and suffix rules in both bundles.
- `geosite:ads`  
  Contains a list of Persian advertisement and tracking domains.
</details>

<details>
  <summary><strong>Categories in <code>security.db</code></strong></summary>

- `geosite:category-ads-all`  
  Contains a curated list of Persian and Foreign advertisement and tracking domains based on multiple sources. It is optimized to have as low as possible false positives while also retaining a small size and efficiency.

- `geosite:malware`  
  Contains a list of active malware domains.

- `geosite:phishing`  
  Contains a list of scam and phishing domains.

- `geosite:cryptominers`  
  Contains a list of cryptocurrency miners that run in the background of a web browser and affect system performance.
</details>

# :information_desk_person: How is this made?

The converter checks SHA-256 for each input from one [V2Ray fork release](https://github.com/FDeghy/Iran-v2ray-rules). SRS uses DAT to preserve overlapping IP memberships. Legacy GeoIP follows MMDB precedence. Build in a clean checkout with Go, Python 3, Bash and an authenticated GitHub CLI.

```bash
go test ./...
bash scripts/download.sh
go run .
bash scripts/package.sh
(cd rule-set && sha256sum -c SHA256SUMS)
```

# :handshake: Contribution

All contributions are welcome and appreciated. You can contribute to this project in 2 ways:

1. Contribute to its upstream sources  
   Do you know a Domain that should be bypassed? report it to [Iran Hosted Domains](https://github.com/FDeghy/iran-hosted-domains)<br>
   Do you know a Persian advertisement domain that should be blocked or a false positive? report it to [PersianBlocker](https://github.com/PersianBlocker/PersianBlocker)<br>
   Do you know... OK, you got the idea!
2. Contribute directly to this project  
   Report issues, open pull requests, suggest new sources or categories or any idea, in general, to make this repository more useful for everyone.

:raising_hand_man: Also one more thing, if this repository was useful to you, kindly leave a :star: up there so this project can be seen by more people.

# :copyright: License

This project, except for upstream sources, is licensed under the GNU GPLv3 License - see the [LICENSE](LICENSE) file for details.

All rights are reserved for All upstream sources used in this project according to their respective licenses. Please refer to [Sources](#sources) section for more details.

# :package: Sources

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

# :warning: Disclaimer

This repository is not affiliated, associated, authorized, endorsed by, or in any way officially connected to any of the aforementioned resources, websites, services, or any entity to which this may concern, in any way.  
The data in this repository is gathered from publicly available resources and is provided as-is, intended for informational purposes only with no guarantee of accuracy, liability or availability We are not responsible for any harm or damage that may arise from using the data in this repository. Please do your research before using any data from this repository.

# :pray: Special Thanks

- All maintainers that are mentioned in this project.
- [Chocolate4U](https://github.com/Chocolate4U/Iran-sing-box-rules)
- [Project S](https://github.com/SagerNet)
