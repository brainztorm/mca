package day0

import (
	"fmt"
	"io"
	"math"
	"strconv"
	"strings"
)

type renovateWitness struct {
	Alert         bool              `json:"alert"`
	Detail        string            `json:"detail"`
	LastStatus    string            `json:"last_status"`
	WindowMinutes *int              `json:"window_minutes"`
	LastSuccess   *float64          `json:"last_success"`
	Checked       *float64          `json:"checked"`
	Database      *renovateDatabase `json:"osv_db"`
}

type renovateDatabase struct {
	Status     string   `json:"status"`
	Version    *string  `json:"version"`
	Reason     string   `json:"reason"`
	Published  *float64 `json:"published"`
	Installed  *float64 `json:"installed"`
	AlertHours *int     `json:"alert_hours"`
}

func (w *renovateWitness) lastSuccessDetail(now *float64) string {
	window := "?"
	if w.WindowMinutes != nil {
		window = strconv.Itoa(*w.WindowMinutes)
	}
	threshold := " (seuil d'alerte : " + window + " min)"
	if w.LastSuccess == nil {
		return "aucun passage réussi retrouvé parmi les Jobs conservés" + threshold
	}
	if now == nil {
		return "heure du dernier passage réussi indisponible" + threshold
	}
	minutes := (int64(math.Floor(*now)) - int64(math.Floor(*w.LastSuccess))) / 60
	if w.WindowMinutes != nil && minutes >= int64(*w.WindowMinutes) {
		return fmt.Sprintf("aucun passage réussi depuis plus de %s min (dernier : il y a %d min)", window, minutes)
	}
	return fmt.Sprintf("dernier passage réussi il y a %d min", minutes) + threshold
}

func reportRenovateWitness(ops *ControllerOperations, summary *StatusSummary, stderr io.Writer) {
	w := ops.Renovate
	if w == nil {
		return
	}
	if staleRenovateWitness(ops) {
		summary.AddFailed(fmt.Sprintf("témoin Renovate du contrôleur non rafraîchi depuis %.0f s (boucle du contrôleur : %d s) : la boucle du contrôleur est peut-être bloquée ; relancez dans une minute, sinon regardez ses journaux", math.Floor(*ops.Now-*w.Checked), ops.Poll))
		return
	}
	if w.Alert {
		summary.AddFailed("Renovate (témoin du contrôleur) : " + w.Detail + " ; " + w.lastSuccessDetail(ops.Now))
		if w.LastStatus == "stale-db" {
			return
		}
	}
	db := w.Database
	if db == nil {
		summary.AddPending("Renovate : état de sa base de failles inconnu (le dernier passage terminé ne l'a pas journalisé ; passage antérieur à la base gardée ?)")
		return
	}
	version := "aucune"
	if db.Version != nil {
		version = *db.Version
	}
	reference := db.Published
	if reference == nil {
		reference = db.Installed
	}
	age := "?"
	if reference != nil && ops.Now != nil {
		age = fmt.Sprintf("%.0f", math.Floor((*ops.Now-*reference)/3600))
	}
	threshold := 12
	if db.AlertHours != nil {
		threshold = *db.AlertHours
	}
	detail := fmt.Sprintf("version %s (âge %s h ; seuil d'alerte %d h", version, age, threshold)
	why := strings.NewReplacer("\t", " ", "\n", " ").Replace(firstNonEmpty(db.Reason, "raison non précisée"))
	switch db.Status {
	case "current", "updated":
		summary.AddTested("Renovate : base de failles gardée par la plateforme, " + detail + ")")
	case "kept":
		_, _ = fmt.Fprintf(stderr, "  ⚠ Renovate : base de failles gardée sans mise à jour, %s) : %s\n", detail, why)
		summary.AddTested("Renovate : base de failles utilisable, " + detail + " ; gardée : " + why + ")")
	default:
		summary.AddPending("Renovate : aucune base de failles gardée (" + why + ") : Renovate télécharge lui-même, une coupure de github.com fermerait de nouveau les PR de sécurité")
	}
}
