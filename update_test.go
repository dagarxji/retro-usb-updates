package main

import (
	"archive/zip"
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func check(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func encode(v any) []byte { b, e := json.Marshal(v); must(e); return b }
func sign(k *rsa.PrivateKey, b []byte) []byte {
	h := sha256.Sum256(b)
	s, e := rsa.SignPKCS1v15(rand.Reader, k, crypto.SHA256, h[:])
	must(e)
	return s
}
func fixture(k *rsa.PrivateKey, v int) (files, []byte) {
	rows := []entry{{"Games\\private-example", hash([]byte("example")), 7}}
	f := files{}
	for _, p := range managed {
		b := append([]byte(p), byte(v))
		f[p] = b
		rows = append(rows, entry{strings.ReplaceAll(p, "/", "\\"), hash(b), len(b)})
	}
	f[inventory] = encode(rows)
	f[signature] = sign(k, f[inventory])
	var buf bytes.Buffer
	w := zip.NewWriter(&buf)
	for _, p := range append([]string{signature}, managed...) {
		a, e := w.Create(p)
		must(e)
		_, e = a.Write(f[p])
		must(e)
	}
	must(w.Close())
	b := encode(release{channel, v, buf.Len(), hash(buf.Bytes()), hash(f[inventory])})
	f[receipt] = encode(envelope{b, sign(k, b)})
	return f, buf.Bytes()
}
func TestUpdate(t *testing.T) {
	k, e := rsa.GenerateKey(rand.Reader, 2048)
	check(t, e)
	pk := &k.PublicKey
	old, _ := fixture(k, 3)
	next, z := fixture(k, 7)
	f, e := prepare(pk, 3, old[inventory], next[receipt], z)
	check(t, e)
	if _, e = prepare(pk, 7, old[inventory], next[receipt], z); e == nil {
		t.Fatal("replay")
	}
	if _, e = prepare(pk, 3, old[inventory], append(next[receipt], 1), z); e == nil {
		t.Fatal("invalid notice")
	}
	if _, e = prepare(pk, 3, old[inventory], next[receipt], z[1:]); e == nil {
		t.Fatal("corrupt archive")
	}
	if _, e = prepare(pk, 3, bytes.ReplaceAll(old[inventory], []byte("private-example"), []byte("other")), next[receipt], z); e == nil {
		t.Fatal("wrong library")
	}
	for fail := -1; fail < len(paths()); fail++ {
		root := filepath.Join(t.TempDir(), "USB-Ready")
		check(t, snapshot(root, old))
		save := filepath.Join(root, "Saves", "progress")
		check(t, put(save, []byte("safe")))
		e = apply(root, pk, f, 7, func(i int) error {
			if i == fail {
				return errors.New("interrupted")
			}
			return nil
		})
		if (fail < 0) != (e == nil) {
			t.Fatalf("step %d: %v", fail, e)
		}
		n, _, e := current(root, pk)
		check(t, e)
		if (fail < 0 && n != 7) || (fail >= 0 && n != 3) {
			t.Fatal("wrong version", fail, n)
		}
		b, e := os.ReadFile(save)
		check(t, e)
		if string(b) != "safe" {
			t.Fatal("save")
		}
	}
	root := filepath.Join(t.TempDir(), "USB-Ready")
	check(t, snapshot(root, old))
	work := filepath.Join(filepath.Dir(root), pending)
	check(t, snapshot(filepath.Join(work, "previous"), old))
	check(t, os.WriteFile(filepath.Join(root, managed[0]), []byte("interrupted"), 0600))
	check(t, recoverPending(root, pk))
	n, _, e := current(root, pk)
	check(t, e)
	if n != 3 {
		t.Fatal("recovery")
	}
}
func TestRejectExtra(t *testing.T) {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, p := range []string{"PLAY.exe", "../Saves/test", signature, managed[1], managed[2]} {
		f, e := w.Create(p)
		check(t, e)
		_, e = f.Write([]byte("x"))
		check(t, e)
	}
	check(t, w.Close())
	if _, e := unpack(b.Bytes()); e == nil {
		t.Fatal("unexpected file")
	}
}
func TestInstalled(t *testing.T) {
	root := os.Getenv("RETROUSB_TEST_ROOT")
	if root == "" {
		t.Skip("set RETROUSB_TEST_ROOT to inspect a local installation")
	}
	n, _, e := current(root, key())
	check(t, e)
	t.Logf("Verified signed desktop build %d", n)
}
func TestPublicFeed(t *testing.T) {
	if os.Getenv("RETROUSB_ONLINE_TEST") != "1" {
		t.Skip("online check disabled")
	}
	b, e := get(feed, 65536)
	check(t, e)
	if strings.TrimSpace(string(b)) == "{}" {
		t.Log("Public channel reachable, no release")
		return
	}
	r, e := parse(key(), b)
	check(t, e)
	t.Logf("Verified Build %d notice", r.Build)
}
