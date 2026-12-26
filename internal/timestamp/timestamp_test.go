package timestamp

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/dynamatt/provenance/internal/timestamp/timestamptest"
)

func authority(t *testing.T) *timestamptest.Authority {
	t.Helper()
	a, err := timestamptest.New()
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestRequestAndCheck(t *testing.T) {
	a := authority(t)
	at := time.Date(2026, 12, 26, 1, 2, 3, 0, time.UTC)
	a.Now = func() time.Time { return at }
	srv := httptest.NewServer(a)
	defer srv.Close()
	roots, err := Roots(a.PEM)
	if err != nil {
		t.Fatal(err)
	}
	hash := Hash([]byte("signed"))
	token, err := Request(http.DefaultClient, srv.URL, hash, roots)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Check(token, hash, roots)
	if err != nil || !got.Equal(at) {
		t.Errorf("Check = %v, %v; want %v", got, err, at)
	}
	fails := func(name string, token, hash []byte, a *timestamptest.Authority, want string) {
		t.Helper()
		roots, _ := Roots(a.PEM)
		if _, err := Check(token, hash, roots); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %s", name, err, want)
		}
	}
	fails("another hash", token, Hash([]byte("other")), a, "of something else")
	fails("another authority", token, hash, authority(t), "isn't one the project trusts")
	fails("no token", []byte("x"), hash, a, "not a timestamp token")
	late, err := a.Token(hash, time.Date(2061, 1, 1, 0, 0, 0, 0, time.UTC), nil)
	if err != nil {
		t.Fatal(err)
	}
	fails("after the certificate expired", late, hash, a, "isn't one the project trusts")
	// Every byte is covered, but for encoding choices: no change to a
	// token gives another time.
	for i := range token {
		b := append([]byte(nil), token...)
		b[i] ^= 1
		if got, err := Check(b, hash, roots); err == nil && !got.Equal(at) {
			t.Fatalf("byte %d changed: accepted at %v", i, got)
		}
	}
}

// OpenSSL's own authority, an independent implementation, is understood,
// and it checks ours.
func TestOpenSSL(t *testing.T) {
	openssl, err := exec.LookPath("openssl")
	if err != nil {
		t.Skip("no openssl")
	}
	dir := t.TempDir()
	run := func(args ...string) {
		t.Helper()
		c := exec.Command(openssl, args...)
		c.Dir = dir
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("openssl %v: %v\n%s", args, err, out)
		}
	}
	write := func(name string, b []byte) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(name string) []byte {
		t.Helper()
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write("data", []byte("signed"))
	write("serial", []byte("01\n"))
	write("c.cnf", []byte(`[req]
distinguished_name=dn
[dn]
[ca]
basicConstraints=critical,CA:true
[leaf]
extendedKeyUsage=critical,timeStamping
keyUsage=critical,digitalSignature
[tsa]
default_tsa=t
[t]
serial=serial
signer_digest=sha256
default_policy=1.2.3.4
digests=sha256
accuracy=secs:1,millisecs:500
clock_precision_digits=3
ordering=yes
tsa_name=yes
ess_cert_id_alg=sha256
`))
	run("req", "-x509", "-newkey", "rsa:2048", "-nodes", "-keyout", "ca.key", "-out", "ca.pem", "-subj", "/CN=Root", "-days", "30", "-config", "c.cnf", "-extensions", "ca")
	run("req", "-new", "-newkey", "rsa:2048", "-nodes", "-keyout", "tsa.key", "-out", "tsa.csr", "-subj", "/CN=TSA", "-config", "c.cnf")
	run("x509", "-req", "-in", "tsa.csr", "-CA", "ca.pem", "-CAkey", "ca.key", "-CAcreateserial", "-out", "tsa.pem", "-days", "20", "-extfile", "c.cnf", "-extensions", "leaf")
	run("ts", "-query", "-data", "data", "-sha256", "-cert", "-out", "q.tsq")
	run("ts", "-reply", "-config", "c.cnf", "-queryfile", "q.tsq", "-signer", "tsa.pem", "-inkey", "tsa.key", "-token_out", "-out", "token")
	roots, err := Roots(string(read("ca.pem")))
	if err != nil {
		t.Fatal(err)
	}
	at, err := Check(read("token"), Hash([]byte("signed")), roots)
	if err != nil || time.Since(at).Abs() > time.Hour {
		t.Errorf("OpenSSL's token: %v, %v", at, err)
	}

	a := authority(t)
	token, err := a.Token(Hash([]byte("signed")), time.Now().Add(-time.Minute), nil)
	if err != nil {
		t.Fatal(err)
	}
	write("ours", token)
	write("ours.pem", []byte(a.PEM))
	run("cms", "-verify", "-inform", "DER", "-in", "ours", "-CAfile", "ours.pem", "-purpose", "any", "-out", "info")
}
