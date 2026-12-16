# 📦 Game Save Backup - Guía de Instalación y Empaquetado

Guía para compilar, empaquetar e instalar **Game Save Backup** en Windows mediante **Inno Setup**.

---

## 📂 1. Preparación de Archivos

Coloca los siguientes 4 archivos en la misma carpeta raíz de trabajo antes de generar el instalador:

```text
Carpeta_Proyecto/
├── guardar-partidas.exe    <-- Ejecutable de Go ya compilado
├── data.json               <-- Configuración de rutas de partidas
├── .env                    <-- Credenciales de GitHub
└── instalador.iss          <-- Script de Inno Setup
```

```
GITHUB_USER=
GITHUB_TOKEN=
GITHUB_REPO=
DROPBOX_PATH=
```

`DROPBOX_PATH` can point to the existing Dropbox root or directly to an existing
`Partidas Juegos` directory. For a Dropbox root, backups go to its
`Partidas Juegos` subdirectory; when the configured directory is already named
`Partidas Juegos`, backups go directly into it without creating a nested copy.
If it is missing, unavailable, or not configured, backups go to
`Downloads/Partidas Juegos` under the user's home directory on Linux and Windows.
The backup directory is created when needed. The legacy `PATH_DROPBOX` and
`path_dropbox` keys remain supported, in that order, when `DROPBOX_PATH` is unset.

```
[
  {
    "game_id": 1,
    "game_path": "Saved Games\\God of War\\1638",
    "game_name": "God of War 2018"
  }
]
```
