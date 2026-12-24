package sync

import (
	"slices"
	"strings"
	"testing"

	"github.com/hackycy/hackycy-cli/internal/terminal"
)

func TestParseConflictsUsesStableTypesAndDeduplicates(t *testing.T) {
	fields := []string{
		"图片", "code.go", "a b", "",
		"1", "图片", "CONFLICT (binary)", "localized",
		"1", "图片", "CONFLICT (contents)", "localized",
		"1", "code.go", "CONFLICT (contents)", "localized",
		"1", "a b", "CONFLICT (modify/delete)", "localized",
		"1", "file", "Auto-merging", "localized", "",
	}
	got, err := parseConflicts([]byte(strings.Join(fields, "\x00")))
	want := []conflict{{"图片", "Binary conflict"}, {"code.go", "Content conflict"}, {"a b", "Modify/delete conflict"}}
	if err != nil || !slices.Equal(got, want) {
		t.Fatalf("conflicts = %#v, %v", got, err)
	}
	got, err = parseConflicts([]byte("\x001\x00folder\x00CONFLICT (directory rename)\x00localized\x00"))
	if err != nil || len(got) != 1 || got[0].path != "folder" {
		t.Fatalf("directory conflict = %#v, %v", got, err)
	}
	if _, err := parseConflicts([]byte("\x00999\x00missing\x00")); err == nil {
		t.Fatal("accepted truncated conflict record")
	}
}

func TestRawDiffPathsAndUnsafeTerminalText(t *testing.T) {
	raw := []byte(":100644 100644 aaa bbb R100\x00a\nb\x00新 文件\x00:000000 100644 000 abc A\x00a\tb\x00")
	changes, err := parseChanges(raw)
	want := []change{{"R", "a\nb", "新 文件"}, {"A", "a\tb", ""}}
	if err != nil || !slices.Equal(changes, want) {
		t.Fatalf("changes = %#v, %v", changes, err)
	}
	plan := syncPlan{commits: []commit{{summary: "abcd \x1b[31mred\x1b[0m"}}}
	doc := syncDocument(result{plan: plan, changes: changes, dryRun: true})
	output := terminal.RenderPlain(*doc)
	if strings.Contains(output, "\x1b") || !strings.Contains(output, "\"a\\nb\" -> 新 文件") || !strings.Contains(output, "\"a\\tb\"") {
		t.Fatal(output)
	}
	for _, raw := range []string{"bad", ":100644 100644 abc bcd R100\x00p\x00", ":160000 000000 abc 000 D\x00module\x00"} {
		if _, err := parseChanges([]byte(raw)); err == nil {
			t.Fatalf("accepted %q", raw)
		}
	}
}
