package ops

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func writeTestVersionsLock(t *testing.T, root, content string) {
	t.Helper()
	lockDir := filepath.Join(root, ".local", "offline-images")
	if err := os.MkdirAll(lockDir, 0o755); err != nil {
		t.Fatalf("création du dossier versions.lock : %v", err)
	}
	if err := os.WriteFile(filepath.Join(lockDir, "versions.lock"), []byte(content), 0o644); err != nil {
		t.Fatalf("écriture de versions.lock : %v", err)
	}
}

func TestResolveRestoreHelperImage(t *testing.T) {
	t.Parallel()
	t.Run("env_override_takes_priority_and_qualifies_short_local", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, strings.Join([]string{
			"LOCALIMAGE\trestore-go\tlocal/mca-restore-go:src-1111",
			"LOCALIMAGE\trestore\tlocal/mca-restore-go:src-2222",
		}, "\n")+"\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": "  local/custom-restore:dev  "}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/custom-restore:dev"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("env_override_keeps_explicit_registry", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": "  ghcr.io/example/mca-restore-go:v1  "}}

		got := o.resolveRestoreHelperImage(root)
		want := "ghcr.io/example/mca-restore-go:v1"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("lock_restore_go", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, strings.Join([]string{
			"LOCALIMAGE\tcontroller\tlocal/mca-controller-go:src-0000",
			"LOCALIMAGE\trestore-go\tdocker.io/local/mca-restore-go:src-7777888877778888",
		}, "\n")+"\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/mca-restore-go:src-7777888877778888"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("lock_restore_fallback", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, "LOCALIMAGE\trestore\tlocal/mca-restore-go:src-legacy\r\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/mca-restore-go:src-legacy"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("lock_restore_go_priority_over_restore", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, strings.Join([]string{
			"LOCALIMAGE\trestore\tlocal/mca-restore-go:src-old",
			"LOCALIMAGE\trestore-go\tlocal/mca-restore-go:src-new",
		}, "\n")+"\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/mca-restore-go:src-new"
		if got != want {
			t.Fatalf("attendu %q (priorité restore-go sur restore), obtenu %q", want, got)
		}
	})

	t.Run("lock_empty_restore_go_falls_back_to_restore", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, strings.Join([]string{
			"LOCALIMAGE\trestore-go\t   ",
			"LOCALIMAGE\trestore\tlocal/mca-restore-go:src-fallback",
		}, "\n")+"\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/mca-restore-go:src-fallback"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("default_fallback_without_lock", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/" + DefaultRestoreImage
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
		if got != "docker.io/local/mca-restore" {
			t.Fatalf("DefaultRestoreImage qualifié incohérent : %q", got)
		}
	})

	t.Run("default_fallback_with_unrelated_lock", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, "LOCALIMAGE\tcontroller\tlocal/mca-controller-go:src-1234\n")
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/" + DefaultRestoreImage
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})

	t.Run("local_go_ref_fallback_on_python_lock", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		writeTestVersionsLock(t, root, "LOCALIMAGE\tcontroller\tdocker.io/local/mca-controller:src-py1234\n")
		refDir := filepath.Join(root, ".local", "bin", "mca-go")
		if err := os.MkdirAll(refDir, 0o755); err != nil {
			t.Fatalf("mkdir: %v", err)
		}
		if err := os.WriteFile(filepath.Join(refDir, "restore-image.ref"), []byte("local/mca-restore-go:src-9585\n"), 0o644); err != nil {
			t.Fatalf("write ref: %v", err)
		}
		o := operation{env: map[string]string{"RESTORE_HELPER_IMAGE": ""}}

		got := o.resolveRestoreHelperImage(root)
		want := "docker.io/local/mca-restore-go:src-9585"
		if got != want {
			t.Fatalf("attendu %q, obtenu %q", want, got)
		}
	})
}

func TestHasRestoreImageExactContainerdMatch(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name  string
		names []string
		image string
		want  bool
	}{
		{
			name:  "short_tag_does_not_satisfy_qualified_ref",
			names: []string{"local/mca-restore-go:test-c121"},
			image: "docker.io/local/mca-restore-go:test-c121",
			want:  false,
		},
		{
			name:  "short_tag_does_not_satisfy_unqualified_local_ref",
			names: []string{"local/mca-restore-go:test-c121"},
			image: "local/mca-restore-go:test-c121",
			want:  false,
		},
		{
			name:  "short_latest_does_not_satisfy_default_ref",
			names: []string{"local/mca-restore-go:latest"},
			image: DefaultRestoreImage,
			want:  false,
		},
		{
			name:  "qualified_exact_tag_matches",
			names: []string{"local/mca-restore-go:test-c121", "docker.io/local/mca-restore-go:test-c121"},
			image: "docker.io/local/mca-restore-go:test-c121",
			want:  true,
		},
		{
			name:  "qualified_exact_tag_matches_short_input",
			names: []string{"docker.io/local/mca-restore-go:test-c121"},
			image: "local/mca-restore-go:test-c121",
			want:  true,
		},
		{
			name:  "qualified_latest_matches_untagged_ref",
			names: []string{"docker.io/local/mca-restore:latest"},
			image: "docker.io/local/mca-restore",
			want:  true,
		},
		{
			name:  "substring_tag_rejected",
			names: []string{"docker.io/local/mca-restore-go:test-c121-other"},
			image: "docker.io/local/mca-restore-go:test-c121",
			want:  false,
		},
		{
			name:  "digest_ref_exact_match_without_latest",
			names: []string{"docker.io/local/mca-restore-go@sha256:0123456789abcdef"},
			image: "docker.io/local/mca-restore-go@sha256:0123456789abcdef",
			want:  true,
		},
		{
			name:  "registry_port_without_tag_expects_latest",
			names: []string{"localhost:5000/mca-restore-go:latest"},
			image: "localhost:5000/mca-restore-go",
			want:  true,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := hasRestoreImage(tc.names, tc.image); got != tc.want {
				t.Fatalf("hasRestoreImage(%v, %q) = %v, attendu %v", tc.names, tc.image, got, tc.want)
			}
		})
	}
}

func TestRestorePodBinaryPathMatchesDockerfile(t *testing.T) {
	t.Parallel()
	if restorePodBinaryPath != "/usr/local/bin/mca-restore" {
		t.Fatalf("restorePodBinaryPath inattendu : %q", restorePodBinaryPath)
	}

	gotArgs := buildRestoreHelperExecArgs(
		"forgejo",
		"forgejo-restauration",
		"/data/git/gitea-repositories",
		"preparer",
		"--zip",
		"/tmp/mca-restauration.zip",
	)
	wantArgs := []string{
		"-n", "forgejo",
		"exec", "-c", "aide", "forgejo-restauration",
		"--", "/usr/local/bin/mca-restore", "preparer",
		"--zip", "/tmp/mca-restauration.zip",
		"--data", "/data",
		"--repos", "/data/git/gitea-repositories",
	}
	if !reflect.DeepEqual(gotArgs, wantArgs) {
		t.Fatalf("arguments exec inattendus :\nobtenu  : %#v\nattendu : %#v", gotArgs, wantArgs)
	}

	dockerfilePath := filepath.Join("..", "..", "..", "cmd", "mca-restore", "Dockerfile")
	raw, err := os.ReadFile(dockerfilePath)
	if err != nil {
		t.Fatalf("lecture de %s impossible : %v", dockerfilePath, err)
	}
	expectedCopy := "COPY mca-restore " + restorePodBinaryPath
	found := false
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == expectedCopy {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("ligne %q absente de %s :\n%s", expectedCopy, dockerfilePath, string(raw))
	}
}
