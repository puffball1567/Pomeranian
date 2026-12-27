package toolchain

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func rejectRemoval(t *testing.T, m manager, args ...string) {
	t.Helper()
	if err := m.uninstall(context.Background(), append([]string{"--yes"}, args...), io.Discard); err == nil {
		t.Fatal("unexpected removal", args)
	}
}

func TestUninstallVersionAndAll(t *testing.T) {
	m := newTestManager(t)
	for _, v := range []string{"0.3.0", "0.3.1"} {
		command(t, m, "self", "install", "--from", fixture(t, v, false))
	}
	checkers := []string{checkerName, "koichiro-0.4.4-linux-x86_64"}
	for _, name := range checkers {
		dir := filepath.Join(m.root, name)
		write(t, filepath.Join(dir, "koichiro"), []byte("checker"))
		if err := recordInstall(dir, name); err != nil {
			t.Fatal(err)
		}
	}
	if text := command(t, m, "self", "uninstall", "--dry-run"); !strings.Contains(text, "Would remove") || !strings.Contains(text, checkerName) {
		t.Fatal(text)
	}
	for _, answer := range []string{"", "\n", "n\n", "no\n", "unknown\n"} {
		m.in = strings.NewReader(answer)
		if got := command(t, m, "self", "uninstall"); !strings.Contains(got, "Cancelled") {
			t.Fatal(got)
		}
	}
	for _, v := range []string{"v0.3.1", "0.5.0", "../0.3.0", ""} {
		rejectRemoval(t, m, "--version", v)
	}
	rejectRemoval(t, m, "0.3.0")
	if got := command(t, m, "versions"); !strings.Contains(got, "0.3.0") || !strings.Contains(got, "* v0.3.1") {
		t.Fatal(got)
	}
	command(t, m, "self", "uninstall", "--version", "v0.3.0", "--yes")
	if _, err := os.Stat(filepath.Join(m.root, "0.3.0")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	for _, name := range checkers {
		if _, err := os.Stat(filepath.Join(m.root, name)); err != nil {
			t.Fatal(err)
		}
	}
	if got := invoke(t, m, "version"); !strings.Contains(got, "0.3.1") {
		t.Fatal(got)
	}
	m.in = strings.NewReader("YeS\n")
	command(t, m, "self", "uninstall")
	for _, path := range []string{m.root, filepath.Join(m.bin, "pomec")} {
		if _, err := os.Lstat(path); !os.IsNotExist(err) {
			t.Fatal(path, err)
		}
	}
	command(t, m, "self", "uninstall", "--yes")
}

func TestUninstallPreservesUserData(t *testing.T) {
	m := newTestManager(t)
	src := fixture(t, "0.3.1", false)
	command(t, m, "self", "install", "--from", src)
	dir := filepath.Join(m.root, "0.3.1")
	user := []string{filepath.Join(dir, "NOTICE"), filepath.Join(dir, "docs", "local.txt"), filepath.Join(m.root, "9.9.9", "private"), filepath.Join(m.root, checkerName, "koichiro"), filepath.Join(m.bin, "other")}
	for _, path := range user {
		write(t, path, []byte("keep"))
	}
	link := filepath.Join(dir, "LICENSE")
	if err := os.Remove(link); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(src, "LICENSE"), link); err != nil {
		t.Fatal(err)
	}
	got := command(t, m, "self", "uninstall", "--yes")
	if !strings.Contains(got, "Keep") {
		t.Fatal(got)
	}
	for _, path := range user {
		if data, err := os.ReadFile(path); err != nil || string(data) != "keep" {
			t.Fatal(path, err)
		}
	}
	if data, err := os.ReadFile(link); err != nil || string(data) != "notice" {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "pomec")); !os.IsNotExist(err) {
		t.Fatal(err)
	}
}

func TestUninstallRejectsInvalidInstallation(t *testing.T) {
	for _, which := range []string{"launcher", "inventory", "lock"} {
		t.Run(which, func(t *testing.T) {
			m := newTestManager(t)
			command(t, m, "self", "install", "--from", fixture(t, "0.3.1", false))
			switch which {
			case "launcher":
				write(t, filepath.Join(m.bin, "pomec"), []byte("other"))
			case "inventory":
				write(t, filepath.Join(m.root, "0.3.1", inventoryFile), []byte("{}"))
			case "lock":
				lock, err := lockInstall(m.bin)
				if err != nil {
					t.Fatal(err)
				}
				defer lock.Close()
			}
			rejectRemoval(t, m)
			if _, err := os.Stat(filepath.Join(m.root, "current", "pomec")); err != nil {
				t.Fatal(err)
			}
		})
	}
}
