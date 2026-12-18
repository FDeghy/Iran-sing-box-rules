// Tag handling adapted from Chocolate4U/sing-geosite.
// Copyright (C) 2022 nekohasekai, GPL-3.0-or-later.
package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/sagernet/sing-box/common/geosite"
	"github.com/sagernet/sing-box/option"
	pb "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
)

type sites map[string][]geosite.Item

func domainItems(d *pb.Domain) ([]geosite.Item, error) {
	if d.Value == "" {
		return nil, fmt.Errorf("empty domain")
	}
	item := geosite.Item{Value: d.Value}
	switch d.Type {
	case pb.Domain_Full:
		item.Type = geosite.RuleTypeDomain
	case pb.Domain_Plain:
		item.Type = geosite.RuleTypeDomainKeyword
	case pb.Domain_Regex:
		item.Type = geosite.RuleTypeDomainRegex
	case pb.Domain_RootDomain:
		suffix := geosite.Item{Type: geosite.RuleTypeDomainSuffix, Value: "." + d.Value}
		if !strings.Contains(d.Value, ".") {
			return []geosite.Item{suffix}, nil
		}
		return []geosite.Item{{Type: geosite.RuleTypeDomain, Value: d.Value}, suffix}, nil
	default:
		return nil, fmt.Errorf("unsupported domain type %d", d.Type)
	}
	return []geosite.Item{item}, nil
}

func parseSites(list *pb.GeoSiteList) (sites, error) {
	data := sites{}
	for _, group := range list.Entry {
		code := strings.ToLower(group.CountryCode)
		if code == "" || data[code] != nil {
			return nil, fmt.Errorf("invalid or duplicate site category %q", code)
		}
		last := code[strings.LastIndexByte(code, '-')+1:]
		excluded := map[geosite.Item]bool{}
		for _, domain := range group.Domain {
			items, err := domainItems(domain)
			if err != nil {
				return nil, err
			}
			data[code] = append(data[code], items...)
			for _, attr := range domain.Attribute {
				tag := strings.ToLower(attr.Key)
				switch {
				case tag == last:
					continue
				case tag == "!"+last || last == "!"+tag:
					for _, item := range items {
						excluded[item] = true
					}
				default:
					key := code + "@" + tag
					data[key] = append(data[key], items...)
				}
			}
		}
		if len(excluded) > 0 {
			data[code] = slices.DeleteFunc(data[code], func(item geosite.Item) bool { return excluded[item] })
		}
	}
	// Preserve the combined CN category only in bundles containing CN.
	if len(data["cn"]) > 0 {
		for key, items := range data {
			if strings.HasPrefix(key, "category-") && strings.HasSuffix(key, "@cn") {
				data["cn"] = append(data["cn"], items...)
			}
		}
	}
	for key, items := range data {
		slices.SortFunc(items, func(a, b geosite.Item) int {
			if a.Type != b.Type {
				return int(a.Type) - int(b.Type)
			}
			return strings.Compare(a.Value, b.Value)
		})
		data[key] = slices.Compact(items)
	}
	return data, nil
}

// Legacy databases split a root into an exact name and a dotted suffix.
// SRS v2 stores both in one entry. Only omit names covered at a DNS label boundary.
func siteRule(items []geosite.Item) option.DefaultHeadlessRule {
	rule := geosite.Compile(items)
	roots := make(map[string]bool, len(rule.DomainSuffix))
	for _, suffix := range rule.DomainSuffix {
		roots[strings.TrimPrefix(suffix, ".")] = true
	}
	covered := func(name string) bool {
		for {
			_, parent, ok := strings.Cut(name, ".")
			if !ok {
				return false
			}
			if roots[parent] {
				return true
			}
			name = parent
		}
	}
	rule.Domain = slices.DeleteFunc(rule.Domain, func(name string) bool { return (roots[name] && strings.Contains(name, ".")) || covered(name) })
	suffixes := rule.DomainSuffix[:0]
	for _, suffix := range rule.DomainSuffix {
		name := strings.TrimPrefix(suffix, ".")
		if covered(name) {
			continue
		}
		// A single-label suffix such as .ir must not match the bare label.
		if strings.Contains(name, ".") {
			suffix = name
		}
		suffixes = append(suffixes, suffix)
	}
	return option.DefaultHeadlessRule{
		Domain: rule.Domain, DomainSuffix: suffixes,
		DomainKeyword: rule.DomainKeyword, DomainRegex: rule.DomainRegex,
	}
}

// Keep the full DAT usable as a drop-in geosite.dat, including geosite:ir-domains.
func includeExact(full, iran *pb.GeoSiteList) error {
	for _, group := range iran.Entry {
		if !strings.EqualFold(group.CountryCode, "ir-domains") {
			continue
		}
		for i, existing := range full.Entry {
			if strings.EqualFold(existing.CountryCode, "ir-domains") {
				full.Entry[i] = group
				return nil
			}
		}
		full.Entry = append(full.Entry, group)
		return nil
	}
	return fmt.Errorf("missing ir-domains in geosite-ir.dat")
}

func siteBundle(name, required string) error {
	var list pb.GeoSiteList
	if err := decode(name+".dat", &list); err != nil {
		return err
	}
	if name == "geosite" {
		var iran pb.GeoSiteList
		if err := decode("geosite-ir.dat", &iran); err != nil {
			return err
		}
		if err := includeExact(&list, &iran); err != nil {
			return err
		}
	}
	data, err := parseSites(&list)
	if err != nil {
		return err
	}
	for _, code := range strings.Fields(required) {
		if len(data[code]) == 0 {
			return fmt.Errorf("%s: missing %s", name, code)
		}
	}
	for _, item := range data["ir-domains"] {
		if item.Type != geosite.RuleTypeDomain || !strings.Contains(item.Value, ".") {
			return fmt.Errorf("invalid exact Iran rule %q", item.Value)
		}
	}
	if name == "geosite" || name == "geosite-ir" {
		if err := writeDAT(name, &list); err != nil {
			return err
		}
	}
	var buf bytes.Buffer
	if err := geosite.Write(&buf, data); err != nil {
		return err
	}
	if err := os.WriteFile("release/"+name+".db", buf.Bytes(), 0644); err != nil {
		return err
	}
	switch name {
	case "geosite-ir":
		data = sites{"ir-domains": data["ir-domains"]}
	case "geosite":
		delete(data, "ir-domains") // The dedicated Iran bundle owns the exact list.
	default:
		return nil
	}
	for code, items := range data {
		if len(items) == 0 {
			continue
		}
		err := writeRules("geosite-"+code, siteRule(items))
		if err != nil {
			return err
		}
	}
	return nil
}

func buildSites() error {
	for name, required := range map[string]string{
		"geosite":      "ir category-ir ads category-ads-all malware phishing cryptominers social nsfw sanctioned",
		"geosite-ir":   "ir category-ir ir-domains sanctioned",
		"geosite-lite": "ir category-ir ads",
		"security":     "category-ads-all malware phishing cryptominers",
	} {
		if err := siteBundle(name, required); err != nil {
			return err
		}
	}
	return nil
}
