# sfalogger

Package Go fournissant un logger `log/slog` configurable par YAML, avec
rechargement à chaud et création de loggers nommés.

## Installation

Depuis le module `sfalogger` :

```sh
go get sfalogger/sfa/logger
```

## Configuration

Créez un fichier YAML :

```yaml
level: "debug"
format: "text"
add_source: true
```

Champs disponibles :

| Champ | Valeurs | Description |
|---|---|---|
| `level` | `debug`, `info`, `warn`, `error` | Niveau minimal accepté |
| `format` | `text`, `json` | Format du handler `log/slog` |
| `add_source` | `true`, `false` | Ajoute la fonction source |

## Utilisation

```go
package main

import (
	"log"
	"log/slog"

	"sfalogger/sfa/logger"
)

func main() {
	dynamicLogger, err := logger.Init("logger.yaml")
	if err != nil {
		log.Fatal(err)
	}

	slog.Info("application démarrée")

	appLogger := logger.LoggerFactoryGetLogger("api", slog.LevelDebug)
	appLogger.Debug("requête reçue")

	if err := logger.SetLevel(slog.LevelWarn); err != nil {
		log.Fatal(err)
	}

	_ = dynamicLogger
}
```

## Rechargement à chaud

`Init` surveille le fichier YAML. Une écriture ou une recréation du fichier
recharge automatiquement `level`, `format` et `add_source`. `SetLevel` peut aussi
modifier temporairement le niveau actif.

## Factory de loggers nommés

`LoggerFactoryGetLogger` permet de partager des loggers identifiés par leur nom :

```go
apiLogger := logger.LoggerFactoryGetLogger("api", slog.LevelDebug)
dbLogger := logger.LoggerFactoryGetLogger("database", slog.LevelInfo)

apiLogger.Info("requête reçue", "method", "GET")
dbLogger.Debug("requête SQL exécutée") // filtré si le niveau est supérieur à debug
```

Le nom passé à la factory est ajouté à chaque ligne sous l'attribut `[Nom]` :

```text
[Nom]=api level=INFO msg=[requête reçue] method=GET
```

Informations importantes :

- Les loggers sont mis en cache en mémoire par nom.
- Un appel ultérieur avec le même nom retourne le logger déjà créé.
- Le paramètre `level` n'est appliqué qu'à la création du logger. Un appel
  suivant avec un autre niveau ne modifie pas le logger en cache.
- Utilisez des noms stables et descriptifs, par exemple `api`, `database`,
  `worker` ou `scheduler`.
- Le niveau demandé est filtré par le handler dynamique. Utilisez
  `slog.LevelDebug`, `slog.LevelInfo`, `slog.LevelWarn` ou `slog.LevelError`.
- Si la configuration dynamique est indisponible, la factory utilise un handler
  JSON de secours sur la sortie standard avec le niveau demandé.
- Chaque niveau créé reste soumis aux réglages du logger global lorsqu'ils sont
  rechargés ou modifiés.

## Tests

```sh
go test ./...
go vet ./...
```
