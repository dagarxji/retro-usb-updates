package main

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// Explicit owner-only preview. Outputs are outside the source tree. Nothing
// gets published or signed here. A human must review all four binaries.
func TestPrepareRelease(t *testing.T) {
	target := os.Getenv("RETROUSB_TARGET")
	if target == "" {
		t.Skip("no release requested")
	}
	base := os.Getenv("RETROUSB_BASE")
	out := os.Getenv("RETROUSB_OUT")
	if !filepath.IsAbs(out) || !filepath.IsAbs(target) || !filepath.IsAbs(base) {
		t.Fatal("provide absolute paths")
	}
	k := key()
	from, old, e := current(base, k)
	check(t, e)
	f := files{}
	for _, p := range append([]string{signature}, managed...) {
		check(t, safe(target, p))
		d, e := read(filepath.Join(target, p), limit)
		check(t, e)
		f[p] = d
	}
	b, e := revise(old, f)
	check(t, e)
	check(t, verify(k, b, f[signature]))
	actual, e := read(filepath.Join(target, inventory), 16<<20)
	check(t, e)
	if !bytes.Equal(actual, b) {
		t.Fatal("incompatible inventory change")
	}
	var ver int
	check(t, json.Unmarshal([]byte(os.Getenv("RETROUSB_BUILD")), &ver))
	if ver <= from || hash(b) == hash(old) {
		t.Fatal("expected a newer, distinct build")
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, p := range append([]string{signature}, managed...) {
		w, e := z.Create(p)
		check(t, e)
		_, e = w.Write(f[p])
		check(t, e)
	}
	check(t, z.Close())
	if buf.Len() > limit {
		t.Fatal("package too large")
	}
	_, e = unpack(buf.Bytes())
	check(t, e)
	notice := encode(release{channel, ver, buf.Len(), hash(buf.Bytes()), hash(b)})
	check(t, os.Mkdir(out, 0700))
	check(t, put(filepath.Join(out, "Player.zip"), buf.Bytes()))
	check(t, put(filepath.Join(out, "payload.json"), notice))
}
