package sync

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// Git accepts C-quoted entries including paths containing the platform list
// separator. Only the temporary directory receives newly written objects.
func (git gitClient) withObjects(dir string, source, target repository) gitClient {
	alternates := strconv.Quote(filepath.ToSlash(source.objects)) + string(os.PathListSeparator) + strconv.Quote(filepath.ToSlash(target.objects))
	git.env = slices.Concat(git.env, []string{
		"GIT_OBJECT_DIRECTORY=" + dir,
		"GIT_ALTERNATE_OBJECT_DIRECTORIES=" + alternates,
	})
	return git
}

type conflict struct {
	path, reason string
}

func (git gitClient) merge(ctx context.Context, root, ours string, step mergeStep) (string, []conflict, error) {
	out, err := git.run(ctx, root, nil, "merge-tree", "--write-tree", "--merge-base="+step.base,
		"--name-only", "--messages", "-z", ours, step.tip)
	if err != nil {
		return "", nil, err
	}
	if out.ExitCode != 0 && out.ExitCode != 1 {
		return "", nil, gitError("merge-tree", out)
	}
	tree, details, ok := bytes.Cut(out.Stdout, []byte{0})
	if !ok || len(tree) != len(ours) || strings.Trim(string(tree), "0123456789abcdef") != "" {
		return "", nil, errors.New("invalid tree from git merge-tree")
	}
	if out.ExitCode == 1 {
		conflicts, err := parseConflicts(details)
		return "", conflicts, err
	}
	return string(tree), nil, nil
}

// With -z, the unmerged names end at an empty field. Each message then has
// a path count, its paths, a stable type and a localized human description.
// A directory-level conflict can exist without any unmerged index entries.
func parseConflicts(data []byte) ([]conflict, error) {
	fields := strings.Split(string(data), "\x00")
	end := slices.Index(fields, "")
	if end < 0 {
		return nil, errors.New("invalid git merge-tree conflict list")
	}
	var conflicts []conflict
	byPath := make(map[string]int)
	add := func(path, reason string) {
		if i, ok := byPath[path]; ok {
			if conflicts[i].reason == "" || reason == "Binary conflict" {
				conflicts[i].reason = reason
			}
			return
		}
		byPath[path] = len(conflicts)
		conflicts = append(conflicts, conflict{path: path, reason: reason})
	}
	for _, path := range fields[:end] {
		add(path, "")
	}
	fields = fields[end+1:]
	for len(fields) > 0 && fields[0] != "" {
		count, err := strconv.Atoi(fields[0])
		if err != nil || count < 0 || count > len(fields)-3 {
			return nil, errors.New("invalid git merge-tree conflict record")
		}
		paths, kind := fields[1:count+1], fields[count+1]
		fields = fields[count+3:]
		if !strings.HasPrefix(kind, "CONFLICT") {
			continue
		}
		reason := kind
		switch kind {
		case "CONFLICT (contents)", "CONFLICT (content)":
			reason = "Content conflict"
		case "CONFLICT (modify/delete)":
			reason = "Modify/delete conflict"
		case "CONFLICT (binary)":
			reason = "Binary conflict"
		}
		for _, path := range paths {
			add(path, reason)
		}
		if len(paths) == 0 {
			add("", reason)
		}
	}
	if len(conflicts) == 0 {
		add("", "Merge conflict")
	}
	return conflicts, nil
}

type change struct {
	status, path, destination string
}

// Parse the NUL-delimited --raw output so unusual filenames are never split
// on whitespace. Git apply without --index silently ignores gitlink changes.
func parseChanges(raw []byte) ([]change, error) {
	var changes []change
	invalid := errors.New("invalid git diff --raw output")
	for len(raw) > 0 {
		header, rest, ok := bytes.Cut(raw, []byte{0})
		fields := strings.Fields(string(header))
		if !ok || len(fields) != 5 || !strings.HasPrefix(fields[0], ":") {
			return nil, invalid
		}
		path, rest, ok := bytes.Cut(rest, []byte{0})
		if !ok || len(path) == 0 {
			return nil, invalid
		}
		if fields[0] == ":160000" || fields[1] == "160000" {
			return nil, fmt.Errorf("submodule changes are not supported: %s", path)
		}
		item := change{status: fields[4][:1], path: string(path)}
		if item.status == "R" || item.status == "C" {
			var destination []byte
			destination, rest, ok = bytes.Cut(rest, []byte{0})
			if !ok || len(destination) == 0 {
				return nil, invalid
			}
			item.destination = string(destination)
		}
		changes = append(changes, item)
		raw = rest
	}
	return changes, nil
}

func (git gitClient) diff(ctx context.Context, root, before, after string, patch bool) ([]change, []byte, error) {
	args := []string{"diff", "--raw", "-z", "--no-color", "--no-relative", "--no-ext-diff",
		"--no-textconv", "--ignore-submodules=none"}
	if patch {
		args = append(args, "--patch", "--binary", "--full-index", "--find-renames", "--unified=3",
			"--src-prefix=a/", "--dst-prefix=b/")
	} else {
		args = append(args, "--no-renames")
	}
	raw, err := git.read(ctx, root, append(args, before, after, "--")...)
	if err != nil || len(raw) == 0 {
		return nil, nil, err
	}
	var body []byte
	if patch {
		// --raw -z --patch inserts an extra NUL between the records and the patch.
		boundary := bytes.Index(raw, []byte{0, 0})
		if boundary < 0 || boundary+2 == len(raw) {
			return nil, nil, errors.New("missing patch in git diff output")
		}
		body, raw = raw[boundary+2:], raw[:boundary+1]
	}
	changes, err := parseChanges(raw)
	return changes, body, err
}
