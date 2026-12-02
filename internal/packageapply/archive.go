package packageapply

import (
	"errors"

	"github.com/MarcosAlves90/polis/v6/internal/packageverify"
	"github.com/MarcosAlves90/polis/v6/internal/signature"
)

// ArchiveError distinguishes a failure to authenticate or verify the input
// from consumer validation or repository errors.
type ArchiveError struct{ cause error }

func (e *ArchiveError) Error() string { return "verify package: " + e.cause.Error() }
func (e *ArchiveError) Unwrap() error { return e.cause }

func loadConsumerArchive(path string, opts Options) (packageverify.Package, error) {
	if (opts.SignaturePath == "") != (opts.TrustedKeyPath == "") {
		return packageverify.Package{}, &ArchiveError{errors.New("both a signature and trusted public key are required")}
	}
	var raw []byte
	if opts.SignaturePath != "" {
		var err error
		raw, err = signature.ReadVerifiedArtifact(path, opts.SignaturePath, opts.TrustedKeyPath)
		if err != nil {
			return packageverify.Package{}, &ArchiveError{err}
		}
	}
	if opts.OnVerifyArchive != nil {
		opts.OnVerifyArchive()
	}
	var pkg packageverify.Package
	var err error
	if raw != nil {
		pkg, err = packageverify.LoadBytes(raw)
	} else {
		pkg, err = packageverify.Load(path)
	}
	if err != nil {
		return packageverify.Package{}, &ArchiveError{err}
	}
	if opts.OnArchiveVerified != nil {
		opts.OnArchiveVerified()
	}
	return pkg, nil
}
