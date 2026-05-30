# Timetable Alerter - Projet TP Middleware

## Description

Application microservices permettant d'alerter les utilisateurs lors d'un changement sur leur emploi du temps, utilisant la communication asynchrone via NATS.

## Architecture

Le projet est composé de 4 microservices :

1. **Config API** (`config-api/`) : Gestion des agendas et alertes
2. **Timetable API** (`event/`) : Gestion des événements (cours) avec consumer NATS
3. **Scheduler** (`scheduler/`) : Récupération périodique des emplois du temps depuis l'UCA
4. **Alerter** (`alerter/`) : Envoi d'alertes par email lors de modifications

## Prérequis

- Go 1.23+
- NATS Server
- GCC et libsqlite3-dev (pour CGO)

## Installation

### NATS Server

```bash
nats-server -D -V
```

### Dépendances Go

Chaque service gère ses propres dépendances via `go.mod`.

## Lancement

### Terminal 1 : NATS Server
```bash
nats-server -D -V
```

### Terminal 2 : Config API
```bash
cd config-api
go run cmd/main.go
```

### Terminal 3 : Scheduler
```bash
cd scheduler
go run cmd/main.go
```

### Terminal 4 : Timetable API (avec Consumer)
```bash
cd event
go run cmd/main.go
```

### Terminal 5 : Alerter
```bash
cd alerter
# Configurer le token mail via variable d'environnement
export MAIL_API_TOKEN="votre_token_ici"
go run cmd/main.go
```

## Variables d'environnement

### Alerter
- `MAIL_API_TOKEN` : Token d'authentification pour l'API mail (requis)

### Scheduler
- `NB_WEEKS` : Nombre de semaines à récupérer depuis l'UCA (défaut: 8)

## Documentation API

La documentation Swagger est disponible dans chaque service :
- Config API : `config-api/api/swagger.json`
- Timetable API : `event/api/swagger.json`

## Structure du Projet

```
tp_mid/
├── config-api/      # API Config (agendas + alerts)
├── event/           # API Timetable (events + consumer)
├── scheduler/       # Scheduler (récupération iCal)
├── alerter/         # Consumer Alerter (envoi emails)
└── developpement/   # Fichiers de développement (non requis pour rendu)
```

## Technologies

- **Langage** : Go 1.23
- **Base de données** : SQLite3
- **Messaging** : NATS avec JetStream
- **Router** : Chi
- **Logging** : Logrus
- **Templates** : embed + frontmatter

## Auteurs

Groupe TP Middleware

