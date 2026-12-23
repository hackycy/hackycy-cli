package zip

import (
	"context"
	"reflect"
	"strings"
	"testing"

	terminalexperience "github.com/hackycy/hackycy-cli/internal/terminal"
	"github.com/hackycy/hackycy-cli/internal/terminaltest"
)

func TestZIPConsoleDescriptorProvidesSafeArchiveContext(t *testing.T) {
	want := terminalexperience.ConsoleDescriptor{
		Command: "YCY / zip",
		Target:  "Plan and publish a bounded archive",
		Status:  "READY",
		Metadata: []terminalexperience.ConsoleMetadata{
			{Label: "summary", Value: "Zip Directory"},
			{Label: "directory", Value: "project"},
			{Label: "with-dir", Value: "enabled"},
			{Label: "reveal", Value: "disabled"},
		},
		FormCatalog: []terminalexperience.ConsoleFormStep{
			{ID: zipPackageFormID, Name: "Workspace package", Detail: "select when multiple packages are found"},
			{ID: zipSourceFormID, Name: "Source directory", Detail: "choose archive source"},
			{ID: zipPatternsFormID, Name: "File patterns", Detail: "select files to include"},
			{ID: zipOutputFormID, Name: "Output name", Detail: "name the archive"},
		},
		Pinned: terminalexperience.ConsoleMetadata{Label: "CWD", Value: "/work/launcher"},
	}
	if got := terminalZipConsoleDescriptor(&Options{Directory: "/private/project", WithDir: "bundle"}, "/work/launcher"); !reflect.DeepEqual(got, want) {
		t.Fatalf("Console descriptor = %#v, want %#v", got, want)
	}
	unsafe := terminalZipConsoleDescriptor(&Options{Directory: "bad\n/absolute/secret", WithDir: "../unsafe", Open: true}, "/work/launcher")
	for _, field := range []string{unsafe.Command, unsafe.Target, unsafe.Status} {
		if terminaltest.ContainsTerminalControl([]byte(field)) {
			t.Fatalf("descriptor field contains terminal control: %q", field)
		}
	}
	for _, metadata := range unsafe.Metadata {
		if terminaltest.ContainsTerminalControl([]byte(metadata.Label)) || terminaltest.ContainsTerminalControl([]byte(metadata.Value)) {
			t.Fatalf("descriptor metadata contains terminal control: %#v", metadata)
		}
	}
	if got := unsafe.Metadata[1].Value; got == "bad\n/absolute/secret" || got == "/absolute/secret" {
		t.Fatalf("directory projection exposed unsafe path: %q", got)
	}
}

func TestZIPConsoleAcceptsLongDirectoryArgumentAndWorkingDirectory(t *testing.T) {
	argument := "./" + strings.Repeat("中文路径/", 30) + "source"
	workingDirectory := "/launch/" + strings.Repeat("工作目录/", 30) + "project"
	descriptor := terminalZipConsoleDescriptor(&Options{Directory: argument}, workingDirectory)
	if got := descriptor.Metadata[1].Value; !strings.HasPrefix(got, "…") || !strings.HasSuffix(got, "/source") {
		t.Fatalf("long source summary = %q", got)
	}
	if descriptor.Pinned.Value != workingDirectory {
		t.Fatalf("working directory = %q", descriptor.Pinned.Value)
	}
	runtime := terminalexperience.NewExperience(terminalexperience.ExperienceOptions{})
	run, err := runtime.OpenConsole(context.Background(), descriptor)
	if err != nil {
		t.Fatal(err)
	}
	if err := run.Close(); err != nil {
		t.Fatal(err)
	}
}
