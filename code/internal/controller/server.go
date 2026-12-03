package controller

import (
	"io"
	"log"
	"net/http"
	"strconv"
)

// ServeHTTP adapte le routeur au serveur HTTP de Go : une erreur non gérée donne la réponse 500 en texte brut de Uvicorn.
func (a *App) ServeHTTP(w http.ResponseWriter, hr *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			log.Printf("erreur non gérée : %v", rec)
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.WriteHeader(500)
			_, _ = w.Write([]byte("Internal Server Error"))
		}
	}()
	body, _ := io.ReadAll(hr.Body)
	hdr := hr.Header.Clone()
	hdr.Set("Host", hr.Host) // Go range l'hôte hors des en-têtes ; Starlette le laisse parmi eux
	req := &Request{Method: hr.Method, Path: hr.URL.Path, RawQuery: hr.URL.RawQuery, Query: hr.URL.Query(), Header: hdr, Body: body}
	resp := a.Router.Serve(req, hr.Host)
	if resp.Type != "" {
		w.Header().Set("Content-Type", resp.Type)
	}
	for k, v := range resp.Headers {
		w.Header().Set(k, v)
	}
	w.Header().Set("Content-Length", strconv.Itoa(len(resp.Body)))
	w.WriteHeader(resp.Status)
	if hr.Method != http.MethodHead {
		_, _ = w.Write(resp.Body)
	}
}
