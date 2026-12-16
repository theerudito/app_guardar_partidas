package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/joho/godotenv"
)

func main() {
	if os.Getenv("BACKUP_GIT_ASKPASS_MODE") == "1" {
		gitAskpass(os.Stdout, os.Args[1:])
		return
	}

	var (
		folderPath, logPath string
		folderGames         []GamesList
	)

	envLoadErr := godotenv.Load(".env")
	if envLoadErr != nil {
		log.Printf("Could not load .env: %v", envLoadErr)
	}

	userDirectory, err := os.UserHomeDir()
	if err != nil {
		fmt.Println("Error al obtener el directorio de usuario:", err)
		return
	}

	folderPath, err = backupFolder(userDirectory, configuredDropbox())
	if err != nil {
		log.Fatalf("Error al crear carpeta destino: %v", err)
	}

	logPath = filepath.Join(folderPath, "backup_log.txt")

	jsonData, err := os.ReadFile("./data.json")
	if err != nil {
		log.Fatalf("Error al leer data.json: %v", err)
	}

	if err := json.Unmarshal(jsonData, &folderGames); err != nil {
		log.Fatalf("Error al deserializar data.json: %v", err)
	}

	for i := range folderGames {
		folderGames[i].GamePath = resolveGamePath(userDirectory, folderGames[i].GamePath)
	}

	var excludeFolder = map[string]bool{
		"trophy": true,
	}

	err = copyToFolder(folderPath, logPath, folderGames, excludeFolder)
	if err != nil {
		fmt.Println("Error al copiar a la carpeta de respaldo:", err)
	} else {
		fmt.Println("✅ Archivos copiados correctamente.")
	}

	err = copyToGithub(folderPath, logPath)
	if err != nil {
		fmt.Println("Error al subir a GitHub:", err)
	} else {
		fmt.Println("✅ Archivos subidos correctamente a GitHub.")
	}
}

func resolveGamePath(home, gamePath string) string {
	clean := filepath.Clean(gamePath)
	if filepath.IsAbs(clean) || isWindowsAbsolutePath(gamePath) {
		return clean
	}
	return filepath.Join(home, clean)
}

func isWindowsAbsolutePath(path string) bool {
	if len(path) < 3 {
		return false
	}
	drive := path[0]
	return ((drive >= 'A' && drive <= 'Z') || (drive >= 'a' && drive <= 'z')) &&
		path[1] == ':' && (path[2] == '\\' || path[2] == '/')
}

func configuredDropbox() string {
	return os.Getenv("DROPBOX_PATH")
}

func backupFolder(home, dropboxDir string) (string, error) {
	if dropboxDir != "" {
		info, err := os.Stat(dropboxDir)
		if err != nil && !os.IsNotExist(err) {
			return "", fmt.Errorf("inspect backup folder %q: %w", dropboxDir, err)
		}
		if err == nil && info.IsDir() {
			destination := filepath.Join(dropboxDir, "Partidas Juegos")
			if filepath.Base(filepath.Clean(dropboxDir)) == "Partidas Juegos" {
				destination = dropboxDir
			}
			if err := os.MkdirAll(destination, 0755); err != nil {
				return "", fmt.Errorf("create backup folder %q: %w", destination, err)
			}
			probe, err := os.CreateTemp(destination, ".backup-write-*")
			if err != nil {
				return "", fmt.Errorf("backup folder %q is not writable: %w", destination, err)
			}
			closeErr := probe.Close()
			removeErr := os.Remove(probe.Name())
			if closeErr != nil {
				return "", fmt.Errorf("close backup folder write probe in %q: %w", destination, closeErr)
			}
			if removeErr != nil {
				return "", fmt.Errorf("remove backup folder write probe in %q: %w", destination, removeErr)
			}
			return destination, nil
		}
	}

	destination := filepath.Join(home, "Downloads", "Partidas Juegos")
	if err := os.MkdirAll(destination, 0755); err != nil {
		return "", fmt.Errorf("create backup folder %q: %w", destination, err)
	}
	return destination, nil
}
