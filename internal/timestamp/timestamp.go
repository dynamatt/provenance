// Package timestamp gets and checks RFC 3161 timestamps: a token from an
// authority the project trusts, saying that a hash existed at a time
// (DES-0040). Getting one needs the network; checking one doesn't.
package timestamp

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/sha256"
	_ "crypto/sha512" // SHA-384 and SHA-512, for crypto.Hash
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"strings"
	"time"
)

var (
	oidSignedData    = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 7, 2}
	oidTSTInfo       = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 16, 1, 4}
	oidContentType   = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 3}
	oidMessageDigest = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 9, 4}
	oidSHA256        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 1}
	oidSHA384        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 2}
	oidSHA512        = asn1.ObjectIdentifier{2, 16, 840, 1, 101, 3, 4, 2, 3}
)

type messageImprint struct {
	HashAlgorithm pkix.AlgorithmIdentifier
	HashedMessage []byte
}

type request struct {
	Version        int
	MessageImprint messageImprint
	Nonce          *big.Int
	CertReq        bool
}

type response struct {
	Status struct {
		Status       int
		StatusString asn1.RawValue  `asn1:"optional,tag:16"`
		FailInfo     asn1.BitString `asn1:"optional"`
	}
	Token asn1.RawValue `asn1:"optional"`
}

type contentInfo struct {
	ContentType asn1.ObjectIdentifier
	Content     asn1.RawValue `asn1:"explicit,tag:0"`
}

type signedData struct {
	Version          int
	DigestAlgorithms asn1.RawValue
	Encap            struct {
		ContentType asn1.ObjectIdentifier
		Content     asn1.RawValue `asn1:"explicit,optional,tag:0"`
	}
	Certificates asn1.RawValue `asn1:"optional,tag:0"`
	CRLs         asn1.RawValue `asn1:"optional,tag:1"`
	SignerInfos  []signerInfo  `asn1:"set"`
}

type signerInfo struct {
	Version            int
	SID                asn1.RawValue
	DigestAlgorithm    pkix.AlgorithmIdentifier
	SignedAttrs        asn1.RawValue `asn1:"optional,tag:0"`
	SignatureAlgorithm pkix.AlgorithmIdentifier
	Signature          []byte
	UnsignedAttrs      asn1.RawValue `asn1:"optional,tag:1"`
}

type attribute struct {
	Type   asn1.ObjectIdentifier
	Values asn1.RawValue
}

type issuerAndSerial struct {
	Issuer asn1.RawValue
	Serial *big.Int
}

// tstInfo is the start of a TSTInfo: what follows genTime is read apart.
type tstInfo struct {
	Version        int
	Policy         asn1.ObjectIdentifier
	MessageImprint messageImprint
	Serial         *big.Int
	GenTime        asn1.RawValue
	Accuracy       asn1.RawValue `asn1:"optional,tag:16"`
	Ordering       bool          `asn1:"optional"`
	Nonce          *big.Int      `asn1:"optional"`
	TSA            asn1.RawValue `asn1:"optional,explicit,tag:0"`
	Extensions     asn1.RawValue `asn1:"optional,tag:1"`
}

// Roots parses the PEM certificates a project trusts to issue timestamps.
func Roots(pems string) (*x509.CertPool, error) {
	pool := x509.NewCertPool()
	rest, n := []byte(pems), 0
	for {
		var b *pem.Block
		if b, rest = pem.Decode(rest); b == nil {
			break
		}
		c, err := x509.ParseCertificate(b.Bytes)
		if err != nil {
			return nil, err
		}
		pool.AddCert(c)
		n++
	}
	if n == 0 {
		return nil, errors.New("no PEM certificate")
	}
	return pool, nil
}

// Request asks the authority at url for a timestamp of imprint, a SHA-256
// hash, checks what it answers against roots, and returns the token. Only
// the hash is sent.
func Request(client *http.Client, url string, imprint []byte, roots *x509.CertPool) ([]byte, error) {
	nonce, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 63))
	if err != nil {
		return nil, err
	}
	req, err := asn1.Marshal(request{Version: 1, Nonce: nonce, CertReq: true,
		MessageImprint: messageImprint{HashAlgorithm: pkix.AlgorithmIdentifier{Algorithm: oidSHA256, Parameters: asn1.NullRawValue}, HashedMessage: imprint}})
	if err != nil {
		return nil, err
	}
	res, err := client.Post(url, "application/timestamp-query", bytes.NewReader(req))
	if err != nil {
		return nil, fmt.Errorf("the timestamp authority: %w", err)
	}
	defer res.Body.Close()
	body, err := io.ReadAll(io.LimitReader(res.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("the timestamp authority: %w", err)
	}
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("the timestamp authority %s answered %s", url, res.Status)
	}
	var r response
	if _, err := asn1.Unmarshal(body, &r); err != nil {
		return nil, fmt.Errorf("the timestamp authority %s gave no timestamp response: %w", url, err)
	}
	// 0 is granted, 1 granted with modifications.
	if r.Status.Status > 1 || len(r.Token.FullBytes) == 0 {
		return nil, fmt.Errorf("the timestamp authority %s refused, status %d", url, r.Status.Status)
	}
	info, _, err := check(r.Token.FullBytes, imprint, roots)
	if err != nil {
		return nil, fmt.Errorf("the timestamp authority %s: %w", url, err)
	}
	if info.Nonce == nil || info.Nonce.Cmp(nonce) != 0 {
		return nil, fmt.Errorf("the timestamp authority %s answered another request", url)
	}
	return r.Token.FullBytes, nil
}

// Check checks a token: that it is over imprint, a SHA-256 hash, signed by
// a certificate for timestamping that leads to one of roots and was valid
// at the token's time, which it returns.
func Check(token, imprint []byte, roots *x509.CertPool) (time.Time, error) {
	_, t, err := check(token, imprint, roots)
	return t, err
}

func check(token, imprint []byte, roots *x509.CertPool) (*tstInfo, time.Time, error) {
	fail := func(format string, args ...any) (*tstInfo, time.Time, error) {
		return nil, time.Time{}, fmt.Errorf(format, args...)
	}
	var ci contentInfo
	if rest, err := asn1.Unmarshal(token, &ci); err != nil || len(rest) > 0 || !ci.ContentType.Equal(oidSignedData) {
		return fail("not a timestamp token")
	}
	var sd signedData
	if rest, err := asn1.Unmarshal(ci.Content.Bytes, &sd); err != nil || len(rest) > 0 {
		return fail("not a timestamp token")
	}
	var content []byte
	if _, err := asn1.Unmarshal(sd.Encap.Content.Bytes, &content); err != nil || !sd.Encap.ContentType.Equal(oidTSTInfo) {
		return fail("not a timestamp token")
	}
	var info tstInfo
	if rest, err := asn1.Unmarshal(content, &info); err != nil || len(rest) > 0 {
		return fail("its content can't be read")
	}
	if !info.MessageImprint.HashAlgorithm.Algorithm.Equal(oidSHA256) || !bytes.Equal(info.MessageImprint.HashedMessage, imprint) {
		return fail("it is of something else")
	}
	at, err := generalizedTime(info.GenTime)
	if err != nil {
		return fail("its time can't be read: %v", err)
	}
	if len(sd.SignerInfos) != 1 {
		return fail("it has %d signatures, not one", len(sd.SignerInfos))
	}
	si := sd.SignerInfos[0]
	certs, err := x509.ParseCertificates(sd.Certificates.Bytes)
	if err != nil {
		return fail("its certificates can't be read: %v", err)
	}
	cert := signerCert(si, certs)
	if cert == nil {
		return fail("it doesn't hold its signer's certificate")
	}
	if err := verifySignature(si, cert, content); err != nil {
		return fail("%v", err)
	}
	inter := x509.NewCertPool()
	for _, c := range certs {
		inter.AddCert(c)
	}
	if _, err := cert.Verify(x509.VerifyOptions{Roots: roots, Intermediates: inter, CurrentTime: at,
		KeyUsages: []x509.ExtKeyUsage{x509.ExtKeyUsageTimeStamping}}); err != nil {
		return fail("its authority isn't one the project trusts: %v", err)
	}
	return &info, at, nil
}

// signerCert is the certificate si names, by issuer and serial number or
// by subject key identifier.
func signerCert(si signerInfo, certs []*x509.Certificate) *x509.Certificate {
	var is issuerAndSerial
	byIssuer := si.SID.Class == asn1.ClassUniversal && si.SID.Tag == asn1.TagSequence
	if byIssuer {
		if _, err := asn1.Unmarshal(si.SID.FullBytes, &is); err != nil {
			return nil
		}
	}
	for _, c := range certs {
		if byIssuer && c.SerialNumber.Cmp(is.Serial) == 0 && bytes.Equal(c.RawIssuer, is.Issuer.FullBytes) {
			return c
		}
		if !byIssuer && len(c.SubjectKeyId) > 0 && bytes.Equal(c.SubjectKeyId, si.SID.Bytes) {
			return c
		}
	}
	return nil
}

func verifySignature(si signerInfo, cert *x509.Certificate, content []byte) error {
	var hash crypto.Hash
	switch alg := si.DigestAlgorithm.Algorithm; {
	case alg.Equal(oidSHA256):
		hash = crypto.SHA256
	case alg.Equal(oidSHA384):
		hash = crypto.SHA384
	case alg.Equal(oidSHA512):
		hash = crypto.SHA512
	default:
		return fmt.Errorf("it is signed over the hash %v, which isn't supported", alg)
	}
	if len(si.SignedAttrs.FullBytes) == 0 {
		return errors.New("it has no signed attributes")
	}
	// The signature is over the attributes as a SET OF, not as tagged.
	signed := bytes.Clone(si.SignedAttrs.FullBytes)
	signed[0] = 0x31
	var digest []byte
	var typ asn1.ObjectIdentifier
	for rest := si.SignedAttrs.Bytes; len(rest) > 0; {
		var a attribute
		var err error
		if rest, err = asn1.Unmarshal(rest, &a); err != nil {
			return errors.New("its signed attributes can't be read")
		}
		switch {
		case a.Type.Equal(oidMessageDigest):
			if _, err := asn1.Unmarshal(a.Values.Bytes, &digest); err != nil {
				return errors.New("its digest can't be read")
			}
		case a.Type.Equal(oidContentType):
			if _, err := asn1.Unmarshal(a.Values.Bytes, &typ); err != nil {
				return errors.New("its content type can't be read")
			}
		}
	}
	h := hash.New()
	h.Write(content)
	if !typ.Equal(oidTSTInfo) || !bytes.Equal(digest, h.Sum(nil)) {
		return errors.New("its signature is over something else")
	}
	algs := map[x509.PublicKeyAlgorithm]map[crypto.Hash]x509.SignatureAlgorithm{
		x509.RSA:   {crypto.SHA256: x509.SHA256WithRSA, crypto.SHA384: x509.SHA384WithRSA, crypto.SHA512: x509.SHA512WithRSA},
		x509.ECDSA: {crypto.SHA256: x509.ECDSAWithSHA256, crypto.SHA384: x509.ECDSAWithSHA384, crypto.SHA512: x509.ECDSAWithSHA512},
	}
	alg, ok := algs[cert.PublicKeyAlgorithm][hash]
	if !ok {
		return fmt.Errorf("its signature algorithm, %v, isn't supported", cert.PublicKeyAlgorithm)
	}
	if err := cert.CheckSignature(alg, signed, si.Signature); err != nil {
		return errors.New("its signature is not its certificate's")
	}
	return nil
}

// generalizedTime reads a time that may have fractions of a second, which
// encoding/asn1 doesn't.
func generalizedTime(v asn1.RawValue) (time.Time, error) {
	s := string(v.Bytes)
	if v.Tag != asn1.TagGeneralizedTime || !strings.HasSuffix(s, "Z") {
		return time.Time{}, errors.New("not a UTC time")
	}
	layout := "20060102150405Z"
	if strings.Contains(s, ".") {
		layout = "20060102150405.999999999Z"
	}
	return time.Parse(layout, s)
}

// Hash is the SHA-256 of data, what a token is over.
func Hash(data []byte) []byte { sum := sha256.Sum256(data); return sum[:] }
