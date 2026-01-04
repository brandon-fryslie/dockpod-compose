package meli

import (
	"os"
	"path/filepath"
	"strings"
)

const (
	colonRune  = ':'
	equalsRune = '='
	slashRune  = '/'
)

func formatContainerName(containerName, currentDir string) string {
	// container names are supposed to be unique
	// we are using the docker-compose service name as well as current dir as the container name
	f := func(c rune) bool {
		return c == colonRune
	}
	formattedContainerName := strings.FieldsFunc(containerName, f)[0]
	contName := "meli_" + formattedContainerName + currentDir

	return contName
}

func formatLabels(label string) []string {
	f := func(c rune) bool {
		if c == colonRune {
			return true
		} else if c == equalsRune {
			return true
		}
		return false
	}
	// TODO: we should trim any whitespace before returning.
	// this will prevent labels like type= web
	return strings.FieldsFunc(label, f)
}

func formatPorts(port string) []string {
	f := func(c rune) bool {
		if c == colonRune {
			return true
		} else if c == equalsRune {
			return true
		}
		return false
	}
	// TODO: we should trim any whitespace before returning.
	// this will prevent labels like type= web
	return strings.FieldsFunc(port, f)
}

func formatServiceVolumes(volume, dockerComposeFile string) []string {
	f := func(c rune) bool {
		return c == colonRune
	}
	volume = os.ExpandEnv(volume)
	// TODO: we should trim any whitespace before returning.
	// this will prevent labels like type= web
	hostAndContainerPath := strings.FieldsFunc(volume, f)
	dockerComposeFileDir := filepath.Dir(dockerComposeFile)

	if strings.Contains(hostAndContainerPath[0], "./") {
		dockerComposeFilePath, _ := filepath.Abs(hostAndContainerPath[0])
		hostPath := filepath.Join(dockerComposeFilePath, dockerComposeFileDir)
		hostAndContainerPath[0] = hostPath
	} else if strings.HasPrefix(hostAndContainerPath[0], ".") {
		dockerComposeFileDirAbs, _ := filepath.Abs(dockerComposeFileDir)
		hostPath := filepath.Join(dockerComposeFileDirAbs, hostAndContainerPath[0])
		hostAndContainerPath[0] = hostPath
	}

	return hostAndContainerPath
}

func formatRegistryAuth(auth string) []string {
	f := func(c rune) bool {
		return c == colonRune
	}
	// TODO: we should trim any whitespace before returning.
	// this will prevent labels like type= web
	return strings.FieldsFunc(auth, f)
}

func formatComposePath(path string) []string {
	f := func(c rune) bool {
		// TODO; check if this is cross platform
		return c == slashRune
	}
	// TODO: we should trim any whitespace before returning.
	return strings.FieldsFunc(path, f)
}
