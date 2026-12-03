package service

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBuildManual(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	code := filepath.Join(home, ".local", "share", "styx-backend", "code")
	cfg := filepath.Join(code, "cfg")
	objs := filepath.Join(code, "objects")
	for _, d := range []string{cfg, objs} {
		if err := os.MkdirAll(d, 0755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("/home/zev/projects/Styx/endpoint/ldr/includes", filepath.Join(code, "includes")); err != nil {
		t.Fatal(err)
	}

	tmpl := "#include \"config/config.h\"\n#include \"net/net.h\"\nPBYTE GetConfig() { return (PBYTE)<|REPLACE_CFG_HERE|>; }\nINT32 GetConfigSize() { return <|REPLACE_CFG_SIZE_HERE|>; }\nBOOL ParseConfig() { return TRUE; }\n"
	if err := os.WriteFile(filepath.Join(cfg, "config.cc.tmpl"), []byte(tmpl), 0644); err != nil {
		t.Fatal(err)
	}

	src := "/home/zev/projects/Styx/endpoint/ldr/build-debug/CMakeFiles/Kratos.dir/src"
	err := filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() && filepath.Ext(p) == ".obj" && filepath.Base(p) != "config.cc.obj" {
			b, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(objs, filepath.Base(p)), b, 0644)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	s := &Service{}
	out, err := s.Build(BuildReq{
		OutputName: "kratos",
		Domain:     "127.0.0.1",
		Port:       8080,
		Paths:      []string{"/a"},
		IsHttps:    0,
	}, "exe")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) < 2 || out[0] != 'M' || out[1] != 'Z' {
		t.Fatalf("output is not a PE, len=%d", len(out))
	}
}
