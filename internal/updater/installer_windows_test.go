//go:build windows

package updater

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func TestPowerShellInstallerAndPath(t *testing.T) {
	shell, err := exec.LookPath("powershell.exe")
	if err != nil {
		shell, err = exec.LookPath("pwsh.exe")
	}
	if err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(repositoryRootForUpgradeTest(t), "scripts", "install.ps1")
	// Exercise the PATH function in isolation. Never edit the account's real PATH.
	check := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", `
        $ErrorActionPreference = 'Stop'
        $source = Get-Content -LiteralPath $env:TEST_INSTALLER -Raw
        $function = [scriptblock]::Create($source).Ast.Find({
            param($node)
            $node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq 'Add-InstallDirectoryToPath'
        }, $true)
        . ([scriptblock]::Create($function.Extent.Text))
        $bin = $env:TEST_BIN
        $path = Add-InstallDirectoryToPath "$bin-old" $bin
        if ($path -ne "$bin;$bin-old") { throw 'incorrect PATH' }
        if ((Add-InstallDirectoryToPath $path ($bin.ToUpperInvariant() + '\')) -ne $path) { throw 'duplicate PATH' }
        if ((Add-InstallDirectoryToPath '' $bin) -ne $bin) { throw 'empty PATH' }
    `)
	root := filepath.Join(t.TempDir(), "profile 用户")
	custom := filepath.Join(root, "custom bin")
	check.Env = append(os.Environ(), "TEST_INSTALLER="+script, "TEST_BIN="+custom)
	if output, err := check.CombinedOutput(); err != nil {
		t.Fatalf("PATH check: %v\n%s", err, output)
	}

	source := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(source, []byte("package main\nimport \"fmt\"\nfunc main(){fmt.Println(\"1.2.3\")}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	fixture := filepath.Join(t.TempDir(), "fixture.exe")
	if output, err := exec.Command("go", "build", "-o", fixture, source).CombinedOutput(); err != nil {
		t.Fatalf("build fixture: %v\n%s", err, output)
	}
	payload, err := os.ReadFile(fixture)
	if err != nil {
		t.Fatal(err)
	}
	arch := "x64"
	if runtime.GOARCH == "arm64" {
		arch = "arm64"
	}
	name := "ycy-windows-" + arch + ".exe"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"tag_name":"v1.2.3","assets":[{"name":"%s","digest":"sha256:%s"}]}`, name, sha256Hex(payload))
		case "/wrong-checksum":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"tag_name":"v1.2.3","assets":[{"name":"%s","digest":"sha256:%s"}]}`, name, sha256Hex(nil))
		case "/wrong-version":
			w.Header().Set("Content-Type", "application/json")
			_, _ = fmt.Fprintf(w, `{"tag_name":"v9.9.9","assets":[{"name":"%s","digest":"sha256:%s"}]}`, name, sha256Hex(payload))
		case "/download/v1.2.3/" + name, "/download/v9.9.9/" + name:
			_, _ = w.Write(payload)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()
	install := func(dir, release string) ([]byte, error) {
		command := exec.Command(shell, "-NoProfile", "-NonInteractive", "-File", script)
		command.Env = append(os.Environ(), "USERPROFILE="+root, "HOME="+root, "LOCALAPPDATA="+root, "XDG_DATA_HOME=",
			"YCY_INSTALL_DIR="+dir, "YCY_INSTALL_SKIP_PATH=1",
			"YCY_INSTALL_BINARY_NAME=ycy.exe", "YCY_INSTALL_ARCH="+arch,
			"YCY_INSTALL_API_URL="+server.URL+release, "YCY_INSTALL_DOWNLOAD_BASE="+server.URL+"/download")
		return command.CombinedOutput()
	}
	for _, dir := range []string{"", custom} {
		if output, err := install(dir, "/latest"); err != nil {
			t.Fatalf("install: %v\n%s", err, output)
		}
		if dir == "" {
			dir = filepath.Join(root, ".hackycy", "cli", "bin")
		}
		if actual, err := os.ReadFile(filepath.Join(dir, "ycy.exe")); err != nil || !bytes.Equal(actual, payload) {
			t.Fatalf("unexpected binary in %s: %v", dir, err)
		}
	}
	target := filepath.Join(custom, "ycy.exe")
	previous := []byte("previous binary")
	if err := os.WriteFile(target, previous, 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ release, message string }{
		{"/wrong-checksum", "Checksum verification failed"},
		{"/wrong-version", "unexpected version"},
	} {
		if output, err := install(custom, tc.release); err == nil || !bytes.Contains(output, []byte(tc.message)) {
			t.Fatalf("expected %s to fail with %q: %v\n%s", tc.release, tc.message, err, output)
		}
		if actual, err := os.ReadFile(target); err != nil || !bytes.Equal(actual, previous) {
			t.Fatalf("%s failed to preserve previous binary: %v", tc.release, err)
		}
	}
}
