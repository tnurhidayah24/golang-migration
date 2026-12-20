package migration

import (
	"crypto/sha256"
	"fmt"
	"io/fs"
	"strings"
)

// Pin the pre-checksum baseline independently of the database being upgraded.
var legacyHashes = map[string]string{
	"table/001_baseline.up.sql":       "00eaebe990a8a16da45659c22def521d8dd96741eae9b9ae9ef7586b13f271a6",
	"view/001_testing.sql":            "4f06a51d2706fcc87ab34538dfed8aa4cdc54c83fbfdb8b2e8937897b445beb9",
	"table/002_testing_type.up.sql":   "4c20d017323d08f5b8736fd76b3d03dd28d6ddc2dddc41636c23295e5a8ab397",
	"table/002_testing_type.down.sql": "3ec3602b58a7c1906c8aae83c33b01a2b45b51b9ce0a2b2d5c5730d4f0ecca81",
}

func fingerprint(src fs.FS, s *step) error {
	h := sha256.New()
	for _, p := range append(s.up, s.down) {
		if p == "" {
			continue
		}
		data, err := fs.ReadFile(src, p)
		if err != nil {
			return err
		}
		sql := strings.ReplaceAll(string(data), "\r\n", "\n")
		if expected, ok := legacyHashes[p]; ok && fmt.Sprintf("%x", sha256.Sum256([]byte(sql))) != expected {
			return fmt.Errorf("legacy checksum mismatch: %s", p)
		}
		nonempty := false
		for _, line := range strings.Split(sql, "\n") {
			line = strings.TrimSpace(line)
			if line != "" && !strings.HasPrefix(line, "--") {
				nonempty = true
				break
			}
		}
		if !nonempty {
			return fmt.Errorf("empty migration: %s (finish SQL before applying)", p)
		}
		fmt.Fprintf(h, "%s\x00%s\x00", p, sql)
	}
	s.checksum = fmt.Sprintf("%x", h.Sum(nil))
	return nil
}
