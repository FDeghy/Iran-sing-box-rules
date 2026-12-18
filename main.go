package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/sagernet/sing-box/common/srs"
	C "github.com/sagernet/sing-box/constant"
	"github.com/sagernet/sing-box/option"
	"google.golang.org/protobuf/proto"
)

func verified(name string) ([]byte, error) {
	path := filepath.Join("input", name)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	sum, err := os.ReadFile(path + ".sha256sum")
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || strings.TrimSpace(string(sum)) != fmt.Sprintf("%x  %s", sha256.Sum256(data), name) {
		return nil, fmt.Errorf("%s: empty or SHA-256 mismatch", name)
	}
	return data, nil
}

func decode(name string, message proto.Message) error {
	data, err := verified(name)
	if err != nil {
		return err
	}
	return proto.Unmarshal(data, message)
}

// Use V2Fly's official protobuf messages so attributes and all CIDR memberships survive.
func writeDAT(name string, message proto.Message) error {
	data, err := proto.MarshalOptions{Deterministic: true}.Marshal(message)
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join("release", name+".dat"), data, 0644)
}

var safeName = regexp.MustCompile("^[a-z0-9_@.!+-]+$")

func writeRules(name string, rule option.DefaultHeadlessRule) error {
	if !safeName.MatchString(name) {
		return fmt.Errorf("invalid category %q", name)
	}
	set := option.PlainRuleSet{Rules: []option.HeadlessRule{{Type: C.RuleTypeDefault, DefaultOptions: rule}}}
	var data bytes.Buffer
	// The official compiler targets v2 for domain and IP rules, including compact root suffixes.
	if err := srs.Write(&data, set, C.RuleSetVersion2); err != nil {
		return err
	}
	if _, err := srs.Read(bytes.NewReader(data.Bytes()), false); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	return os.WriteFile(filepath.Join("rule-set", name+".srs"), data.Bytes(), 0644)
}

func main() {
	for _, dir := range []string{"release", "rule-set"} {
		if err := os.Mkdir(dir, 0755); err != nil {
			log.Fatal(err)
		}
	}
	if err := buildIP(); err != nil {
		log.Fatal(err)
	}
	if err := buildSites(); err != nil {
		log.Fatal(err)
	}
}
