package check

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	// LockEnvVar définit le chemin du fichier de verrou machine de mca-check.
	LockEnvVar = "MCA_CHECK_LOCK"
	// LockWaitEnvVar définit la durée maximale d'attente du verrou en secondes.
	LockWaitEnvVar = "MCA_CHECK_LOCK_WAIT_S"
	// DefaultLockPath est le chemin par défaut du verrou machine de mca-check.
	DefaultLockPath = "/tmp/mca-check-all.lock"
	// DefaultLockWaitSeconds est la durée maximale d'attente par défaut du verrou.
	DefaultLockWaitSeconds = 900.0
)

// CheckLock représente un verrou fichier exclusif acquis par mca-check.
type CheckLock struct {
	file *os.File
}

// Close libère le verrou exclusif et ferme le descripteur de fichier.
func (l *CheckLock) Close() error {
	if l == nil || l.file == nil {
		return nil
	}
	f := l.file
	l.file = nil
	unlockErr := syscall.Flock(int(f.Fd()), syscall.LOCK_UN)
	closeErr := f.Close()
	if unlockErr != nil {
		return unlockErr
	}
	return closeErr
}

// signalContext crée un contexte annulé proprement sur SIGINT ou SIGTERM.
func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
}

// AcquireCheckLock acquiert un verrou exclusif non bloquant (syscall.Flock) avec
// attente bornée et annulation propre via ctx (signaux SIGINT/SIGTERM).
func AcquireCheckLock(ctx context.Context, stderr io.Writer) (*CheckLock, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	lockPath := strings.TrimSpace(os.Getenv(LockEnvVar))
	if lockPath == "" {
		lockPath = DefaultLockPath
	}
	waitS := DefaultLockWaitSeconds
	if raw := strings.TrimSpace(os.Getenv(LockWaitEnvVar)); raw != "" {
		if v, err := strconv.ParseFloat(raw, 64); err == nil {
			waitS = v
		}
	}

	if dir := filepath.Dir(lockPath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, fmt.Errorf("création du dossier de verrou %s : %w", dir, err)
		}
	}
	f, err := os.OpenFile(lockPath, os.O_RDWR|os.O_CREATE, 0o666)
	if err != nil {
		return nil, fmt.Errorf("ouverture du verrou %s : %w", lockPath, err)
	}

	start := time.Now()
	announced := false
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()

	for {
		err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
		if err == nil {
			return &CheckLock{file: f}, nil
		}
		if ctx.Err() != nil {
			_ = f.Close()
			return nil, fmt.Errorf("acquisition du verrou %s interrompue par signal : %w", lockPath, ctx.Err())
		}
		if !announced {
			_, _ = fmt.Fprintln(stderr, "un autre mca-check est en cours : attente…")
			announced = true
		}
		if time.Since(start).Seconds() >= waitS {
			_ = f.Close()
			_, _ = fmt.Fprintf(stderr, "AU MOINS UN CONTRÔLE EN ÉCHEC : verrou %s toujours pris après %.0f s\n", lockPath, waitS)
			return nil, fmt.Errorf("verrou %s toujours pris après %.0f s", lockPath, waitS)
		}
		select {
		case <-ctx.Done():
			_ = f.Close()
			return nil, fmt.Errorf("acquisition du verrou %s interrompue par signal : %w", lockPath, ctx.Err())
		case <-ticker.C:
		}
	}
}
