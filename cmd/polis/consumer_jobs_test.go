package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestConsumerCLIJobsFlags(t *testing.T) {
	for _, cmd := range []string{"preflight", "apply"} {
		t.Run(cmd, func(t *testing.T) {
			artifact := filepath.Join(t.TempDir(), "missing.polis")
			for _, jobs := range []string{"-1", "0", "17", "abc", "1.5", "999999999999999999999999"} {
				var out, stderr bytes.Buffer
				code := run([]string{cmd, "--jobs", jobs, artifact}, &out, &stderr)
				if code != exitUsage || !strings.Contains(stderr.String(), "jobs") || strings.Contains(stderr.String(), "verify the delivery artifact") {
					t.Fatalf("jobs=%s code=%d stdout=%q stderr=%q", jobs, code, out.String(), stderr.String())
				}
			}
			for _, flags := range [][]string{nil, {"--jobs", "1"}, {"--jobs", "2"}, {"--jobs", "16"}} {
				var out, stderr bytes.Buffer
				code := run(append(append([]string{cmd}, flags...), artifact), &out, &stderr)
				if code != exitInvalidArtifact {
					t.Fatalf("flags=%v code=%d stderr=%q", flags, code, stderr.String())
				}
			}
			var out, stderr bytes.Buffer
			if code := run([]string{cmd, "--help"}, &out, &stderr); code != exitPass || !strings.Contains(out.String(), "--jobs <1..16>") {
				t.Fatalf("help code=%d stdout=%q stderr=%q", code, out.String(), stderr.String())
			}
		})
	}
}
