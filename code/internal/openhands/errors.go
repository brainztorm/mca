// Package openhands pilote un serveur openhands-agent-server éphémère sur 127.0.0.1 via HTTP et WebSocket.
package openhands

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"strings"
	"syscall"
)

// APIError représente une erreur renvoyée par openhands-agent-server, un événement d'erreur de conversation ou l'API LLM.
type APIError struct {
	Operation  string
	StatusCode int
	ErrorType  string
	ErrorCode  string
	Message    string
	Err        error
}

func (e *APIError) Error() string {
	var parts []string
	if e.Operation != "" {
		parts = append(parts, e.Operation)
	}
	if e.StatusCode > 0 {
		parts = append(parts, fmt.Sprintf("HTTP %d", e.StatusCode))
	}
	if e.ErrorType != "" {
		parts = append(parts, e.ErrorType)
	}
	if e.ErrorCode != "" && e.ErrorCode != e.ErrorType {
		parts = append(parts, e.ErrorCode)
	}
	if e.Message != "" {
		parts = append(parts, e.Message)
	}
	if e.Err != nil {
		parts = append(parts, e.Err.Error())
	}
	if len(parts) == 0 {
		return "openhands error"
	}
	return strings.Join(parts, ": ")
}

func (e *APIError) Unwrap() error {
	return e.Err
}

// TypeName retourne un identifiant court de catégorie d'erreur (sans données sensibles) pour les diagnostics.
func (e *APIError) TypeName() string {
	if e.ErrorType != "" {
		return e.ErrorType
	}
	if e.ErrorCode != "" {
		return e.ErrorCode
	}
	if e.StatusCode > 0 {
		return fmt.Sprintf("HTTP%d", e.StatusCode)
	}
	return "APIError"
}

type rawNestedError struct {
	Type       json.RawMessage `json:"type"`
	Code       json.RawMessage `json:"code"`
	Message    json.RawMessage `json:"message"`
	Detail     json.RawMessage `json:"detail"`
	StatusCode int             `json:"status_code"`
}

type rawAPIError struct {
	Error     json.RawMessage `json:"error"`
	ErrorType json.RawMessage `json:"error_type"`
	Type      json.RawMessage `json:"type"`
	Code      json.RawMessage `json:"code"`
	Message   json.RawMessage `json:"message"`
	Detail    json.RawMessage `json:"detail"`
}

func rawToString(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return ""
	}
	var s string
	if err := json.Unmarshal(trimmed, &s); err == nil {
		return s
	}
	var n float64
	if err := json.Unmarshal(trimmed, &n); err == nil {
		return fmt.Sprintf("%.0f", n)
	}
	return string(trimmed)
}

// ParseAPIError extrait les métadonnées d'erreur JSON OpenAI / FastAPI / OpenHands d'un corps HTTP non-2xx.
func ParseAPIError(statusCode int, body []byte, op string) *APIError {
	apiErr := &APIError{
		Operation:  op,
		StatusCode: statusCode,
	}
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return apiErr
	}

	var parsed rawAPIError
	if err := json.Unmarshal(body, &parsed); err == nil {
		// Format OpenAI : {"error": {"type": "...", "code": "...", "message": "..."}}
		errTrimmed := bytes.TrimSpace(parsed.Error)
		if len(errTrimmed) > 0 && errTrimmed[0] == '{' {
			var nested rawNestedError
			if json.Unmarshal(errTrimmed, &nested) == nil {
				apiErr.ErrorType = rawToString(nested.Type)
				apiErr.ErrorCode = rawToString(nested.Code)
				apiErr.Message = rawToString(nested.Message)
				if apiErr.Message == "" {
					apiErr.Message = rawToString(nested.Detail)
				}
				return apiErr
			}
		}
		// Format OpenHands / FastAPI : {"error": "...", "detail": "...", "type": "...", "code": "..."}
		apiErr.ErrorType = rawToString(parsed.ErrorType)
		if apiErr.ErrorType == "" {
			apiErr.ErrorType = rawToString(parsed.Type)
		}
		apiErr.ErrorCode = rawToString(parsed.Code)
		if msg := rawToString(parsed.Message); msg != "" {
			apiErr.Message = msg
		} else if msg := rawToString(parsed.Detail); msg != "" {
			apiErr.Message = msg
		} else if msg := rawToString(parsed.Error); msg != "" {
			apiErr.Message = msg
		}
		if apiErr.Message != "" || apiErr.ErrorType != "" || apiErr.ErrorCode != "" {
			return apiErr
		}
	}

	if len(trimmed) > 300 {
		trimmed = trimmed[:300]
	}
	apiErr.Message = trimmed
	return apiErr
}

// Codes et types JSON OpenAI / OpenHands correspondant à des pannes d'infrastructure ou de transport.
var infraErrorTypes = map[string]bool{
	"rate_limit_exceeded":   true,
	"rate_limit_error":      true,
	"insufficient_quota":    true,
	"server_error":          true,
	"service_unavailable":   true,
	"timeout":               true,
	"request_timeout":       true,
	"api_connection_error":  true,
	"connection_error":      true,
	"authentication_error":  true,
	"permission_error":      true,
	"overloaded_error":      true,
	"internal_error":        true,
	"internal_server_error": true,
	"bad_gateway":           true,
	"gateway_timeout":       true,
	"read_error":            true,
	"remote_protocol_error": true,
}

// Mots-clés des classes d'exception Python/SDK historiques (worker/common.go INFRA_ERRORS).
var infraClassKeywords = []string{
	"Timeout",
	"Connection",
	"APIConnection",
	"ServiceUnavailable",
	"RateLimit",
	"InternalServerError",
	"ReadError",
	"RemoteProtocolError",
	"AuthenticationError",
	"PermissionDeniedError",
	"BadGateway",
	"GatewayTimeout",
}

// Indices textuels explicites d'erreur réseau/transport dans un message d'erreur JSON.
var infraMessageFragments = []string{
	"connection refused",
	"connection reset",
	"broken pipe",
	"i/o timeout",
	"timed out",
	"service unavailable",
	"rate limit",
	"too many requests",
	"bad gateway",
	"gateway timeout",
	"remote protocol error",
	"tls handshake",
	"x509:",
	"no such host",
	"network is unreachable",
	"host is unreachable",
	"temporary failure in name resolution",
	"unexpected eof",
}

// IsInfraHTTPStatus renvoie vrai pour les statuts HTTP traduisant une panne d'infrastructure / accès / saturation.
func IsInfraHTTPStatus(code int) bool {
	if code == 401 || code == 403 || code == 408 || code == 429 {
		return true
	}
	return code >= 500 && code <= 599
}

// IsInfraError classe une erreur en panne d'infrastructure transitoire (true) ou erreur applicative (false).
//
// Couvre :
//   - codes HTTP 401, 403, 408, 429, 5xx ;
//   - erreurs réseau, DNS, TLS et sockets (net.Error, DNSError, OpError, x509/tls, ECONNREFUSED/ECONNRESET/ETIMEDOUT...) ;
//   - timeouts (context.DeadlineExceeded, net.Error.Timeout) ;
//   - erreurs JSON OpenHands / OpenAI de catégorie infrastructure / quota / authentification / transport.
func IsInfraError(err error) bool {
	if err == nil {
		return false
	}

	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	// Erreurs API structurées (HTTP ou événements JSON OpenHands/OpenAI)
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		if IsInfraHTTPStatus(apiErr.StatusCode) {
			return true
		}
		if isInfraToken(apiErr.ErrorType) || isInfraToken(apiErr.ErrorCode) {
			return true
		}
		if isInfraMessage(apiErr.Message) {
			return true
		}
		if apiErr.Err != nil && IsInfraError(apiErr.Err) {
			return true
		}
		return false
	}

	// Erreurs réseau / DNS / transport
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return true
	}
	var opErr *net.OpError
	if errors.As(err, &opErr) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		return true
	}

	// Erreurs TLS / certificats
	var unknownAuth x509.UnknownAuthorityError
	var certInvalid x509.CertificateInvalidError
	var hostErr x509.HostnameError
	var sysRoots x509.SystemRootsError
	var tlsRecErr tls.RecordHeaderError
	var tlsCertErr *tls.CertificateVerificationError
	if errors.As(err, &unknownAuth) ||
		errors.As(err, &certInvalid) ||
		errors.As(err, &hostErr) ||
		errors.As(err, &sysRoots) ||
		errors.As(err, &tlsRecErr) ||
		errors.As(err, &tlsCertErr) {
		return true
	}

	// Erreurs syscall réseau bas niveau
	for _, errno := range []syscall.Errno{
		syscall.ECONNREFUSED,
		syscall.ECONNRESET,
		syscall.ECONNABORTED,
		syscall.EPIPE,
		syscall.ETIMEDOUT,
		syscall.ENETUNREACH,
		syscall.EHOSTUNREACH,
		syscall.ENETDOWN,
		syscall.EHOSTDOWN,
	} {
		if errors.Is(err, errno) {
			return true
		}
	}

	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}

	var urlErr *url.Error
	if errors.As(err, &urlErr) {
		if urlErr.Timeout() {
			return true
		}
		if urlErr.Err != nil && IsInfraError(urlErr.Err) {
			return true
		}
	}

	return false
}

func isInfraToken(tok string) bool {
	if tok == "" {
		return false
	}
	low := strings.ToLower(strings.TrimSpace(tok))
	if infraErrorTypes[low] {
		return true
	}
	for _, kw := range infraClassKeywords {
		if strings.Contains(tok, kw) || strings.Contains(low, strings.ToLower(kw)) {
			return true
		}
	}
	return false
}

func isInfraMessage(msg string) bool {
	if msg == "" {
		return false
	}
	for _, kw := range infraClassKeywords {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	low := strings.ToLower(msg)
	for _, frag := range infraMessageFragments {
		if strings.Contains(low, frag) {
			return true
		}
	}
	return false
}

// ErrorTypeName renvoie un nom d'erreur synthétique pour les rapports contrôleur.
func ErrorTypeName(err error) string {
	if err == nil {
		return ""
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr.TypeName()
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "TimeoutError"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "DNSError"
	}
	var netErr net.Error
	if errors.As(err, &netErr) {
		if netErr.Timeout() {
			return "TimeoutError"
		}
		return "ConnectionError"
	}
	return fmt.Sprintf("%T", err)
}
