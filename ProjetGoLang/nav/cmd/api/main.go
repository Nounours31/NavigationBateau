package main

import (
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os/exec"
	"runtime"
)

// Tout le front (HTML/CSS/JS/données) est embarqué dans le binaire.
// Pour ajouter un onglet : voir web/js/tabs/ et web/js/app.js.
//
//go:embed all:web
var webFS embed.FS

func main() {
	addr := "127.0.0.1:8988"
	noBrowser := true

	static, err := fs.Sub(webFS, "web")
	if err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// API : un handler par fonctionnalité, ajoutez les vôtres ici.
	mux.HandleFunc("POST /api/navigation", handleNavigation)
	mux.HandleFunc("POST /api/maree", handleTide)
	mux.HandleFunc("GET /api/astro/corps", handleAstroCorps)
	mux.HandleFunc("POST /api/astro/etoiles-ho249", handleAstroEtoilesHO249)
	mux.HandleFunc("POST /api/astro/ephemerides", handleAstroEphemerides)
	mux.HandleFunc("POST /api/astro/visee", handleAstroSight)
	mux.HandleFunc("POST /api/astro/meridienne", handleMeridienne)

	// Front statique.
	mux.Handle("/", noCache(http.FileServerFS(static)))

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	url := fmt.Sprintf("http://%s", listener.Addr().String())
	fmt.Println("Interface ouverte sur :", url)
	if !noBrowser {
		ouvrirNavigateur(url)
	}
	log.Fatal(http.Serve(listener, mux))
}

// noCache évite de servir un JS/CSS périmé pendant le développement.
func noCache(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-cache")
		next.ServeHTTP(w, r)
	})
}

func ouvrirNavigateur(url string) {
	switch runtime.GOOS {
	case "windows":
		exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "linux":
		exec.Command("xdg-open", url).Start()
	case "darwin":
		exec.Command("open", url).Start()
	}
}
