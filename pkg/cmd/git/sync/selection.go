package sync

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
)

type mergeStep struct {
	base, tip string
}

// A range has one net change, while a list has one change per commit.
// Keep the selected commits in display order even when they merge as a unit.
type syncPlan struct {
	rangeSpec string
	commits   []commit
	steps     []mergeStep
}

func (git gitClient) selectRecentCommits(ctx context.Context, source repository, selectCommits func([]commit) ([]string, error)) (string, error) {
	candidates, err := git.recentCommits(ctx, source)
	if err != nil {
		return "", err
	}
	selected, err := selectCommits(candidates)
	if err != nil {
		return "", err
	}
	chosen := make(map[string]bool, len(selected))
	for _, id := range selected {
		chosen[id] = true
	}
	var ordered []string
	// Git lists descendants before ancestors. Apply the chosen commits in reverse.
	for _, c := range slices.Backward(candidates) {
		if chosen[c.id] {
			ordered = append(ordered, c.id)
		}
	}
	if len(ordered) == 0 || len(ordered) != len(selected) {
		return "", errors.New("invalid recent commit selection")
	}
	return strings.Join(ordered, ","), nil
}

func (git gitClient) plan(ctx context.Context, source repository, spec string) (syncPlan, error) {
	if strings.Contains(spec, "..") {
		if strings.Contains(spec, ",") {
			return syncPlan{}, errors.New("cannot mix a commit range and a list, use A..B, A^..B or A,B")
		}
		return git.rangePlan(ctx, source, spec)
	}

	var plan syncPlan
	hashes := strings.Split(spec, ",")
	seen := make(map[string]bool)
	for i, hash := range hashes {
		if len(hashes) > 1 && hash == "" {
			return syncPlan{}, fmt.Errorf("empty commit at position %d in list", i+1)
		}
		c, err := git.inspectCommit(ctx, source, hash)
		if err == nil {
			err = c.checkParent()
		}
		if err != nil {
			if len(hashes) > 1 {
				return syncPlan{}, fmt.Errorf("commit %d in list (%s): %w", i+1, hash, err)
			}
			return syncPlan{}, err
		}
		if seen[c.id] {
			return syncPlan{}, fmt.Errorf("duplicate commit %s at position %d", c.id, i+1)
		}
		seen[c.id] = true
		plan.commits = append(plan.commits, c)
		plan.steps = append(plan.steps, mergeStep{base: c.parents[0], tip: c.id})
	}
	return plan, nil
}

func (c commit) checkParent() error {
	if len(c.parents) == 0 {
		return errors.New("root commit or missing local parent, choose an ordinary commit with one local parent")
	}
	if len(c.parents) > 1 {
		return errors.New("merge commits are not supported, choose an ordinary commit with one parent")
	}
	return nil
}

func (git gitClient) rangePlan(ctx context.Context, source repository, spec string) (syncPlan, error) {
	left, right, _ := strings.Cut(spec, "..")
	left, inclusive := strings.CutSuffix(left, "^")
	if left == "" || right == "" || strings.Contains(left, ".") || strings.Contains(right, ".") {
		return syncPlan{}, errors.New("invalid commit range, expected A..B or A^..B with two commit hashes")
	}
	start, err := git.inspectCommit(ctx, source, left)
	if err != nil {
		return syncPlan{}, fmt.Errorf("range start: %w", err)
	}
	end, err := git.inspectCommit(ctx, source, right)
	if err != nil {
		return syncPlan{}, fmt.Errorf("range end: %w", err)
	}
	// Check A itself even for A^..B. Two siblings can share A's parent.
	out, err := git.run(ctx, source.root, nil, "merge-base", "--is-ancestor", start.id, end.id)
	if err != nil {
		return syncPlan{}, err
	}
	if out.ExitCode == 1 {
		return syncPlan{}, errors.New("range start must be an ancestor of the end in the local source history")
	}
	if out.ExitCode != 0 {
		return syncPlan{}, gitError("merge-base", out)
	}
	plan := syncPlan{rangeSpec: spec}
	if start.id == end.id && !inclusive {
		return plan, nil
	}
	// Walk backwards so a merge is reported before either of its branches.
	raw, err := git.read(ctx, source.root, "rev-list", "--ancestry-path", "--topo-order",
		"--no-commit-header", commitFormat, start.id+".."+end.id, "--")
	if err != nil {
		return syncPlan{}, fmt.Errorf("read source range: %w", err)
	}
	for line := range strings.Lines(string(raw)) {
		c, err := parseCommit(strings.TrimSuffix(line, "\n"))
		if err != nil {
			return syncPlan{}, err
		}
		plan.commits = append(plan.commits, c)
	}
	if inclusive {
		plan.commits = append(plan.commits, start)
	}
	expected := end.id
	for _, c := range plan.commits {
		if len(c.parents) > 1 {
			return syncPlan{}, fmt.Errorf("range contains merge commit %s, select ordinary commits with a comma-separated list instead", c.id)
		}
		if err := c.checkParent(); err != nil {
			return syncPlan{}, err
		}
		if c.id != expected {
			return syncPlan{}, errors.New("incomplete local commit range")
		}
		expected = c.parents[0]
	}
	if !inclusive && expected != start.id {
		return syncPlan{}, errors.New("incomplete local commit range")
	}
	slices.Reverse(plan.commits)
	plan.steps = []mergeStep{{base: expected, tip: end.id}}
	return plan, nil
}
