package day0

import (
	"context"
	"fmt"
	"net/url"
	"slices"
	"strings"
	"testing"
)

func TestC112_ActivateWoodpeckerRequiresConfirmedIdentity(t *testing.T) {
	const (
		linked          = `{"id":7,"active":true,"forge_remote_id":"42"}`
		linkedElsewhere = `{"id":7,"active":true,"forge_remote_id":"24"}`
		inactive        = `{"id":7,"active":false,"forge_remote_id":"42"}`
	)
	for _, tc := range []struct {
		name, initial, reread string
		status                int
		deleteFails           bool
		wantErr               bool
		wantLookups           int
	}{
		{name: "move confirms active matching repository", initial: linkedElsewhere, reread: linked, status: 204, wantLookups: 2},
		{name: "move leaves a stale remote ID", initial: linkedElsewhere, reread: linkedElsewhere, status: 204, wantErr: true, wantLookups: 2},
		{name: "move leaves an inactive entry", initial: linkedElsewhere, reread: inactive, status: 200, wantErr: true, wantLookups: 2},
		{name: "conflict with active matching entry", reread: linked, status: 409, wantLookups: 2},
		{name: "conflict with a different remote ID", reread: linkedElsewhere, status: 409, wantErr: true, wantLookups: 2},
		{name: "create accepted without active entry", reread: inactive, status: 201, wantErr: true, wantLookups: 2},
		{name: "delete inactive entry fails", initial: inactive, deleteFails: true, wantErr: true, wantLookups: 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := &Config{ForgejoHost: "forgejo.test", WoodpeckerHost: "woodpecker.test", TraefikLBIP: "192.0.2.1"}
			r := newFakeInstallRunner()
			lookups, posts := 0, 0
			r.onCurl = func(args []string) (string, string, error) {
				req, err := url.Parse(args[len(args)-1])
				if err != nil {
					t.Fatal(err)
				}
				method := args[slices.Index(args, "-X")+1]
				switch method + " " + req.Path {
				case "GET /api/v1/repos/test-admin/test-project":
					return "{\"id\":42}\n200\n", "", nil
				case "GET /api/repos/lookup/test-admin/test-project":
					lookups++
					body := tc.initial
					if lookups > 1 {
						body = tc.reread
					}
					if body == "" {
						return "\n404\n", "", nil
					}
					return body + "\n200\n", "", nil
				case "POST /api/repos/7/move":
					if req.Query().Get("to") != "test-admin/test-project" {
						t.Errorf("unexpected move target %s", req.RawQuery)
					}
					return fmt.Sprintf("\n%d\n", tc.status), "", nil
				case "DELETE /api/repos/7":
					return "\n503\n", "", nil
				case "POST /api/repos":
					posts++
					if req.Query().Get("forge_remote_id") != "42" {
						t.Errorf("unexpected activation ID %s", req.RawQuery)
					}
					status := tc.status
					if tc.deleteFails {
						status = 409
					}
					return fmt.Sprintf("\n%d\n", status), "", nil
				default:
					t.Fatalf("unexpected request: %s %s", method, req.Path)
					return "", "", nil
				}
			}
			err := activateWoodpeckerRepo(context.Background(), cfg, r, "fake-wp-token", "test-admin/test-project")
			if (err != nil) != tc.wantErr || lookups != tc.wantLookups {
				t.Errorf("err=%v, lookups=%d; wantErr=%t, wantLookups=%d", err, lookups, tc.wantErr, tc.wantLookups)
			}
			if tc.deleteFails && (posts != 0 || err == nil || !strings.Contains(err.Error(), "503")) {
				t.Fatalf("failed DELETE must stop before activation, got err=%v, POST calls=%d", err, posts)
			}
		})
	}
}
