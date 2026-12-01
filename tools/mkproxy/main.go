// mkproxy は upstream/ 以下のモジュールソースからローカル file GOPROXY を組み立てる。
// upstream/<任意>/<version>/go.mod を走査し、go.mod の module 行から import パスを得る。
// 標準ライブラリだけで動く。
//
//	go run . <upstreamDir> <proxyOutDir>
package main

import (
	"archive/zip"
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func modulePath(gomod string) string {
	f, err := os.Open(gomod)
	if err != nil {
		return ""
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func emit(src, modpath, version, out string) error {
	dir := filepath.Join(out, filepath.FromSlash(modpath), "@v")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	info := fmt.Sprintf(`{"Version":%q,"Time":"2020-01-01T00:00:00Z"}`, version)
	if err := os.WriteFile(filepath.Join(dir, version+".info"), []byte(info), 0o644); err != nil {
		return err
	}
	gomod, err := os.ReadFile(filepath.Join(src, "go.mod"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, version+".mod"), gomod, 0o644); err != nil {
		return err
	}
	zf, err := os.Create(filepath.Join(dir, version+".zip"))
	if err != nil {
		return err
	}
	defer zf.Close()
	zw := zip.NewWriter(zf)
	prefix := modpath + "@" + version + "/"
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		data, err := os.ReadFile(filepath.Join(src, e.Name()))
		if err != nil {
			return err
		}
		w, err := zw.Create(prefix + e.Name())
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return zw.Close()
}

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: mkproxy <upstreamDir> <proxyOutDir>")
		os.Exit(2)
	}
	up, out := os.Args[1], os.Args[2]
	versions := map[string][]string{}
	err := filepath.WalkDir(up, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || d.Name() != "go.mod" {
			return err
		}
		src := filepath.Dir(p)
		version := filepath.Base(src)
		mp := modulePath(p)
		if mp == "" {
			return fmt.Errorf("no module path in %s", p)
		}
		if err := emit(src, mp, version, out); err != nil {
			return err
		}
		versions[mp] = append(versions[mp], version)
		return nil
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "ERROR:", err)
		os.Exit(1)
	}
	for mp, vs := range versions {
		sort.Strings(vs)
		dir := filepath.Join(out, filepath.FromSlash(mp), "@v")
		if err := os.WriteFile(filepath.Join(dir, "list"), []byte(strings.Join(vs, "\n")+"\n"), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "ERROR:", err)
			os.Exit(1)
		}
	}
	fmt.Println("proxy built at", out)
}
