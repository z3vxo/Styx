package service

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/google/uuid"
)

type BuildReq struct {
	OutputName string   `json:"output_name"`
	OutputType int      `json:"output_type"`
	Domain     string   `json:"domain"`
	Port       int      `json:"port"`
	Paths      []string `json:"http_paths"`
	IsHttps    int      `json:"is_https"`
}

/*
 1. take domain, port, paths and IsHttps -> convert to binary format
    [Domain len]  4 Bytes
    [Domain str]  N Bytes
    [Domain port] 4 Bytes
    [IsHttps]     4 Bytes
    [Total Paths] 4 Bytes
    for each path
    [Path len] 4 Bytes
    [Path str ] N Bytes
 2. generate build id -> create /tmp/<id> -> copy code/objects/*.o to /tmp/id/objects/
 3. update code/src/config/config.cc.tmpl <|INSERT_CONFIG_HERE|> and <|INSERT_CFG_SIZE_HERE|> save too /tmp/id/code/config.cc
 4. compile config.cc save to objects/config.o -> link all. for dev its ONLY going to be exe for now
*/
func (s *Service) Build(info BuildReq, extension string) ([]byte, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("internal home dir error")
	}

	codeDir := filepath.Join(home, ".local", "share", "styx-backend", "code")
	objectsDir := filepath.Join(codeDir, "objects")
	includesDir := filepath.Join(codeDir, "includes")

	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	buildID := id.String()

	tmpPath := filepath.Join(os.TempDir(), buildID)
	tmpObjects := filepath.Join(tmpPath, "objects")
	tmpCode := filepath.Join(tmpPath, "code")
	tmpConfig := filepath.Join(tmpCode, "cfg", "config.cc")

	defer os.RemoveAll(tmpPath)

	if err := os.MkdirAll(tmpObjects, 0755); err != nil {
		return nil, fmt.Errorf("failed making objects dir: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(tmpConfig), 0755); err != nil {
		return nil, fmt.Errorf("failed making code dir: %w", err)
	}

	// objects are copied so config.o does not touch the shared precompiled set
	if err := copyObjects(objectsDir, tmpObjects); err != nil {
		return nil, err
	}

	// includes are read-only, so link them instead of copying
	if err := os.Symlink(includesDir, filepath.Join(tmpPath, "includes")); err != nil {
		return nil, fmt.Errorf("failed linking includes: %w", err)
	}

	content, err := os.ReadFile(filepath.Join(codeDir, "cfg", "config.cc.tmpl"))
	if err != nil {
		return nil, fmt.Errorf("failed reading cfg template: %w", err)
	}
	profileData, profileLen := CraftBinaryConfig(info.Domain, info.Port, info.Paths, info.IsHttps)

	data := strings.Replace(string(content), "<|REPLACE_CFG_HERE|>", profileData, 1)
	data = strings.Replace(data, "<|REPLACE_CFG_SIZE_HERE|>", fmt.Sprintf("%d", profileLen), 1)

	if err := os.WriteFile(tmpConfig, []byte(data), 0755); err != nil {
		return nil, fmt.Errorf("failed writing config: %w", err)
	}

	return compileExe(tmpPath, info.OutputName)
}

func copyObjects(srcDir, dstDir string) error {
	entries, err := os.ReadDir(srcDir)
	if err != nil {
		return fmt.Errorf("failed reading objects dir: %w", err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || filepath.Ext(name) != ".obj" {
			continue
		}
		if name == "config.obj" || name == "config.cc.obj" {
			continue
		}
		if err := copyFile(filepath.Join(srcDir, name), filepath.Join(dstDir, name)); err != nil {
			return fmt.Errorf("failed copying object %q: %w", name, err)
		}
	}
	return nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed opening file")
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed creating file")
	}

	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return fmt.Errorf("failed copying file")
	}
	return out.Close()
}

func compileExe(path, outputName string) ([]byte, error) {
	cfgPath := filepath.Join(path, "code", "cfg", "config.cc")
	cfgOutputPath := filepath.Join(path, "objects", "config.o")
	includesPath := filepath.Join(path, "includes")

	compileArgs := []string{
		"-std=gnu++20",
		"-w",
		"-DDEBUG",
		"-fno-exceptions",
		"-fno-rtti",
		"-fno-threadsafe-statics",
		"-I", includesPath,
		"-c", cfgPath,
		"-o", cfgOutputPath,
	}
	if out, err := exec.Command("x86_64-w64-mingw32-g++", compileArgs...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("failed compiling config: %w: %s", err, out)
	}

	objects, err := filepath.Glob(filepath.Join(path, "objects", "*.obj"))
	if err != nil {
		return nil, fmt.Errorf("failed globbing objects: %w", err)
	}
	objects = append(objects, cfgOutputPath)

	exePath := filepath.Join(path, outputName+".exe")
	linkArgs := []string{
		"-nostdlib",
		"-static",
		"-Wl,--entry=Entry",
		"-Wl,--subsystem,console",
		"-o", exePath,
	}
	linkArgs = append(linkArgs, objects...)
	linkArgs = append(linkArgs, "-lkernel32", "-lgcc")

	if out, err := exec.Command("x86_64-w64-mingw32-g++", linkArgs...).CombinedOutput(); err != nil {
		return nil, fmt.Errorf("failed linking exe: %w: %s", err, out)
	}

	data, err := os.ReadFile(exePath)
	if err != nil {
		return nil, fmt.Errorf("failed reading exe: %w", err)
	}
	return data, nil
}

/*
[Domain len]  4 Bytes
[Domain str]  N Bytes
[Domain port] 4 Bytes
[IsHttps]     4 Bytes
[Total Paths] 4 Bytes
for each path
[Path len] 4 Bytes
[Path str ] N Bytes
*/

func writeU32(buf *bytes.Buffer, v int32) {
	binary.Write(buf, binary.LittleEndian, v)
}

func writeSTR(buf *bytes.Buffer, v string) {
	buf.WriteString(v)
	buf.WriteByte(0)
}

func FormatHex(profile []byte) string {
	var sb strings.Builder
	sb.WriteByte('"')
	for _, b := range profile {
		fmt.Fprintf(&sb, "\\x%02x", b)
	}
	sb.WriteByte('"')
	return sb.String()
}

func CraftBinaryConfig(domain string, port int, paths []string, isHttps int) (string, int) {
	totalPaths := len(paths)

	buf := new(bytes.Buffer)
	domainLen := int32(len(domain) + 1)
	writeU32(buf, domainLen)
	writeSTR(buf, domain)
	writeU32(buf, int32(port))
	writeU32(buf, int32(isHttps))
	writeU32(buf, int32(totalPaths))
	for _, path := range paths {
		pathLen := int32(len(path) + 1)
		writeU32(buf, pathLen)
		writeSTR(buf, path)
	}
	writeU32(buf, 5) // sleep
	writeU32(buf, 5) // jitter

	profileHex := FormatHex(buf.Bytes())
	return profileHex, buf.Len()

}
