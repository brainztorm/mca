package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store encapsule l'accès synchronisé et l'écriture atomique de `state.json`.
type Store struct {
	Mu   sync.Mutex
	Path string
	Data *State
}

// NewStore ouvre `state.json` (ou initialise un état vide) en préservant les clés inconnues.
func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o777); err != nil {
		return nil, err
	}
	state := &State{
		Tasks:         map[string]*Task{},
		Baselines:     map[string]*Baseline{},
		PipelinesSeen: []string{},
		Violations:    []Violation{},
	}
	raw, err := os.ReadFile(path)
	if err == nil {
		if uerr := json.Unmarshal(raw, state); uerr != nil {
			return nil, uerr
		}
	} else if !os.IsNotExist(err) {
		return nil, err
	}
	return &Store{Path: path, Data: state}, nil
}

// Save sérialise `Data` au format exact de `state.json` Python de manière atomique.
// L'appelant doit tenir `s.Mu`.
func (s *Store) Save() error {
	payload, err := MarshalStateJSON(s.Data)
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(s.Path), "tmp")
	if err != nil {
		return err
	}
	tmpName := f.Name()
	cleanup := func() {
		_ = f.Close()
		_ = os.Remove(tmpName)
	}
	if _, err := f.Write(payload); err != nil {
		cleanup()
		return err
	}
	if err := f.Sync(); err != nil {
		cleanup()
		return err
	}
	if err := f.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, s.Path); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// TaskKey construit la clé stable `repo#pr`.
func TaskKey(repo string, pr int64) string {
	return fmt.Sprintf("%s#%d", repo, pr)
}

// Task retourne (ou crée) la fiche d'une tâche (l'appelant doit tenir `s.Mu`).
func (s *Store) Task(repo string, pr int64) *Task {
	if s.Data.Tasks == nil {
		s.Data.Tasks = map[string]*Task{}
	}
	key := TaskKey(repo, pr)
	if existing, ok := s.Data.Tasks[key]; ok && existing != nil {
		return existing
	}
	t := &Task{
		Repo:         repo,
		PR:           pr,
		State:        TaskStateNew,
		Attempts:     0,
		InfraRetries: 0,
		HeadSHA:      nil,
		BaseSHA:      nil,
		Pipeline:     nil,
		ActiveJob:    nil,
		Digest:       nil,
		Preview:      nil,
		Results:      &TaskResults{},
		Merge:        nil,
		Promotion:    nil,
		StopReason:   nil,
		History:      []HistoryEvent{},
		Created:      float64(time.Now().UnixNano()) / 1e9,
	}
	s.Data.Tasks[key] = t
	return t
}

// Event ajoute un évènement horodaté dans `task.History` (plafonné aux 200 derniers ; appelant tient `s.Mu`).
func (s *Store) Event(task *Task, ev HistoryEvent) {
	if ev.T == 0 {
		ev.T = Timestamp(time.Now().Unix())
	}
	task.History = append(task.History, ev)
	if len(task.History) > 200 {
		task.History = append([]HistoryEvent(nil), task.History[len(task.History)-200:]...)
	}
}

// SeenPipeline retourne vrai si ce pipeline a déjà été traité (sinon l'ajoute, max 2000 ; appelant tient `s.Mu`).
func (s *Store) SeenPipeline(repo, mark string) bool {
	k := repo + "@" + mark
	for _, item := range s.Data.PipelinesSeen {
		if item == k {
			return true
		}
	}
	s.Data.PipelinesSeen = append(s.Data.PipelinesSeen, k)
	if len(s.Data.PipelinesSeen) > 2000 {
		s.Data.PipelinesSeen = append([]string(nil), s.Data.PipelinesSeen[len(s.Data.PipelinesSeen)-2000:]...)
	}
	return false
}

// AddAdminLog ajoute une entrée d'audit dans `admin_log` (plafonné aux 100 dernières ; appelant tient `s.Mu`).
func (s *Store) AddAdminLog(entry AdminLogEntry) {
	if entry.T == 0 {
		entry.T = Timestamp(time.Now().Unix())
	}
	s.Data.AdminLog = append(s.Data.AdminLog, entry)
	if len(s.Data.AdminLog) > 100 {
		s.Data.AdminLog = append([]AdminLogEntry(nil), s.Data.AdminLog[len(s.Data.AdminLog)-100:]...)
	}
}

// SnapshotTaskForAPI retourne une copie de la tâche dépouillée de `workers` et `jobs_spec` pour `GET /api/state`.
func SnapshotTaskForAPI(t *Task) (*Task, error) {
	if t == nil {
		return nil, nil
	}
	raw, err := json.Marshal(t)
	if err != nil {
		return nil, err
	}
	var cp Task
	if err := json.Unmarshal(raw, &cp); err != nil {
		return nil, err
	}
	cp.Workers = nil
	cp.JobsSpec = nil
	return &cp, nil
}

// CloneJSON produit une copie profonde typée via JSON (utilisé pour relâcher le verrou sans partager d'état mutable).
func CloneJSON[T any](src T) (T, error) {
	var dst T
	raw, err := json.Marshal(src)
	if err != nil {
		return dst, err
	}
	if err := json.Unmarshal(raw, &dst); err != nil {
		return dst, err
	}
	return dst, nil
}
