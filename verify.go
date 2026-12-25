package main

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"syscall"
)

//go:embed public.txt
var trust string

const channel = "dagarxji/retro-usb-updates"
const limit = 128 << 20

var managed = []string{"PLAY.exe", "Runtime/Lounge.exe", "Runtime/_internal/Main.qml", "Runtime/_internal/base_library.zip"}

const inventory = "Setup/Approved.json"
const signature = "Setup/Approved.sig"
const receipt = "Setup/RetroUSB-release.json"

type envelope struct{ Payload, Signature []byte }
type release struct {
	Channel           string
	Build             int
	Size              int
	SHA256, Inventory string
}
type entry struct {
	Path, SHA256 string
	Bytes        int
}
type files map[string][]byte

func key() *rsa.PublicKey {
	b, e := base64.StdEncoding.DecodeString(strings.TrimSpace(trust))
	must(e)
	k, e := x509.ParsePKCS1PublicKey(b)
	must(e)
	return k
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func hash(b []byte) string { return fmt.Sprintf("%X", sha256.Sum256(b)) }
func verify(k *rsa.PublicKey, b, s []byte) error {
	d := sha256.Sum256(b)
	return rsa.VerifyPKCS1v15(k, crypto.SHA256, d[:], s)
}
func parse(k *rsa.PublicKey, b []byte) (r release, e error) {
	var m envelope
	if json.Unmarshal(b, &m) != nil || verify(k, m.Payload, m.Signature) != nil || json.Unmarshal(m.Payload, &r) != nil || r.Channel != channel || r.Build <= 2 || r.Size <= 0 || r.Size > limit || len(r.SHA256) != 64 || len(r.Inventory) != 64 {
		return r, errors.New("Untrusted update notice. No update applied.")
	}
	return r, nil
}
func bounded(src io.Reader, n int) ([]byte, error) {
	b, e := io.ReadAll(io.LimitReader(src, int64(n)+1))
	if len(b) > n {
		return nil, errors.New("Unexpected file size")
	}
	return b, e
}
func read(p string, n int) ([]byte, error) {
	f, e := os.Open(p)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	return bounded(f, n)
}
func unpack(b []byte) (files, error) {
	z, e := zip.NewReader(bytes.NewReader(b), int64(len(b)))
	if e != nil {
		return nil, e
	}
	allowed := map[string]bool{signature: true}
	for _, p := range managed {
		allowed[p] = true
	}
	if len(z.File) != len(allowed) {
		return nil, errors.New("Wrong update contents")
	}
	out := files{}
	left := limit
	for _, f := range z.File {
		if !allowed[f.Name] || !f.Mode().IsRegular() {
			return nil, errors.New("Unexpected package entry")
		}
		delete(allowed, f.Name)
		s, e := f.Open()
		if e != nil {
			return nil, e
		}
		d, e := bounded(s, left)
		s.Close()
		if e != nil || len(d) == 0 {
			return nil, errors.New("Damaged package")
		}
		left -= len(d)
		out[f.Name] = d
	}
	return out, nil
}

// Keep every byte of the private library inventory local. Only rewrite the
// size and digest of the four fixed desktop player entries.
func revise(b []byte, f files) ([]byte, error) {
	var records []json.RawMessage
	if e := json.Unmarshal(b, &records); e != nil {
		return nil, e
	}
	count := map[string]int{}
	for _, raw := range records {
		var row entry
		if e := json.Unmarshal(raw, &row); e != nil {
			return nil, e
		}
		p := strings.ReplaceAll(row.Path, "\\", "/")
		for _, target := range managed {
			if p == target {
				count[p]++
				d := f[p]
				if len(d) == 0 {
					return nil, errors.New("Missing software")
				}
				old := fmt.Sprintf("\"Bytes\":%d", row.Bytes)
				next := fmt.Sprintf("\"Bytes\":%d", len(d))
				newer := bytes.Replace(raw, []byte(old), []byte(next), 1)
				newer = bytes.Replace(newer, []byte(row.SHA256), []byte(hash(d)), 1)
				b = bytes.Replace(b, raw, newer, 1)
			}
		}
	}
	for _, p := range managed {
		if count[p] != 1 {
			return nil, errors.New("Incompatible library format")
		}
	}
	return b, nil
}
func safe(root, p string) error {
	current := root
	for _, part := range append([]string{""}, strings.Split(p, "/")...) {
		current = filepath.Join(current, part)
		ptr, e := syscall.UTF16PtrFromString(current)
		if e != nil {
			return e
		}
		a, e := syscall.GetFileAttributes(ptr)
		if os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return e
		}
		if a&syscall.FILE_ATTRIBUTE_REPARSE_POINT != 0 {
			return errors.New("Linked folders are unsupported")
		}
	}
	return nil
}
func current(root string, k *rsa.PublicKey) (int, []byte, error) {
	for _, p := range paths() {
		if e := safe(root, p); e != nil {
			return 0, nil, e
		}
	}
	b, e := read(filepath.Join(root, inventory), 16<<20)
	if e != nil {
		return 0, nil, e
	}
	s, e := read(filepath.Join(root, signature), 4096)
	if e != nil || verify(k, b, s) != nil {
		return 0, nil, errors.New("The installed inventory could not be verified")
	}
	f := files{}
	for _, p := range managed {
		d, e := read(filepath.Join(root, p), limit)
		if e != nil {
			return 0, nil, e
		}
		f[p] = d
	}
	same, e := revise(b, f)
	if e != nil || !bytes.Equal(same, b) {
		return 0, nil, errors.New("Player files differ from their signed inventory")
	}
	m, e := read(filepath.Join(root, receipt), 65536)
	if os.IsNotExist(e) {
		if hash(f["PLAY.exe"]) != "435C69FFBA2F945B7FE6555378CF47E52FBBCA3BAA1C2C77FBB6BD4F1654622C" {
			return 0, nil, errors.New("This is not the supported desktop Build 2 installation")
		}
		return 2, b, nil
	}
	if e != nil {
		return 0, nil, e
	}
	r, e := parse(k, m)
	if e != nil || r.Inventory != hash(b) {
		return 0, nil, errors.New("Release record mismatch")
	}
	return r.Build, b, nil
}
func paths() []string { return append(append([]string{}, managed...), inventory, signature, receipt) }
func prepare(k *rsa.PublicKey, build int, old, notice, pkg []byte) (files, error) {
	r, e := parse(k, notice)
	if e != nil {
		return nil, e
	}
	if r.Build <= build || len(pkg) != r.Size || hash(pkg) != r.SHA256 {
		return nil, errors.New("Outdated or damaged download")
	}
	f, e := unpack(pkg)
	if e != nil {
		return nil, e
	}
	b, e := revise(old, f)
	if e != nil {
		return nil, e
	}
	if hash(b) != r.Inventory || verify(k, b, f[signature]) != nil {
		return nil, errors.New("Update does not match this library. Contact the drive owner.")
	}
	f[inventory] = b
	f[receipt] = notice
	return f, nil
}
