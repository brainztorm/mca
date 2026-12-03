package day0

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

type installHostsWitness struct {
	*bytes.Buffer
	onWait func()
	waited bool
}

func (w *installHostsWitness) Write(p []byte) (int, error) {
	if !w.waited && bytes.Contains(p, []byte("En attente (10 min max)")) {
		w.waited = true
		w.onWait()
	}
	return w.Buffer.Write(p)
}

func (w *installHostsWitness) WriteString(s string) (int, error) {
	return w.Write([]byte(s))
}

func TestOfflineInstallChecksStoreAndNodesDespiteMarker(t *testing.T) {
	for _, tc := range []struct {
		name          string
		markerMatches bool
		aligned       bool
		inventoryErr  bool
		storeStale    bool
		wantError     string
	}{
		{name: "cache déjà aligné", markerMatches: true, aligned: true},
		{name: "marqueur inchangé et second nœud incomplet", markerMatches: true},
		{name: "nœud toujours incomplet après injection", markerMatches: true, wantError: "manifeste différent ou illisible"},
		{name: "inventaire inaccessible", markerMatches: true, inventoryErr: true, wantError: "inventaire des images illisible"},
		{name: "nouveau marqueur et magasin obsolète"},
		{name: "magasin toujours obsolète après import", storeStale: true, wantError: "manifeste du magasin différent"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newVerifyFamilyFixture(t)
			if err := f.cfg.LoadLocalImageRefs(); err != nil {
				t.Fatal(err)
			}
			manifest, err := os.ReadFile(f.cfg.Manifest)
			if err != nil {
				t.Fatal(err)
			}
			marker := fmt.Sprintf("%x", sha256.Sum256(manifest))[:16]
			worker := "kiac-" + f.cfg.ClusterName + "-worker-1"
			storeRepair := tc.aligned || tc.inventoryErr
			var before, after, markerWrites int
			var loaded []string
			r := &fakeOpsRunner{fn: func(tool string, args ...string) (string, string, error) {
				call := strings.Join(args, " ")
				switch {
				case tool == "kubectl" && strings.Contains(call, "get configmap mca-image-load"):
					if tc.markerMatches {
						return familyOutput(marker)
					}
					return familyOutput("old")
				case tool == "kubectl" && strings.Contains(call, "patch configmap mca-image-load"):
					markerWrites++
					return familyOutput("")
				case tool == "container" && call == "list -a -q":
					return familyOutput(familyNode + "\n" + worker + "\nkiac-foreign-worker-1\n")
				case tool == "container" && strings.HasPrefix(call, "image save") && args[len(args)-1] == f.controllerRef && !storeRepair:
					stale := makeVerifyFamilyImage(t, f.controllerRef, "obsolete")
					writeVerifyFamilyFile(t, args[slices.Index(args, "--output")+1], stale.archive)
					return familyOutput("")
				case tool == "container" && call == "image delete "+f.controllerRef:
					return familyOutput("")
				case tool == "container" && call == "image load --input "+filepath.Join(f.cfg.ImagesDir, "controller-go.tar"):
					storeRepair = !tc.storeStale
					return familyOutput("")
				case tool == "container" && strings.Contains(call, "exec kiac-foreign-worker-1"):
					t.Error("inventaire demandé sur un nœud d'un autre cluster")
					return "", "", errors.New("nœud étranger")
				case tool == "container" && strings.Contains(call, "exec "+worker) && strings.HasSuffix(call, "images ls name=="+f.controllerRef):
					if !storeRepair {
						t.Error("le magasin doit être réaligné avant le contrôle des nœuds")
					}
					if tc.inventoryErr {
						return "", "", errors.New("ctr indisponible")
					}
					if len(loaded) == 0 {
						before++
					} else {
						after++
					}
					if !tc.aligned && (len(loaded) == 0 || tc.wantError != "") {
						return familyOutput("REF TYPE DIGEST SIZE PLATFORMS LABELS\n")
					}
				case tool == "kiac" && strings.HasPrefix(call, "load image "):
					if !storeRepair {
						t.Error("le magasin doit être réaligné avant l'injection")
					}
					loaded = slices.Clone(args[2 : len(args)-2])
					return familyOutput("")
				}
				return f.run(tool, args...)
			}}
			_, err = injectOfflineImages(context.Background(), f.cfg, r, false, &bytes.Buffer{}, true)
			if (tc.wantError == "" && err != nil) || (tc.wantError != "" && (err == nil || !strings.Contains(err.Error(), tc.wantError))) {
				t.Errorf("injection : erreur=%v attendue=%q", err, tc.wantError)
			}
			if wantWrite := tc.markerMatches && !tc.aligned && tc.wantError == ""; (markerWrites == 1) != wantWrite || markerWrites > 1 {
				t.Errorf("rafraîchissement du marqueur : écritures=%d, attendu=%t", markerWrites, wantWrite)
			}
			switch {
			case tc.storeStale:
				if len(loaded) != 0 || before != 0 || after != 0 {
					t.Errorf("actions sur les nœuds malgré un magasin obsolète : %v, lectures=%d", loaded, before+after)
				}
			case !tc.markerMatches:
				if len(loaded) != len(f.images) || !storeRepair {
					t.Errorf("nouvelle injection : magasin aligné=%t images=%v", storeRepair, loaded)
				}
			case tc.inventoryErr:
				if len(loaded) != 0 {
					t.Errorf("injection après échec de lecture : %v", loaded)
				}
			case tc.aligned:
				if before == 0 || len(loaded) != 0 {
					t.Errorf("nœud déjà à jour : lectures=%d images=%v", before, loaded)
				}
			default:
				if before == 0 || after == 0 || !slices.Equal(loaded, []string{f.controllerRef}) || !storeRepair {
					t.Errorf("réparation : magasin aligné=%t avant=%d après=%d images=%v", storeRepair, before, after, loaded)
				}
			}
		})
	}
}
