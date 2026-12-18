// Legacy database conversion adapted from Chocolate4U/sing-geoip.
// Copyright (C) 2022 nekohasekai, GPL-3.0-or-later.
package main

import (
	"bytes"
	"cmp"
	"fmt"
	"maps"
	"net"
	"net/netip"
	"os"
	"slices"
	"strings"

	"github.com/maxmind/mmdbwriter"
	"github.com/maxmind/mmdbwriter/mmdbtype"
	"github.com/oschwald/geoip2-golang"
	"github.com/oschwald/maxminddb-golang"
	"github.com/sagernet/sing-box/option"
	pb "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
)

// Keep the upstream MMDB priority for overlapping networks in single-label databases.
func ipDatabase(input, output string) error {
	data, err := verified(input)
	if err != nil {
		return err
	}
	db, err := maxminddb.FromBytes(data)
	if err != nil {
		return err
	}
	defer db.Close()
	codes := map[string]bool{}
	networks := db.Networks(maxminddb.SkipAliasedNetworks)
	type entry struct {
		network *net.IPNet
		code    string
	}
	entries := []entry{}
	for networks.Next() {
		var record geoip2.Enterprise
		network, err := networks.Network(&record)
		if err != nil {
			return err
		}
		code := strings.ToLower(cmp.Or(
			record.Country.IsoCode,
			record.RegisteredCountry.IsoCode,
			record.RepresentedCountry.IsoCode,
			record.Continent.Code,
		))
		if code == "" {
			continue
		}
		codes[code] = true
		entries = append(entries, entry{network: network, code: code})
	}
	if err := networks.Err(); err != nil {
		return err
	}
	if len(entries) == 0 {
		return fmt.Errorf("empty %s", input)
	}
	tree, err := mmdbwriter.New(mmdbwriter.Options{
		DatabaseType: "sing-geoip", Languages: slices.Sorted(maps.Keys(codes)),
		IPVersion: int(db.Metadata.IPVersion), RecordSize: int(db.Metadata.RecordSize),
		DisableIPv4Aliasing: true, IncludeReservedNetworks: true,
	})
	if err != nil {
		return err
	}
	for _, item := range entries {
		if err := tree.Insert(item.network, mmdbtype.String(item.code)); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	if _, err := tree.WriteTo(&buf); err != nil {
		return err
	}
	return os.WriteFile("release/"+output+".db", buf.Bytes(), 0644)
}

func prefixes(group *pb.GeoIP) ([]string, error) {
	if group.InverseMatch || len(group.Cidr) == 0 {
		return nil, fmt.Errorf("empty or inverted %s", group.CountryCode)
	}
	result := make([]string, 0, len(group.Cidr))
	for _, block := range group.Cidr {
		addr, ok := netip.AddrFromSlice(block.Ip)
		if !ok || block.Prefix > uint32(addr.BitLen()) {
			return nil, fmt.Errorf("invalid CIDR in %s", group.CountryCode)
		}
		prefix := netip.PrefixFrom(addr, int(block.Prefix))
		if prefix != prefix.Masked() {
			return nil, fmt.Errorf("host bits in %s", prefix)
		}
		result = append(result, prefix.String())
	}
	return result, nil
}

func buildIP() error {
	// DAT retains all memberships, including individual providers within the CDN aggregate.
	var list pb.GeoIPList
	if err := decode("geoip.dat", &list); err != nil {
		return err
	}
	seen := map[string]bool{}
	for _, group := range list.Entry {
		code := strings.ToLower(group.CountryCode)
		if code == "" || seen[code] {
			return fmt.Errorf("invalid or duplicate IP category %q", code)
		}
		seen[code] = true
		cidrs, err := prefixes(group)
		if err != nil {
			return err
		}
		if err := writeRules("geoip-"+code, option.DefaultHeadlessRule{IPCIDR: cidrs}); err != nil {
			return err
		}
	}
	for _, code := range strings.Fields("ir private malware phishing cdn akamai bunnycdn arvancloud derakcloud iranserver parspack") {
		if !seen[code] {
			return fmt.Errorf("missing IP category %s", code)
		}
	}
	if err := writeDAT("geoip", &list); err != nil {
		return err
	}
	for input, output := range map[string]string{
		"Country.mmdb": "geoip", "Country-lite.mmdb": "geoip-lite", "Services.mmdb": "geoip-services",
		"Security-ip.mmdb": "security-ip", "CDN.mmdb": "cdn-ip",
	} {
		if err := ipDatabase(input, output); err != nil {
			return fmt.Errorf("%s: %w", input, err)
		}
	}
	return nil
}
