package updater

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUnixInstallerFixtureFreshReplacementAndRollback(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix installer fixture")
	}
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skip("bash is unavailable")
	}
	if _, err := exec.LookPath("curl"); err != nil {
		t.Skip("curl is unavailable")
	}
	newBinary := []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf '1.2.3\\n'; exit 0; fi\n")
	oldBinary := []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf '1.0.0\\n'; exit 0; fi\n")
	newDigest := sha256Hex(newBinary)
	var payload = newBinary
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/latest":
			// Omit the asset digest to force the SHA256SUMS fallback.
			_, _ = io.WriteString(writer, `{"tag_name":"v1.2.3","assets":[{"name":"ycy-linux-x64"}]}`)
		case "/download/v1.2.3/SHA256SUMS":
			_, _ = io.WriteString(writer, newDigest+"  *ycy-linux-x64\n")
		case "/download/v1.2.3/ycy-linux-x64":
			_, _ = writer.Write(payload)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer server.Close()

	root := filepath.Join(t.TempDir(), "profile with space-用户")
	installDir := filepath.Join(root, ".hackycy", "cli", "bin")
	environment := append(os.Environ(),
		"HOME="+root,
		"USERPROFILE=", "XDG_DATA_HOME=", "LOCALAPPDATA=",
		"YCY_INSTALL_DIR=",
		"YCY_INSTALL_BINARY_NAME=ycy",
		"SHELL=/bin/bash",
		"YCY_INSTALL_API_URL="+server.URL+"/latest",
		"YCY_INSTALL_DOWNLOAD_BASE="+server.URL+"/download",
		"YCY_INSTALL_OS=Linux",
		"YCY_INSTALL_ARCH=amd64",
		"YCY_INSTALL_SKIP_PATH=1",
	)
	rootPath := filepath.Join(repositoryRootForUpgradeTest(t), "scripts", "install.sh")
	command := exec.Command("bash", rootPath)
	command.Env = environment
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("fresh installer = %v\n%s", err, output)
	}
	installed := filepath.Join(installDir, "ycy")
	bytes, err := os.ReadFile(installed)
	if err != nil || string(bytes) != string(newBinary) {
		t.Fatalf("installed bytes = %q, %v", bytes, err)
	}
	if _, err := os.Stat(filepath.Join(root, ".bashrc")); !os.IsNotExist(err) {
		t.Fatalf("installer did not skip PATH: %v", err)
	}
	for _, directory := range []string{installDir, filepath.Join(root, "自定义 bin's $dir")} {
		env := append([]string{}, environment...)
		env = append(env, "YCY_INSTALL_SKIP_PATH=0")
		if directory != installDir {
			env = append(env, "YCY_INSTALL_DIR="+directory)
		}
		for range 2 {
			run := exec.Command("bash", rootPath)
			run.Env = env
			if output, err := run.CombinedOutput(); err != nil {
				t.Fatalf("installer with PATH: %v\n%s", err, output)
			}
		}
		check := exec.Command("bash", "--noprofile", "--norc", "-c", `source "$HOME/.bashrc"; command -v ycy`)
		check.Env = env
		if output, err := check.CombinedOutput(); err != nil || strings.TrimSpace(string(output)) != filepath.Join(directory, "ycy") {
			t.Fatalf("installed PATH = %q, %v", output, err)
		}
	}
	profile, err := os.ReadFile(filepath.Join(root, ".bashrc"))
	if err != nil || strings.Count(string(profile), "export PATH=") != 2 {
		t.Fatalf("profile after repeat install = %q, %v", profile, err)
	}
	foreignState := installed + ".update-state.json"
	if err := os.WriteFile(foreignState, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(installed, oldBinary, 0o755); err != nil {
		t.Fatal(err)
	}
	command = exec.Command("bash", rootPath)
	command.Env = environment
	if output, err := command.CombinedOutput(); err != nil {
		t.Fatalf("replacement installer = %v\n%s", err, output)
	}

	// A failed self-check must restore the prior stable target.
	payload = []byte("#!/bin/sh\nif [ \"$1\" = \"--version\" ]; then printf '9.9.9\\n'; exit 0; fi\n")
	// Keep the manifest digest synchronized through a second local server.
	rollbackServer := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		switch request.URL.Path {
		case "/latest":
			_, _ = io.WriteString(writer, `{"tag_name":"v1.2.3","assets":[{"name":"ycy-linux-x64"}]}`)
		case "/download/v1.2.3/SHA256SUMS":
			_, _ = io.WriteString(writer, sha256Hex(payload)+"  ycy-linux-x64\n")
		case "/download/v1.2.3/ycy-linux-x64":
			_, _ = writer.Write(payload)
		default:
			http.NotFound(writer, request)
		}
	}))
	defer rollbackServer.Close()
	rollbackEnv := append([]string{}, environment...)
	rollbackEnv = append(rollbackEnv, "YCY_INSTALL_API_URL="+rollbackServer.URL+"/latest", "YCY_INSTALL_DOWNLOAD_BASE="+rollbackServer.URL+"/download")
	command = exec.Command("bash", rootPath)
	command.Env = rollbackEnv
	if output, err := command.CombinedOutput(); err == nil {
		t.Fatalf("wrong-version installer unexpectedly succeeded: %s", output)
	}
	bytes, err = os.ReadFile(installed)
	if err != nil || string(bytes) != string(newBinary) {
		t.Fatalf("rollback bytes = %q, %v", bytes, err)
	}
	foreignBytes, err := os.ReadFile(foreignState)
	if err != nil || string(foreignBytes) != "preserve" {
		t.Fatalf("foreign installer state = %q, %v", foreignBytes, err)
	}
}

func TestPowerShellInstallerVerifiesHashWithoutGetFileHash(t *testing.T) {
	shell, err := exec.LookPath("pwsh")
	if err != nil && runtime.GOOS == "windows" {
		shell, err = exec.LookPath("powershell.exe")
	}
	if err != nil {
		t.Skip("PowerShell is unavailable")
	}
	payload := []byte{0, 0xff, 0x80, '\r', '\n', 1}
	path := filepath.Join(t.TempDir(), "测试 download.exe")
	if err := os.WriteFile(path, payload, 0o600); err != nil {
		t.Fatal(err)
	}
	// Load only the verifier so this also runs on non-Windows PowerShell.
	check := exec.Command(shell, "-NoProfile", "-NonInteractive", "-Command", `
		$ErrorActionPreference = 'Stop'
		$source = Get-Content -LiteralPath $env:TEST_INSTALLER -Raw
		$verifier = [scriptblock]::Create($source).Ast.Find({
			param($node)
			$node -is [System.Management.Automation.Language.FunctionDefinitionAst] -and $node.Name -eq 'Assert-FileHash'
		}, $true)
		. ([scriptblock]::Create($verifier.Extent.Text))
		function Get-FileHash { throw 'Get-FileHash is unavailable' }
		try {
			Assert-FileHash $env:TEST_DOWNLOAD ('0' * 64)
			throw 'accepted the wrong checksum'
		} catch {
			if ($_.Exception.Message -notlike 'Checksum verification failed*') { throw }
		}
		[System.IO.File]::Open($env:TEST_DOWNLOAD, 'Open', 'Read', 'None').Dispose()
		Assert-FileHash $env:TEST_DOWNLOAD $env:TEST_HASH
	`)
	check.Env = append(os.Environ(),
		"TEST_INSTALLER="+filepath.Join(repositoryRootForUpgradeTest(t), "scripts", "install.ps1"),
		"TEST_DOWNLOAD="+path, "TEST_HASH="+sha256Hex(payload))
	if output, err := check.CombinedOutput(); err != nil {
		t.Fatalf("PowerShell checksum check: %v\n%s", err, output)
	}
}

func TestInstallerScriptsExposeNativeArchitectureContract(t *testing.T) {
	root := repositoryRootForUpgradeTest(t)
	powershell, err := os.ReadFile(filepath.Join(root, "scripts", "install.ps1"))
	if err != nil {
		t.Fatal(err)
	}
	contents := string(powershell)
	for _, required := range []string{"RuntimeInformation", "arm64", "YCY_INSTALL_API_URL", "YCY_INSTALL_DOWNLOAD_BASE", "YCY_INSTALL_DIR", `$env:USERPROFILE\.hackycy\cli\bin`, "YCY_INSTALL_SKIP_PATH"} {
		if !strings.Contains(contents, required) {
			t.Fatalf("install.ps1 missing %q", required)
		}
	}
	if strings.Contains(contents, `$ArtifactName = "ycy-windows-x64.exe"`) {
		t.Fatal("install.ps1 still hard-codes Windows x64")
	}
	if _, err := ArtifactFor("windows", "amd64"); err != nil {
		t.Fatal(err)
	}
	if _, err := ArtifactFor("windows", "arm64"); err != nil {
		t.Fatal(err)
	}
}

func sha256Hex(value []byte) string {
	digest := sha256.Sum256(value)
	return hex.EncodeToString(digest[:])
}

func repositoryRootForUpgradeTest(t *testing.T) string {
	t.Helper()
	workingDirectory, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Clean(filepath.Join(workingDirectory, "..", ".."))
}
