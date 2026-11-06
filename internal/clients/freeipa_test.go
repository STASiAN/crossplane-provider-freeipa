package clients

import (
	"os"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestProviderConfiguration(t *testing.T) {
	const pem = "-----BEGIN CERTIFICATE-----\nMIIB\n-----END CERTIFICATE-----\n"
	dir := t.TempDir()

	got, err := providerConfiguration(map[string]any{
		"host":           "ipa.example.com",
		"username":       "admin",
		"password":       "secret",
		"insecure":       "true",
		"ca_certificate": pem,
		"unknown":        "ignored",
	}, dir)
	if err != nil {
		t.Fatal(err)
	}
	path, _ := got["ca_certificate"].(string)
	if !strings.HasPrefix(path, dir) {
		t.Fatalf("CA certificate written to %q, want a file under %q", path, dir)
	}
	b, err := os.ReadFile(path) //nolint:gosec // test file
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != pem {
		t.Errorf("CA certificate file holds %q", b)
	}
	want := map[string]any{
		"host":           "ipa.example.com",
		"username":       "admin",
		"password":       "secret",
		"insecure":       true,
		"ca_certificate": path,
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}

	// The same content maps to the same file.
	again, err := providerConfiguration(map[string]any{"ca_certificate": pem}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if again["ca_certificate"] != path {
		t.Errorf("got %v, want %s", again["ca_certificate"], path)
	}

	// A path is passed through.
	got, err = providerConfiguration(map[string]any{"ca_certificate": "/etc/ipa/ca.crt", "insecure": false}, dir)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(map[string]any{"ca_certificate": "/etc/ipa/ca.crt", "insecure": false}, got); diff != "" {
		t.Errorf("-want +got:\n%s", diff)
	}
}
