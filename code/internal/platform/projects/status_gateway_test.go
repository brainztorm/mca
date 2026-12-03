package projects

import (
	"bufio"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestStatusUsesCurrentGatewayWithoutHostDNS(t *testing.T) {
	const (
		gateway    = "192.0.2.42"
		forgejo    = "forgejo.test.local"
		woodpecker = "woodpecker.test.local"
	)
	t.Setenv("TRAEFIK_LB_IP", "")
	t.Setenv("GATEWAY_NS", "")
	var lookups int
	transport := &http.Transport{
		Proxy: http.ProxyURL(&url.URL{Scheme: "http", Host: "proxy.test:3128"}),
		DialContext: func(_ context.Context, _, addr string) (net.Conn, error) {
			if addr != gateway+":80" {
				return nil, fmt.Errorf("adresse périmée : %s", addr)
			}
			client, server := net.Pipe()
			go func() {
				defer func() { _ = server.Close() }()
				r, err := http.ReadRequest(bufio.NewReader(server))
				if err != nil {
					t.Errorf("lecture HTTP : %v", err)
					return
				}
				body := "[]"
				switch {
				case r.Host == forgejo && r.URL.Path == "/api/v1/repos/ci-admin/demo-app/pulls":
					if got := r.Header.Get("Authorization"); got != "token fixture-fj" {
						t.Error("jeton Forgejo issu du précontrôle absent")
					}
					body = `[{"number":42,"title":"PR vue sur Forgejo","state":"open"}]`
				case r.Host == forgejo && strings.HasPrefix(r.URL.Path, "/api/v1/repos/ci-admin/demo-app/"):
				case r.Host == woodpecker && r.URL.Path == "/api/user":
					body = `{"login":"ci-admin"}`
				case r.Host == woodpecker && r.URL.Path == "/api/repos/lookup/ci-admin/demo-app":
					body = `{"id":7,"active":true}`
				case r.Host == woodpecker && r.URL.Path == "/api/repos/7/pipelines":
				default:
					t.Errorf("destination HTTP inattendue : %s %s", r.Host, r.URL.Path)
				}
				_, _ = fmt.Fprintf(server, "HTTP/1.1 200 OK\r\nConnection: close\r\nContent-Length: %d\r\n\r\n%s", len(body), body)
			}()
			return client, nil
		},
	}
	defer transport.CloseIdleConnections()
	deps := &Deps{
		Config: Config{
			Root:            t.TempDir(),
			AdminUser:       "ci-admin",
			ForgejoHost:     forgejo,
			WoodpeckerHost:  woodpecker,
			WoodpeckerToken: "fixture-wp",
		},
		HTTPClient: &http.Client{Transport: transport, Timeout: time.Second},
		RunKubectl: func(args ...string) (string, error) {
			cmd := strings.Join(args, " ")
			switch {
			case strings.Contains(cmd, "get service traefik"):
				if !strings.Contains(cmd, "-n kiac-gateway") {
					t.Errorf("service recherché dans un mauvais namespace : %s", cmd)
				}
				lookups++
				return gateway + "\n", nil
			case strings.Contains(cmd, "get secret mca-forgejo-token"):
				return base64.StdEncoding.EncodeToString([]byte("fixture-fj")), nil
			case strings.Contains(cmd, "exec deploy/mca-controller"):
				return "{}", nil
			default:
				return "", nil
			}
		},
	}
	var out, stderr bytes.Buffer
	if exit := runProjectWith([]string{"status", "demo-app", "--json"}, nil, &out, &stderr, deps); exit != 0 {
		t.Fatalf("status : sortie %d (%s)", exit, stderr.String())
	}
	if lookups != 1 {
		t.Errorf("lectures de la passerelle = %d, attendu 1", lookups)
	}
	var observed struct {
		WoodpeckerDepot int `json:"woodpecker_depot"`
	}
	if err := json.Unmarshal(out.Bytes(), &observed); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "PR vue sur Forgejo") || observed.WoodpeckerDepot != 7 {
		t.Errorf("observations de Forgejo ou Woodpecker manquantes : %s", out.String())
	}
}
