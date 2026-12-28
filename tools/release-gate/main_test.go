package main

import (
	"io"
	"testing"
)

func TestRunCLIRejectsInvalidArgumentsBeforeNetwork(t *testing.T) {
	for _, args := range [][]string{
		{},
		{"--repo", "owner/repo", "--sha", "main"},
		{"--repo", "../repo", "--sha", testSHA},
		{"--repo", "owner/repo", "--sha", testSHA, "--timeout", "0s"},
		{"--repo", "owner/repo", "--sha", testSHA, "--poll-interval", "11m"},
		{"--repo", "owner/repo", "--sha", testSHA, "extra"},
	} {
		if got := runCLI(args, io.Discard, io.Discard); got != 2 {
			t.Fatalf("runCLI(%q) = %d, want usage refusal", args, got)
		}
	}
}

func FuzzRunCLIInvalidSHA(f *testing.F) {
	for _, seed := range []string{"", "main", "012345", "--help", "a\nb"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, sha string) {
		if shaPattern.MatchString(sha) {
			t.Skip("valid SHAs belong to the fake HTTP API tests")
		}
		if got := runCLI([]string{"--repo", "owner/repo", "--sha", sha}, io.Discard, io.Discard); got != 2 {
			t.Fatalf("invalid SHA %q returned %d, want 2", sha, got)
		}
	})
}
