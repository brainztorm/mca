package core

import (
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/subtle"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// SignatureError est un refus de signature : réponse 403 « signature refusée ». Toute autre panne (clé illisible, base 64 invalide) est une
// exception non gérée en Python, donc une réponse 500 : elle est signalée ici par un panic.
type SignatureError struct{ Msg string }

func (e *SignatureError) Error() string { return e.Msg }

func sigErr(format string, a ...any) error { return &SignatureError{fmt.Sprintf(format, a...)} }

var (
	sigInputRe = regexp.MustCompile(`^\s*([A-Za-z0-9_-]+)=(\(.*)$`)
	sigRe      = regexp.MustCompile(`([A-Za-z0-9_-]+)=:([A-Za-z0-9+/=]+):`)
	compsRe    = regexp.MustCompile(`^\(([^)]*)\)`)
	quotedRe   = regexp.MustCompile(`"([^"]+)"`)
	createdRe  = regexp.MustCompile(`;created=(\d+)`)
	sha256Re   = regexp.MustCompile(`sha-256=:([A-Za-z0-9+/=]+):`)
	sha512Re   = regexp.MustCompile(`sha-512=:([A-Za-z0-9+/=]+):`)
)

func b64(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		panic("binascii.Error: Incorrect padding") // exception non gérée en Python : réponse 500
	}
	return b
}

func parseSigHeaders(headers map[string]string) (label, params string, sig []byte, err error) {
	mi := sigInputRe.FindStringSubmatch(headers["signature-input"])
	ms := sigRe.FindStringSubmatch(headers["signature"])
	if mi == nil || ms == nil {
		return "", "", nil, sigErr("en-têtes Signature/Signature-Input absents ou illisibles")
	}
	if ms[1] != mi[1] {
		return "", "", nil, sigErr("étiquettes de signature différentes")
	}
	return mi[1], strings.TrimSpace(mi[2]), b64(ms[2]), nil
}

func signatureBase(method, path, query, authority string, headers map[string]string, params string) ([]byte, []string, error) {
	m := compsRe.FindStringSubmatch(params)
	if m == nil {
		return nil, nil, sigErr("liste de composants illisible")
	}
	var comps []string
	for _, q := range quotedRe.FindAllStringSubmatch(m[1], -1) {
		comps = append(comps, q[1])
	}
	if len(comps) == 0 {
		return nil, nil, sigErr("aucun composant signé")
	}
	var lines []string
	for _, c := range comps {
		var v string
		switch {
		case c == "@method":
			v = strings.ToUpper(method)
		case c == "@path":
			v = path
		case c == "@query":
			v = "?" + query
		case c == "@authority":
			v = authority
		case c == "@target-uri":
			proto := "http"
			if p, ok := headers["x-forwarded-proto"]; ok {
				proto = p
			}
			v = proto + "://" + authority + path
			if query != "" {
				v += "?" + query
			}
		case c == "@request-target":
			v = path
			if query != "" {
				v += "?" + query
			}
		case strings.HasPrefix(c, "@"):
			return nil, nil, sigErr("composant non géré : %s", c)
		default:
			h, ok := headers[c]
			if !ok {
				return nil, nil, sigErr("en-tête signé absent : %s", c)
			}
			v = strings.TrimFunc(h, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\v' || r == '\f' })
		}
		lines = append(lines, fmt.Sprintf(`"%s": %s`, c, v))
	}
	lines = append(lines, `"@signature-params": `+params)
	return []byte(strings.Join(lines, "\n")), comps, nil
}

func verifyContentDigest(headers map[string]string, body []byte) error {
	cd := headers["content-digest"]
	ok := false
	if m := sha256Re.FindStringSubmatch(cd); m != nil {
		sum := sha256.Sum256(body)
		if subtle.ConstantTimeCompare(b64(m[1]), sum[:]) != 1 {
			return sigErr("Content-Digest ne correspond pas au corps")
		}
		ok = true
	}
	if m := sha512Re.FindStringSubmatch(cd); m != nil {
		sum := sha512.Sum512(body)
		if subtle.ConstantTimeCompare(b64(m[1]), sum[:]) != 1 {
			return sigErr("Content-Digest ne correspond pas au corps")
		}
		ok = true
	}
	if !ok {
		return sigErr("Content-Digest absent ou algorithme non géré")
	}
	return nil
}

// VerifyWoodpeckerSignature lève un *SignatureError si la requête n'est pas signée par la clé publique Ed25519 donnée (échec fermé : sans clé
// publique, aucune requête n'est acceptée). Une clé illisible ou d'un autre type provoque un panic (réponse 500, comme en Python).
func VerifyWoodpeckerSignature(method, path, query, authority string, headers map[string]string, body, publicKeyPEM []byte, now float64, maxSkew int) error {
	if len(publicKeyPEM) == 0 {
		return sigErr("clé publique Woodpecker non configurée")
	}
	_, params, sig, err := parseSigHeaders(headers)
	if err != nil {
		return err
	}
	base, comps, err := signatureBase(method, path, query, authority, headers, params)
	if err != nil {
		return err
	}
	has := false
	for _, c := range comps {
		has = has || c == "content-digest"
	}
	if !has {
		return sigErr("le corps n'est pas couvert par la signature")
	}
	if err := verifyContentDigest(headers, body); err != nil {
		return err
	}
	m := createdRe.FindStringSubmatch(params)
	if m == nil {
		return sigErr("horodatage 'created' absent")
	}
	created, _ := strconv.ParseFloat(m[1], 64)
	if math.Abs(now-created) > float64(maxSkew) {
		return sigErr("signature expirée")
	}
	block, _ := pem.Decode(publicKeyPEM)
	if block == nil || block.Type != "PUBLIC KEY" {
		panic("ValueError: Unable to load PEM file")
	}
	pub, perr := x509.ParsePKIXPublicKey(block.Bytes)
	key, isEd := pub.(ed25519.PublicKey)
	if perr != nil || !isEd {
		panic("TypeError: la clé publique n'est pas une clé Ed25519")
	}
	if len(sig) != ed25519.SignatureSize || !ed25519.Verify(key, base, sig) {
		return sigErr("signature invalide")
	}
	return nil
}
