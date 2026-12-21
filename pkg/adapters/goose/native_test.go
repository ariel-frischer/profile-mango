package goose

import (
	"context"
	"crypto/sha256"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestGooseNativeConfig(t *testing.T) {
	bin := os.Getenv("PROFILE_MANGO_GOOSE_BIN")
	if bin == "" {
		t.Skip("set PROFILE_MANGO_GOOSE_BIN to the qualified Linux binary")
	}
	data, err := os.ReadFile(bin)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != EvidenceSHA256 {
		t.Fatal("expected exact Goose CLI 1.64.0 binary")
	}
	copyPath := t.TempDir() + "/goose"
	if err := os.WriteFile(copyPath, data, 0700); err != nil {
		t.Fatal(err)
	}
	t.Run("tools", func(t *testing.T) { probeTools(t, copyPath) })
	for _, pair := range [][3]string{{"openai", "api-key", "gpt-5"}, {"anthropic", "api-key", "claude-test"}, {"ollama", "none", "qwen:7b"}} {
		r := route
		r.Provider, r.Authentication, r.Model = pair[0], pair[1], pair[2]
		config, _, err := PatchConfig([]byte("GOOSE_MODEL: old\n"), r)
		if err != nil {
			t.Fatal(err)
		}
		probeConfig(t, copyPath, string(config), r.Provider, r.Model)
	}
}

func probeTools(t *testing.T, binary string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	const ca = "/etc/ssl/certs/ca-certificates.crt"
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib", "/lib64",
		"--ro-bind", binary, "/goose", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
		"--setenv", "HOME", "/tmp", "--setenv", "PATH", "/usr/bin", "--chdir", "/tmp",
		"--ro-bind", ca, ca, "--ro-bind", "tools_probe.py", "/probe.py", "--setenv", "MANGO_ISOLATED", "1",
		"--setenv", "USER", "probe", "/usr/bin/python", "-I", "/probe.py")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("native tool probe: %v\n%s", err, out)
	}
}

func probeConfig(t *testing.T, binary, config, provider, model string) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "/usr/bin/bwrap", "--unshare-all", "--die-with-parent", "--new-session", "--clearenv",
		"--ro-bind", "/usr", "/usr", "--symlink", "usr/lib", "/lib", "--symlink", "usr/lib", "/lib64",
		"--ro-bind", binary, "/goose", "--proc", "/proc", "--dev", "/dev", "--tmpfs", "/tmp",
		"--setenv", "HOME", "/tmp", "--setenv", "PATH", "/usr/bin", "--chdir", "/tmp",
		"/usr/bin/bash", "-eu", "-c", `
test "$(/goose --version | xargs)" = 1.64.0
mkdir -p .config/goose
cat > .config/goose/config.yaml
/goose info -v > report
grep -F '/tmp/.config/goose/config.yaml' report
grep -Fx "  GOOSE_PROVIDER: $1" report
grep -Fx "  GOOSE_MODEL: $2" report
GOOSE_MODEL=override GOOSE_PROVIDER=test /goose info -v > report
grep -Fx '  GOOSE_MODEL: override' report
grep -Fx '  GOOSE_PROVIDER: test' report
export XDG_CONFIG_HOME=/tmp/xdg
/goose info | grep -F '/tmp/xdg/goose/config.yaml'
GOOSE_PATH_ROOT=/tmp/root /goose info | grep -F '/tmp/root/config/config.yaml'
`, "probe", provider, model)
	cmd.Stdin = strings.NewReader(config)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("native config probe: %v\n%s", err, out)
	}
}
