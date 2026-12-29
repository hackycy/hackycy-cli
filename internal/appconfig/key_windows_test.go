//go:build windows

package appconfig

import (
	"bytes"
	"testing"

	"golang.org/x/sys/windows"
)

func TestConfigurationRejectsBroadKeyDACL(t *testing.T) {
	for _, target := range []string{"directory", "file"} {
		t.Run(target, func(t *testing.T) { checkBroadKeyDACL(t, target) })
	}
}

func checkBroadKeyDACL(t *testing.T, target string) {
	t.Helper()
	store := testStore(t)
	if err := store.AddCMProfile("test", "https://example.com", "model", "secret"); err != nil {
		t.Fatal(err)
	}
	before := readFixture(t, store.configPath())
	descriptor, err := windows.SecurityDescriptorFromString("D:P(A;;GA;;;WD)")
	if err != nil {
		t.Fatal(err)
	}
	dacl, _, err := descriptor.DACL()
	if err != nil {
		t.Fatal(err)
	}
	path := store.keyPath()
	if target == "directory" {
		path = store.keyDirectory
	}
	if err := windows.SetNamedSecurityInfo(path, windows.SE_FILE_OBJECT,
		windows.DACL_SECURITY_INFORMATION|windows.PROTECTED_DACL_SECURITY_INFORMATION,
		nil, nil, dacl, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := store.ResolveCMProfile(CMResolveOptions{}); err == nil {
		t.Fatal("accepted broad config.key DACL")
	}
	if _, err := store.RemoveCMProfile("test"); err == nil {
		t.Fatal("allowed write with broad config.key DACL")
	}
	if !bytes.Equal(before, readFixture(t, store.configPath())) {
		t.Fatal("changed config after ACL failure")
	}
}
