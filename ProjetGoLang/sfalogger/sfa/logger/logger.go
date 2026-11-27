package logger

import (
	"fmt"
	"log/slog"
	"os"
	"strings"

	"github.com/fsnotify/fsnotify"
	"gopkg.in/yaml.v3"

	_ "embed"
)

type Config struct {
	// Level est le niveau minimal des logs : debug, info, warn ou error.
	Level string `yaml:"level"`
	// Format sélectionne le handler slog : text ou json.
	Format string `yaml:"format"`
	// AddSource ajoute l'emplacement source aux entrées de log.
	AddSource bool `yaml:"add_source"`
}

// DynamicLogger contient la configuration active du logger et permet son
// rechargement dynamique. Sa goroutine de surveillance observe le fichier YAML
// passé à Init.
type DynamicLogger struct {
	levelVar   *slog.LevelVar
	configPath string
}

var configAsGlobalVar *DynamicLogger = nil

// Init initialise le logger global slog à partir du fichier YAML indiqué et
// lance la surveillance de ses modifications.
//
// Le fichier est rechargé automatiquement lorsque son contenu est écrit ou
// remplacé. Init retourne une erreur si la configuration initiale est illisible
// ou invalide.
func Init(configPath string) (*DynamicLogger, error) {
	dl := &DynamicLogger{
		levelVar:   new(slog.LevelVar),
		configPath: configPath,
	}
	configAsGlobalVar = dl

	// Chargement initial
	if err := dl.reload(); err != nil {
		return nil, fmt.Errorf("erreur chargement config logger: %w", err)
	}

	// Démarrage du watcher en arrière-plan
	go dl.watchConfig()

	return dl, nil
}

// SetLevel remplace temporairement le niveau du logger global.
//
// La valeur reste active jusqu'au prochain rechargement du fichier de
// configuration. Si Init n'a pas encore été appelé, SetLevel signale
// l'échec sur la sortie d'erreur standard et retourne nil.
func SetLevel(newLevel slog.Level) error {
	if configAsGlobalVar != nil {
		fmt.Fprintf(os.Stderr, "==> Update logger level to: %d\n", newLevel.Level())
		return configAsGlobalVar.reloadWithLevel(&newLevel)
	}
	fmt.Fprintf(os.Stderr, "==> UNABLE to update logger level to: %d\n", newLevel.Level())
	return nil
}

// reload lit le fichier YAML et met à jour le logger
func (dl *DynamicLogger) reload() error {
	return dl.reloadWithLevel(nil)
}

// reload lit le fichier YAML et met à jour le logger
func (dl *DynamicLogger) reloadWithLevel(newLevel *slog.Level) error {
	handler, err := getHandler(dl, newLevel)
	if err != nil {
		return err
	}

	// Définit ce logger comme le logger par défaut de toute l'application
	slog.SetDefault(slog.New(handler))
	return nil
}

func getHandler(dl *DynamicLogger, newLevel *slog.Level) (slog.Handler, error) {
	data, err := os.ReadFile(dl.configPath)
	if err != nil {
		return nil, err
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	// 1. Mise à jour dynamique et thread-safe du niveau de log
	dl.levelVar.Set(parseLevel(cfg.Level))
	if newLevel != nil {
		dl.levelVar.Set(*newLevel)
	}

	// 2. Configuration des options du handler
	opts := &slog.HandlerOptions{
		Level:     dl.levelVar, // C'est ici que la magie opère : LevelVar est lu dynamiquement
		AddSource: cfg.AddSource,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			// Cibler uniquement le champ natif "source"
			if a.Key == slog.SourceKey {
				// Récupérer la structure *slog.Source
				if src, ok := a.Value.Any().(*slog.Source); ok {
					// Option A : Garder le nom complet (ex: "main.(*MonService).Traiter")
					// return slog.String(slog.SourceKey, src.Function)

					// Option B : Extraire uniquement la fin après le dernier point (ex: "Traiter")
					parts := strings.Split(src.Function, ".")
					return slog.String(slog.SourceKey, parts[len(parts)-1])
				}
			}
			if a.Key == slog.TimeKey {
				return slog.String(slog.TimeKey, a.Value.Time().Format("06/01/02-15:04:05.0000"))
			}
			if a.Key == "user_id" {
				return slog.Attr{} // Retourner un Attr vide le supprime du log
			}
			if a.Key == "status" {
				return slog.Attr{}
			}
			if a.Key == slog.MessageKey {
				return slog.String("msg", "["+a.Value.String()+"]")
			}
			return a
		},
	}

	// 3. Choix du format (Text ou JSON)
	var handler slog.Handler
	if strings.ToLower(cfg.Format) == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}
	return handler, nil
}

// watchConfig écoute les événements du système de fichiers (comme Logback scan="true")
func (dl *DynamicLogger) watchConfig() {
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		slog.Error("Impossible de créer le watcher de logs", "error", err)
		return
	}
	defer watcher.Close()

	if err := watcher.Add(dl.configPath); err != nil {
		slog.Error("Impossible de surveiller le fichier de config logs", "error", err)
		return
	}

	for {
		select {
		case event, ok := <-watcher.Events:
			if !ok {
				return
			}
			// Certains éditeurs (vim, nano) suppriment et recréent le fichier à la sauvegarde
			if event.Has(fsnotify.Write) || event.Has(fsnotify.Create) {
				if err := dl.reload(); err != nil {
					slog.Error("Échec du rechargement de la conf des logs", "error", err)
				} else {
					slog.Info("Configuration des logs rechargée à chaud", "nouveau_niveau", dl.levelVar.Level())
				}
			}
		case err, ok := <-watcher.Errors:
			if !ok {
				return
			}
			slog.Error("Erreur watcher logs", "error", err)
		}
	}
}

func parseLevel(lvl string) slog.Level {
	switch strings.ToLower(lvl) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
