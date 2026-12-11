package install_test

import (
	"archive/tar"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestInstallScriptChecksums runs install.sh against a fake local release and
// checks that it installs only with a valid, exactly matching SHA-256.
func TestInstallScriptChecksums(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("install.sh is for Linux and macOS")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash not found")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl not found")
	}
	osName := map[string]string{"linux": "Linux", "darwin": "Darwin"}[runtime.GOOS]
	arch := map[string]string{"amd64": "x86_64", "arm64": "arm64"}[runtime.GOARCH]
	if osName == "" || arch == "" {
		t.Skipf("no release asset for %s/%s", runtime.GOOS, runtime.GOARCH)
	}
	asset := "bino-cli_" + osName + "_" + arch + ".tar.gz"
	archive := fakeArchive(t)
	sum := sha256.Sum256(archive)
	good := hex.EncodeToString(sum[:])
	wrong := strings.Repeat("0", 64)

	cases := []struct {
		name      string
		checksums *string // nil: no checksums.txt in the release
		dryRun    bool
		installed bool
	}{
		{name: "valid checksum", checksums: ptr(good + "  " + asset + "\n"), installed: true},
		{name: "binary marker and upper case", checksums: ptr(strings.ToUpper(good) + " *" + asset + "\r\n"), installed: true},
		{name: "missing checksums file"},
		{name: "no line for the asset", checksums: ptr(good + "  " + asset + ".sbom.json\n" + good + "  other_" + asset + "\n")},
		{name: "malformed hash", checksums: ptr(good[:63] + "  " + asset + "\n")},
		{name: "wrong hash", checksums: ptr(wrong + "  " + asset + "\n")},
		{name: "two lines for the asset", checksums: ptr(good + "  " + asset + "\n" + wrong + "  " + asset + "\n")},
		{name: "dry run", checksums: ptr(good + "  " + asset + "\n"), dryRun: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			release := t.TempDir()
			if err := os.WriteFile(filepath.Join(release, asset), archive, 0o644); err != nil {
				t.Fatal(err)
			}
			if tc.checksums != nil {
				if err := os.WriteFile(filepath.Join(release, "checksums.txt"), []byte(*tc.checksums), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			// A fake gh answers the asset lookup with a file:// URL into the release.
			bin := t.TempDir()
			gh := "#!/bin/sh\necho 'file://" + filepath.Join(release, asset) + "'\n"
			if err := os.WriteFile(filepath.Join(bin, "gh"), []byte(gh), 0o755); err != nil {
				t.Fatal(err)
			}
			dest := t.TempDir()
			args := []string{"install.sh", "--yes", "--install-dir", dest}
			if tc.dryRun {
				args = append(args, "--dry-run")
			}
			cmd := exec.CommandContext(t.Context(), "bash", args...)
			cmd.Env = append(os.Environ(), "PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			out, err := cmd.CombinedOutput()

			_, statErr := os.Stat(filepath.Join(dest, "bino"))
			installed := statErr == nil
			if installed != tc.installed {
				t.Fatalf("installed = %v, want %v\n%s", installed, tc.installed, out)
			}
			wantOK := tc.installed || tc.dryRun
			if (err == nil) != wantOK {
				t.Fatalf("exit error = %v, want success %v\n%s", err, wantOK, out)
			}
			if tc.dryRun && !strings.Contains(string(out), "[dry-run] verify SHA-256") {
				t.Fatalf("dry run did not print the verify step\n%s", out)
			}
		})
	}
}

func ptr(s string) *string { return &s }

// fakeArchive returns a tar.gz holding a "bino" that accepts "setup".
func fakeArchive(t *testing.T) []byte {
	t.Helper()
	var buf strings.Builder
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	body := []byte("#!/bin/sh\nexit 0\n")
	if err := tw.WriteHeader(&tar.Header{Name: "bino", Mode: 0o755, Size: int64(len(body))}); err != nil {
		t.Fatal(err)
	}
	if _, err := tw.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return []byte(buf.String())
}
