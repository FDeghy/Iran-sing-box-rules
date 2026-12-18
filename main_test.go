package main

import (
	"crypto/sha256"
	"fmt"
	"os"
	"slices"
	"testing"

	"github.com/sagernet/sing-box/common/geosite"
	"github.com/sagernet/sing-box/common/srs"
	"github.com/sagernet/sing-box/option"
	pb "github.com/v2fly/v2ray-core/v5/app/router/routercommon"
	"google.golang.org/protobuf/proto"
)

func TestSiteBundle(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, dir := range []string{"input", "release", "rule-set"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			t.Fatal(err)
		}
	}
	list := &pb.GeoSiteList{Entry: []*pb.GeoSite{
		{CountryCode: "IR", Domain: []*pb.Domain{{Type: pb.Domain_RootDomain, Value: "ir"}}},
		{CountryCode: "IR-DOMAINS", Domain: []*pb.Domain{
			{Type: pb.Domain_Full, Value: "example.ir"},
			{Type: pb.Domain_Full, Value: "www.example.ir"},
		}},
	}}
	data, err := proto.Marshal(list)
	if err != nil {
		t.Fatal(err)
	}
	const file = "input/geosite-ir.dat"
	if err := os.WriteFile(file, data, 0644); err != nil {
		t.Fatal(err)
	}
	sum := fmt.Sprintf("%x  geosite-ir.dat\n", sha256.Sum256(data))
	if err := os.WriteFile(file+".sha256sum", []byte(sum), 0644); err != nil {
		t.Fatal(err)
	}
	if err := siteBundle("geosite-ir", "ir ir-domains"); err != nil {
		t.Fatal(err)
	}
	reader, codes, err := geosite.Open("release/geosite-ir.db")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Upstream().(*os.File).Close()
	items, err := reader.Read("ir-domains")
	if err != nil || len(items) != 2 {
		t.Fatalf("exact rules: %v, %v", items, err)
	}
	if len(codes) != 2 {
		t.Fatalf("unexpected categories %v", codes)
	}
	f, err := os.Open("rule-set/geosite-ir-domains.srs")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	set, err := srs.Read(f, false)
	if err != nil {
		t.Fatal(err)
	}
	if set.Version != 2 {
		t.Fatalf("SRS version %d", set.Version)
	}
	matcher := set.Options.Rules[0].DefaultOptions.DomainMatcher
	for host, want := range map[string]bool{"example.ir": true, "www.example.ir": true, "other.example.ir": false, "other.ir": false} {
		if matcher.Match(host) != want {
			t.Errorf("%s: expected match=%v", host, want)
		}
	}
	if err := siteBundle("geosite-ir", "sanctioned"); err == nil {
		t.Error("accepted missing category")
	}
	if err := os.WriteFile(file, []byte("corrupt"), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := verified("geosite-ir.dat"); err == nil {
		t.Error("accepted tampered data")
	}
}

func TestPrefixes(t *testing.T) {
	for _, test := range []struct {
		block *pb.CIDR
		want  string
	}{
		{&pb.CIDR{Ip: []byte{192, 0, 2, 0}, Prefix: 24}, "192.0.2.0/24"},
		{&pb.CIDR{Ip: make([]byte, 16), Prefix: 128}, "::/128"},
		{&pb.CIDR{Ip: []byte{192, 0, 2, 1}, Prefix: 24}, ""},
		{&pb.CIDR{Ip: make([]byte, 4), Prefix: 33}, ""},
		{&pb.CIDR{Ip: make([]byte, 5)}, ""},
	} {
		got, err := prefixes(&pb.GeoIP{Cidr: []*pb.CIDR{test.block}})
		if (err != nil) != (test.want == "") || err == nil && got[0] != test.want {
			t.Errorf("%v: got %v, %v", test.block, got, err)
		}
	}
}

func TestInvalidRules(t *testing.T) {
	if _, err := domainItems(&pb.Domain{Type: 99, Value: "test"}); err == nil {
		t.Error("accepted unknown domain rule")
	}
	if err := writeRules("../outside", option.DefaultHeadlessRule{}); err == nil {
		t.Error("accepted unsafe path")
	}
}

func TestCompactSiteRule(t *testing.T) {
	list := &pb.GeoSiteList{Entry: []*pb.GeoSite{{CountryCode: "IR", Domain: []*pb.Domain{
		{Type: pb.Domain_RootDomain, Value: "ir"},
		{Type: pb.Domain_RootDomain, Value: "example.ir"},
		{Type: pb.Domain_RootDomain, Value: "example.com"},
		{Type: pb.Domain_Full, Value: "only.example.com"},
		{Type: pb.Domain_Full, Value: "notexample.com"},
	}}}}
	sites, err := parseSites(list)
	if err != nil {
		t.Fatal(err)
	}
	rule := siteRule(sites["ir"])
	if !slices.Equal(rule.Domain, []string{"notexample.com"}) || !slices.Equal(rule.DomainSuffix, []string{"example.com", ".ir"}) {
		t.Fatalf("domains %v, suffixes %v", rule.Domain, rule.DomainSuffix)
	}
}

func TestExactCategoryInFullDAT(t *testing.T) {
	t.Chdir(t.TempDir())
	if err := os.Mkdir("release", 0755); err != nil {
		t.Fatal(err)
	}
	full := &pb.GeoSiteList{Entry: []*pb.GeoSite{{CountryCode: "IR"}}}
	if err := includeExact(full, &pb.GeoSiteList{}); err == nil {
		t.Fatal("accepted missing exact list")
	}
	iran := &pb.GeoSiteList{Entry: []*pb.GeoSite{{CountryCode: "IR-DOMAINS", Domain: []*pb.Domain{
		{Type: pb.Domain_Full, Value: "example.ir"},
	}}}}
	for range 2 {
		if err := includeExact(full, iran); err != nil {
			t.Fatal(err)
		}
	}
	if err := writeDAT("geosite", full); err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile("release/geosite.dat")
	if err != nil {
		t.Fatal(err)
	}
	var result pb.GeoSiteList
	if err := proto.Unmarshal(raw, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Entry) != 2 || result.Entry[0].CountryCode != "IR" || !proto.Equal(result.Entry[1], iran.Entry[0]) {
		t.Fatalf("unexpected DAT contents: %v", &result)
	}
}
