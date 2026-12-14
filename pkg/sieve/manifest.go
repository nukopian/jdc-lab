package sieve

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// ManifestFile is the name of the manifest in an artefact's folder: a
// checksum and a file a line, as sha256sum and shasum -a 256 write
// them.
const ManifestFile = "SHA256SUMS"

// Checked checks the files in dir against its manifest, and gives the
// checksum the manifest has for each, by name. A file missing, the
// manifest included, is ArtefactMissing; one whose checksum differs is
// ChecksumMismatch. Each of want must be in the manifest.
func Checked(dir string, want ...string) (map[string]string, error) {
	path := filepath.Join(dir, ManifestFile)
	f, err := os.Open(path)
	if err != nil {
		return nil, ArtefactMissing.Wrap(err, path, err)
	}
	defer f.Close()
	sums := map[string]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		sum, name, ok := strings.Cut(sc.Text(), "  ")
		if !ok {
			return nil, ArtefactMissing.With(path, fmt.Errorf("%q isn't a checksum and a file", sc.Text()))
		}
		sums[strings.TrimPrefix(name, "*")] = sum
	}
	if err := sc.Err(); err != nil {
		return nil, ArtefactMissing.Wrap(err, path, err)
	}
	for _, name := range want {
		if _, ok := sums[name]; !ok {
			return nil, ArtefactMissing.With(filepath.Join(dir, name), fmt.Errorf("not in %s", ManifestFile))
		}
	}
	for name, sum := range sums {
		got, err := checksum(filepath.Join(dir, name))
		if err != nil {
			return nil, ArtefactMissing.Wrap(err, filepath.Join(dir, name), err)
		}
		if got != sum {
			return nil, ChecksumMismatch.With(filepath.Join(dir, name), got, sum)
		}
	}
	return sums, nil
}

func checksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
