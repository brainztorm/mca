package ops

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
)

type setupEngine struct{ running, kernel, rosetta bool }

func (s operation) inspectSetupEngine() setupEngine {
	r := s.captureCommand(15*time.Second, nil, nil, "container", "system", "status")
	engine := setupEngine{running: r.Err == nil}
	for _, line := range strings.Split(r.Stdout, "\n") {
		f := strings.Fields(line)
		if len(f) < 2 || f[0] != "paths.appRoot" {
			continue
		}
		root := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(line), f[0]))
		arch := s.setupCommandOutput("uname", "-m")
		_, err := os.Stat(filepath.Join(root, "kernels", "default.kernel-"+arch))
		engine.kernel = err == nil
	}
	section := ""
	for _, line := range strings.Split(s.setupCommandOutput("container", "system", "property", "list"), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			section = line
			continue
		}
		key, value, ok := strings.Cut(line, "=")
		if ok && section == "[build]" && strings.TrimSpace(key) == "rosetta" && strings.TrimSpace(value) == "false" {
			engine.rosetta = true
			break
		}
	}
	if !engine.rosetta {
		engine.rosetta = s.captureCommand(8*time.Second, nil, nil, "arch", "-x86_64", "/usr/bin/true").Err == nil
	}
	return engine
}
func (e setupEngine) actions() []string {
	var a []string
	if !e.running || !e.kernel {
		a = append(a, "container system start --enable-kernel-install")
	}
	if !e.rosetta {
		a = append(a, "softwareupdate --install-rosetta --agree-to-license (Rosetta 2 pour le builder)")
	}
	return a
}
func (s operation) prepareSetupEngine(stdin io.Reader, out, errOut io.Writer) error {
	e := s.inspectSetupEngine()
	if len(e.actions()) == 0 {
		return nil
	}
	if s.stream(10*time.Minute, nil, stdin, out, errOut, "container", "system", "start", "--enable-kernel-install") != 0 {
		return fmt.Errorf("démarrage du moteur container ou installation du noyau en échec")
	}
	if !s.inspectSetupEngine().rosetta {
		if s.stream(20*time.Minute, nil, stdin, out, errOut, "softwareupdate", "--install-rosetta", "--agree-to-license") != 0 {
			return fmt.Errorf("installation de Rosetta 2 en échec")
		}
	}
	if _, err := s.lookPath("kiac"); err == nil {
		_ = s.stream(3*time.Minute, nil, stdin, out, errOut, "kiac", "doctor")
	}
	if after := s.inspectSetupEngine(); len(after.actions()) > 0 {
		return fmt.Errorf("moteur, noyau ou Rosetta 2 toujours indisponible : %s", strings.Join(after.actions(), " ; "))
	}
	return nil
}

func (s operation) setupConsolePath() string {
	if explicit := s.getenv("MCA_CONSOLE_SCRIPT"); explicit != "" {
		return explicit
	}
	if exe, err := os.Executable(); err == nil {
		name := filepath.Join(filepath.Dir(exe), "mca-console")
		if st, err := os.Stat(name); err == nil && st.Mode().IsRegular() {
			return name
		}
	}
	return "mca-console"
}
func (s operation) setupConsoleReady() bool {
	return s.captureCommand(30*time.Second, nil, nil, s.setupConsolePath(), "--verify").Err == nil
}
func (s operation) setupGateway(root string) (address string, err error) {
	var networks []struct {
		Status struct {
			IPv4Gateway string `json:"ipv4Gateway"`
		} `json:"status"`
	}
	raw := s.setupCommandOutput("container", "network", "inspect", "default")
	if json.Unmarshal([]byte(raw), &networks) != nil || len(networks) == 0 {
		return "", nil
	}
	address = networks[0].Status.IPv4Gateway
	_, want := s.setupOMLXEndpoint(root)
	if address != "" && address != want {
		return address, fmt.Errorf("les machines virtuelles voient le Mac en %s, config/mca.env dit %s : corrigez OMLX_BASE_URL", address, want)
	}
	return address, nil
}
