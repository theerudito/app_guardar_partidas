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

`DROPBOX_PATH` points to the existing Dropbox root, for example
`/home/boss/Dropbox`. Backups go into its `Partidas Juegos` child, which is
created if needed. An existing path already ending in `Partidas Juegos` is
also supported without creating a nested copy.
If `DROPBOX_PATH` is empty, unset, or does not point to an existing directory,
backups go to `Downloads/Partidas Juegos` under the user's home directory on
Linux and Windows. The fallback directory is created when needed. If an existing
configured destination cannot be written to, backup fails rather than redirecting
to Downloads. Only `DROPBOX_PATH` is read; `PATH_DROPBOX` and `path_dropbox`
are not supported.

```
[
  {
    "game_id": 1,
    "game_path": "Saved Games\\God of War\\1638",
    "game_name": "God of War 2018"
  }
]
```
