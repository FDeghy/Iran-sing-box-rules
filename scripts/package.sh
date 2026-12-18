#!/usr/bin/env bash
set -euo pipefail

for category in geoip-{ir,private,cdn,malware,phishing} \
    geosite-{ir,category-ir,ir-domains,sanctioned,ads,category-ads-all,phishing,malware,cryptominers,social,nsfw}; do
    test -s "rule-set/$category.srs"
done
(cd rule-set && sha256sum ./*.srs > SHA256SUMS)
python -m zipfile -c release/rule-set.zip examples/local.json rule-set
python -m zipfile -t release/rule-set.zip
cd release
for db in {geoip,geosite}.{db,dat}; do
    gzip -6 -n -c "$db" > "$db.gz"
    gzip -dc "$db.gz" | cmp - "$db"
done
for file in rule-set.zip {geoip,geoip-lite,geoip-services,security-ip,cdn-ip,geosite,geosite-ir,geosite-lite,security}.db \
    {geoip,geosite,geosite-ir}.dat {geoip,geosite}.{db,dat}.gz; do
    test -s "$file"
    sha256sum "$file" > "$file.sha256sum"
done
sha256sum --check ./*.sha256sum
