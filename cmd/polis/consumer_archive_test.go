package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type consumerProgressWriter struct {
	bytes.Buffer
	onStructure func()
}

func (w *consumerProgressWriter) Write(p []byte) (int, error) {
	if w.onStructure != nil && bytes.Contains(p, []byte("verify the delivery artifact")) {
		change := w.onStructure
		w.onStructure = nil
		change()
	}
	return w.Buffer.Write(p)
}

func TestSignedConsumerCommandsUseOneVerifiedSnapshotPerInvocation(t *testing.T) {
	repo, built := buildV6CLIArtifact(t)
	privateKey, publicKey := writeCLIKeyPair(t)
	original, err := os.ReadFile(built.Path)
	if err != nil {
		t.Fatal(err)
	}
	signaturePath := filepath.Join(t.TempDir(), "delivery.sig")
	runCLIJSON(t, "sign", "--key", privateKey, "--out", signaturePath, "--format", "json", built.Path)

	// A replacement after authentication must not reach the parser in this
	// invocation, and a new invocation must authenticate again.
	replacement := []byte("not the authenticated archive")
	args := []string{"--repo", repo, "--signature", signaturePath, "--trusted-key", publicKey, built.Path}
	progress := consumerProgressWriter{onStructure: func() {
		if err := os.WriteFile(built.Path, replacement, 0o600); err != nil {
			t.Fatal(err)
		}
	}}
	var out bytes.Buffer
	if got := run(append([]string{"preflight"}, args...), &out, &progress); got != exitPass || progress.onStructure != nil {
		t.Fatalf("preflight did not use its authenticated snapshot: code=%d stdout=%s stderr=%s", got, &out, &progress)
	}
	assertFileContents(t, filepath.Join(repo, "app.txt"), "base\n")
	out.Reset()
	progress.Reset()
	if got := run(append([]string{"apply"}, args...), &out, &progress); got != exitInvalidArtifact || !strings.Contains(progress.String(), "signature artifact digest mismatch") {
		t.Fatalf("apply did not independently authenticate: code=%d stdout=%s stderr=%s", got, &out, &progress)
	}
	assertFileContents(t, filepath.Join(repo, "app.txt"), "base\n")

	if err := os.WriteFile(built.Path, original, 0o600); err != nil {
		t.Fatal(err)
	}
	assertCLITextContains(t, append([]string{"apply"}, args...), "POLIS APPLY: PASS")
	assertFileContents(t, filepath.Join(repo, "app.txt"), "changed\n")
}

func TestSignedConsumerCommandsRejectMalformedArchiveBeforeRepositoryValidation(t *testing.T) {
	dir := t.TempDir()
	archive := filepath.Join(dir, "malformed.polis")
	if err := os.WriteFile(archive, []byte("not an archive"), 0o600); err != nil {
		t.Fatal(err)
	}
	privateKey, publicKey := writeCLIKeyPair(t)
	signaturePath := filepath.Join(dir, "malformed.sig")
	runCLIJSON(t, "sign", "--key", privateKey, "--out", signaturePath, "--format", "json", archive)
	for _, cmd := range []string{"preflight", "apply"} {
		t.Run(cmd, func(t *testing.T) {
			var out, stderr bytes.Buffer
			got := run([]string{cmd, "--repo", filepath.Join(dir, "missing"), "--signature", signaturePath, "--trusted-key", publicKey, "--format", "json", archive}, &out, &stderr)
			if got != exitInvalidArtifact || !strings.Contains(stderr.String(), "open POLIS archive") || out.Len() != 0 {
				t.Fatalf("code=%d stdout=%s stderr=%s", got, &out, &stderr)
			}
		})
	}
}
