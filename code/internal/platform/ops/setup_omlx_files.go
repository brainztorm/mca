package ops

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func stripKeyNewlines(s string) string {
	return strings.NewReplacer("\r", "", "\n", "").Replace(s)
}

func readSetupKeyFile(path string) string {
	raw, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	token := stripKeyNewlines(string(raw))
	clear(raw)
	return token
}

func (s operation) readOMLXSettingsAPIKey(root string) string {
	raw, err := os.ReadFile(filepath.Join(s.modelBasePath(root), "settings.json"))
	if err != nil {
		return ""
	}
	var doc struct {
		Auth struct {
			APIKey string `json:"api_key"`
		} `json:"auth"`
	}
	err = json.Unmarshal(raw, &doc)
	clear(raw)
	if err != nil {
		return ""
	}
	return stripKeyNewlines(doc.Auth.APIKey)
}

func writeSetupKeyFile(path, token string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mca-key-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }()
	if err := os.Chmod(tmp.Name(), 0600); err != nil {
		_ = tmp.Close()
		return err
	}
	_, werr := io.WriteString(tmp, token)
	cerr := tmp.Close()
	if werr != nil {
		return werr
	}
	if cerr != nil {
		return cerr
	}
	return os.Rename(tmp.Name(), path)
}

func saveSetupPrivateFile(path string, data []byte, replace bool) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".mca-install-*")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(f.Name()) }()
	_, err = f.Write(data)
	cerr := f.Close()
	if err != nil {
		return err
	}
	if cerr != nil {
		return cerr
	}
	if replace {
		return os.Rename(f.Name(), path)
	}
	return os.Link(f.Name(), path)
}

func (s operation) setupInitialOMLXSettings(cfg *FolderConfig, host string, port int) error {
	settings := filepath.Join(s.modelBasePath(cfg.PlatformDir), "settings.json")
	if fileNonEmpty(settings) {
		return nil
	}
	path := s.setupKeyPath(cfg)
	if !fileNonEmpty(path) {
		var seed [32]byte
		if _, err := rand.Read(seed[:]); err != nil {
			return err
		}
		if err := saveSetupPrivateFile(path, []byte(hex.EncodeToString(seed[:])), false); err != nil && !os.IsExist(err) {
			return err
		}
	}
	key, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var doc omlxSettingsDoc
	doc.Auth.APIKey = strings.TrimSpace(string(key))
	clear(key)
	if doc.Auth.APIKey == "" {
		return fmt.Errorf("clé de MCA vide : %s", path)
	}
	doc.Server.Host = "127.0.0.1," + host
	doc.Server.Port = port
	raw, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return saveSetupPrivateFile(settings, raw, false)
}

func (s operation) addOMLXListenHost(root, old, host string) error {
	path := filepath.Join(s.modelBasePath(root), "settings.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	var document, server map[string]json.RawMessage
	if err = json.Unmarshal(raw, &document); err != nil {
		return err
	}
	if err = json.Unmarshal(document["server"], &server); err != nil {
		return err
	}
	server["host"], err = json.Marshal(old + "," + host)
	if err != nil {
		return err
	}
	document["server"], err = json.Marshal(server)
	if err != nil {
		return err
	}
	changed, err := json.MarshalIndent(document, "", "  ")
	if err != nil {
		return err
	}
	if err := saveSetupPrivateFile(path+".avant-mca", raw, false); err != nil && !os.IsExist(err) {
		return err
	}
	return saveSetupPrivateFile(path, changed, true)
}

func (s operation) copySetupOMLXApp(app, download, version string, out io.Writer) error {
	mount, err := os.MkdirTemp("", "mca-omlx-")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(mount) }()
	dmg := filepath.Join(download, "omlx", "oMLX-0.7.2-macos26-27.dmg")
	if s.captureCommand(5*time.Minute, nil, nil, "hdiutil", "attach", "-nobrowse", "-readonly", "-mountpoint", mount, dmg).Err != nil {
		return fmt.Errorf("montage impossible : %s", dmg)
	}
	defer func() { _ = s.captureCommand(time.Minute, nil, nil, "hdiutil", "detach", mount) }()
	apps := filepath.Dir(app)
	if err := os.MkdirAll(apps, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(apps, ".oMLX-installation.")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if s.captureCommand(10*time.Minute, nil, nil, "cp", "-R", filepath.Join(mount, "oMLX.app"), stage).Err != nil {
		return fmt.Errorf("copie de oMLX.app impossible")
	}
	var backup string
	if version != "" {
		if !filepath.IsLocal(version) || filepath.Base(version) != version {
			return fmt.Errorf("version oMLX invalide")
		}
		backup = filepath.Join(apps, "oMLX-"+version+".app")
		for i := 2; ; i++ {
			if _, err := os.Lstat(backup); os.IsNotExist(err) {
				break
			} else if err != nil {
				return err
			}
			backup = filepath.Join(apps, "oMLX-"+version+"."+strconv.Itoa(i)+".app")
		}
		if err := os.Rename(app, backup); err != nil {
			return err
		}
	}
	if err := os.Rename(filepath.Join(stage, "oMLX.app"), app); err != nil {
		if backup != "" {
			if undo := os.Rename(backup, app); undo != nil {
				return fmt.Errorf("restauration de %s depuis %s : %w", app, backup, undo)
			}
		}
		return err
	}
	if backup != "" {
		_, _ = fmt.Fprintln(out, "  ✔ ancienne application gardée :", backup)
	}
	return nil
}

func setupModelFiles(root string) (map[string]int64, error) {
	files := map[string]int64{}
	err := fs.WalkDir(os.DirFS(root), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Type().IsRegular() && !strings.HasPrefix(d.Name(), ".") {
			st, err := d.Info()
			if err != nil {
				return err
			}
			files[path] = st.Size()
		}
		return nil
	})
	return files, err
}

func (s operation) copySetupModel(source, final string) error {
	if _, err := os.Stat(filepath.Join(source, "config.json")); err != nil {
		return fmt.Errorf("copie téléchargée du modèle absente : %s", source)
	}
	parent := filepath.Dir(final)
	if err := os.MkdirAll(parent, 0755); err != nil {
		return err
	}
	stage, err := os.MkdirTemp(parent, "."+filepath.Base(final)+".copie.")
	if err != nil {
		return err
	}
	defer func() { _ = os.RemoveAll(stage) }()
	if s.captureCommand(20*time.Minute, nil, nil, "cp", "-c", "-R", source+"/.", stage+"/").Err != nil {
		if err := os.CopyFS(stage, os.DirFS(source)); err != nil {
			// A partially successful clone may have written some entries before the error.
			if s.captureCommand(20*time.Minute, nil, nil, "cp", "-R", source+"/.", stage+"/").Err != nil {
				return err
			}
		}
	}
	var backup string
	if _, err = os.Stat(final); err == nil {
		backup = filepath.Join(parent, "."+filepath.Base(final)+".incomplet."+time.Now().Format("20060102-150405.000000000"))
		if err = os.Rename(final, backup); err != nil {
			return err
		}
	} else if !os.IsNotExist(err) {
		return err
	}
	if err = os.Rename(stage, final); err != nil {
		if backup != "" {
			if undo := os.Rename(backup, final); undo != nil {
				return fmt.Errorf("restauration du modèle depuis %s : %w", backup, undo)
			}
		}
		return err
	}
	return nil
}
