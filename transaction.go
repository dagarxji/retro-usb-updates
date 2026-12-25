package main

import (
	"crypto/rsa"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

func put(p string, b []byte) error {
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		return e
	}
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	c := f.Close()
	if e == nil {
		e = c
	}
	return e
}
func snapshot(dir string, f files) error {
	for _, p := range paths() {
		if d, ok := f[p]; ok {
			if e := put(filepath.Join(dir, p), d); e != nil {
				return e
			}
		}
	}
	return nil
}
func load(dir string) (files, error) {
	out := files{}
	for _, p := range paths() {
		d, e := read(filepath.Join(dir, p), limit)
		if p == receipt && os.IsNotExist(e) {
			continue
		}
		if e != nil {
			return nil, e
		}
		out[p] = d
	}
	return out, nil
}
func replace(root, from string, hook func(int) error) error {
	for i, p := range paths() {
		if e := safe(root, p); e != nil {
			return e
		}
		if hook != nil {
			if e := hook(i); e != nil {
				return e
			}
		}
		dst := filepath.Join(root, p)
		src := filepath.Join(from, p)
		if _, e := os.Stat(src); os.IsNotExist(e) && p == receipt {
			if e = os.Remove(dst); e != nil && !os.IsNotExist(e) {
				return e
			}
			continue
		}
		if e := os.Rename(src, dst); e != nil {
			return e
		}
	}
	return nil
}

const pending = "RetroUSB-pending"

func recoverPending(root string, k *rsa.PublicKey) error {
	parent := filepath.Dir(root)
	work := filepath.Join(parent, pending)
	if e := safe(parent, pending+"/previous"); e != nil {
		return e
	}
	if _, e := os.Stat(work); os.IsNotExist(e) {
		return nil
	}
	prev := filepath.Join(work, "previous")
	v, _, e := current(prev, k)
	if e != nil {
		return fmt.Errorf("Backup verification failed: %w", e)
	}
	f, e := load(prev)
	if e != nil {
		return e
	}
	temp, e := os.MkdirTemp(work, "restore-")
	if e != nil {
		return e
	}
	if e = snapshot(temp, f); e != nil {
		return e
	}
	if _, _, e = current(temp, k); e != nil {
		return e
	}
	if e = replace(root, temp, nil); e != nil {
		return e
	}
	if n, _, err := current(root, k); err != nil || n != v {
		return errors.New("Recovery incomplete. Close the player and retry.")
	}
	return os.Rename(work, filepath.Join(parent, "RetroUSB-recovered-"+filepath.Base(temp)))
}
func apply(root string, k *rsa.PublicKey, f files, build int, hook func(int) error) error {
	parent := filepath.Dir(root)
	dir, e := os.MkdirTemp(parent, "RetroUSB-stage-")
	if e != nil {
		return e
	}
	prev := filepath.Join(dir, "previous")
	next := filepath.Join(dir, "next")
	old, e := load(root)
	if e != nil {
		return e
	}
	if e = snapshot(prev, old); e != nil {
		return e
	}
	if e = snapshot(next, f); e != nil {
		return e
	}
	n, _, e := current(prev, k)
	if e != nil {
		return e
	}
	if v, _, err := current(next, k); err != nil || v != build || v <= n {
		return errors.New("Staged release failed validation")
	}
	work := filepath.Join(parent, pending)
	if e = os.Rename(dir, work); e != nil {
		return e
	}
	e = replace(root, filepath.Join(work, "next"), hook)
	if e == nil {
		v, _, err := current(root, k)
		if err == nil && v == build {
			return os.Rename(work, dir+"-backup")
		}
		e = errors.New("Installed player failed validation")
	}
	if err := recoverPending(root, k); err != nil {
		return fmt.Errorf("Close RetroUSB and run Update again to recover: %w", err)
	}
	return fmt.Errorf("Previous build restored: %w", e)
}
