package main

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const feed = "https://raw.githubusercontent.com/" + channel + "/main/stable.json"

func get(url string, n int) ([]byte, error) {
	c := http.Client{Timeout: 2 * time.Minute, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 4 || r.URL.Scheme != "https" || !(r.URL.Hostname() == "github.com" || strings.HasSuffix(r.URL.Hostname(), ".githubusercontent.com")) {
			return errors.New("Unexpected redirect")
		}
		return nil
	}}
	res, e := c.Get(url)
	if e != nil {
		return nil, errors.New("Cannot reach GitHub. Check your internet connection and try again later.")
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Download unavailable (HTTP %d). Try again later.", res.StatusCode)
	}
	return bounded(res.Body, n)
}
func box(s string, kind uintptr) bool {
	title, _ := syscall.UTF16PtrFromString("RetroUSB Update")
	body, _ := syscall.UTF16PtrFromString(s)
	v, _, _ := syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(body)), uintptr(unsafe.Pointer(title)), kind|0x10000)
	return v == 6
}
func run() error {
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	parent := filepath.Dir(exe)
	root := filepath.Join(parent, "USB-Ready")
	if e = safe(parent, "USB-Ready"); e != nil {
		return e
	}
	if _, e = os.Stat(root); e != nil {
		return errors.New("Keep Update.exe beside the USB-Ready folder on this drive.")
	}
	lock, e := syscall.UTF16PtrFromString(filepath.Join(parent, "RetroUSB-update.lock"))
	if e != nil {
		return e
	}
	h, e := syscall.CreateFile(lock, syscall.GENERIC_WRITE, 0, nil, syscall.CREATE_NEW, 0x04000000, 0)
	if e != nil {
		return errors.New("An update is running or this drive is not writable. Close the other updater and try again.")
	}
	defer syscall.CloseHandle(h)
	k := key()
	if _, err := os.Stat(filepath.Join(parent, pending)); err == nil {
		if !box("An earlier update stopped. Close RetroUSB first. Restore the previous version now?", 0x24) {
			return nil
		}
		if e = recoverPending(root, k); e != nil {
			return e
		}
		box("Previous version restored. You can open PLAY.exe.", 0x40)
		return nil
	}
	v, old, e := current(root, k)
	if e != nil {
		return e
	}
	status := fmt.Sprintf("Installed: Build %d.\n\n", v)
	offline := filepath.Join(parent, "Offline update")
	local := false
	if _, err := os.Stat(offline); err == nil {
		local = true
	}
	var notice []byte
	if local {
		notice, e = read(filepath.Join(offline, "stable.json"), 65536)
	} else {
		notice, e = get(feed, 65536)
	}
	if e != nil {
		return e
	}
	if !local && strings.TrimSpace(string(notice)) == "{}" {
		box(status+"The public channel has no releases yet. You can keep playing.", 0x40)
		return nil
	}
	r, e := parse(k, notice)
	if e != nil {
		return e
	}
	if r.Build <= v {
		box(status+"No newer release is available.", 0x40)
		return nil
	}
	if !box(status+fmt.Sprintf("Install Build %d (%.1f MB)?\n\nClose RetroUSB first. Leave the drive connected until the update finishes. Games and saves will stay in place.", r.Build, float64(r.Size)/1e6), 0x24) {
		return nil
	}
	var data []byte
	if local {
		data, e = read(filepath.Join(offline, "Player.zip"), r.Size)
	} else {
		data, e = get(fmt.Sprintf("https://github.com/%s/releases/download/build-%d/Player.zip", channel, r.Build), r.Size)
	}
	if e != nil {
		return e
	}
	f, e := prepare(k, v, old, notice, data)
	if e != nil {
		return e
	}
	if e = apply(root, k, f, r.Build, nil); e != nil {
		return e
	}
	box(fmt.Sprintf("Build %d installed. Open USB-Ready and start PLAY.exe.", r.Build), 0x40)
	return nil
}
func main() {
	if e := run(); e != nil {
		box(e.Error(), 0x10)
		os.Exit(1)
	}
}
