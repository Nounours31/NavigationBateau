// Package logger fournit un logger slog configurable et rechargeable à chaud.
//
// À l'importation, le package charge sa configuration embarquée, configure
// log/slog comme logger global et surveille le fichier temporaire associé.
//
// Une application peut aussi initialiser explicitement sa propre configuration
// YAML avec Init :
//
//	dl, err := logger.Init("logger.yaml")
//	if err != nil {
//		log.Fatal(err)
//	}
//	_ = dl
//
// Le fichier YAML prend en charge les champs level, format et add_source.
// Les niveaux possibles sont debug, info, warn et error. Le format peut valoir
// text ou json.
//
// # Factory de loggers nommés
//
// LoggerFactoryGetLogger crée ou récupère un logger portant un nom d'origine :
//
//	apiLogger := logger.LoggerFactoryGetLogger("api", slog.LevelDebug)
//	apiLogger.Info("requête reçue")
//
// Le nom est ajouté à chaque entrée sous l'attribut "[Nom]". Les résultats sont
// conservés en mémoire et réutilisés selon leur nom : un second appel avec le
// même nom retourne le même logger sans appliquer le niveau fourni lors de cet
// appel. Utilisez des noms stables, par exemple "api", "database" ou "worker".
//
// Le niveau demandé à la factory est un niveau minimal. Il peut être plus
// restrictif que le niveau global issu du fichier YAML. Si le logger dynamique
// n'est pas disponible, la factory crée un handler JSON de secours sur stdout
// avec le niveau demandé.
package logger
