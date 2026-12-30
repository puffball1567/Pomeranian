package buildinfo

import (
	_ "embed"
	"encoding/json"
)

type KoichiroRelease struct {
	Version    string `json:"version"`
	LinuxAMD64 struct {
		ArchiveSHA256 string `json:"archiveSHA256"`
		Executables   struct {
			Koichiro string `json:"koichiro"`
			Frontend string `json:"koichiro-c"`
		} `json:"executables"`
	} `json:"linuxAMD64"`
}

//go:embed koichiro-defaults.json
var koichiroDefaults []byte

var defaultKoichiro = readKoichiroDefaults()

func readKoichiroDefaults() KoichiroRelease {
	var release KoichiroRelease
	if err := json.Unmarshal(koichiroDefaults, &release); err != nil {
		panic(err)
	}
	return release
}

// DefaultKoichiroRelease identifies the distribution used for managed installs.
func DefaultKoichiroRelease() KoichiroRelease {
	return defaultKoichiro
}
