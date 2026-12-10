package synapse

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const chromaCatalogMarker = "LightingManager.onStorageChange_ChromaStudioUsers jsonNewValue:"
const chromaDisabledMarker = "LightingManager.enableAdvancedEngine() ==><== enable:false"

var chromaProfileState = regexp.MustCompile(`LightingManager\.(?:onStorageChange_ChromaStudioUsers ==><== final|enableAdvancedEngine\(\) LIGHTING_VARS\.advancedEngine:\d+,) (?:this\.)?isAdvancedEngine:(true|false), this\.advancedProfileId:([\w-]+)?(?: ==><==)?\s*$`)

type chromaUser struct {
	Profiles []struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	} `json:"profiles"`
}

// ReadChromaProfile resolves the last applied profile in the lighting-engine
// logs next to the selected systray log. An empty result means the active
// profile could not be determined or Chroma Studio is disabled.
func ReadChromaProfile(systrayPath string) string {
	paths, err := matchingLogs(filepath.Join(filepath.Dir(systrayPath), "lighting-engine*.log"))
	if err != nil {
		return ""
	}

	var stateFound bool
	var profileID string
	var catalog []chromaUser
	var catalogFound bool
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			return ""
		}
		info, err := file.Stat()
		if err == nil {
			err = scanLogBackward(file, info.Size(), func(line string) bool {
				if !stateFound {
					switch {
					case strings.HasSuffix(strings.TrimSpace(line), chromaDisabledMarker):
						stateFound = true
					case strings.Contains(line, "this.advancedProfileId:"):
						if match := chromaProfileState.FindStringSubmatch(line); match != nil {
							stateFound = true
							if match[1] == "true" && match[2] != "undefined" && match[2] != "null" {
								profileID = match[2]
							}
						}
					}
				}
				if !catalogFound {
					if _, payload, ok := strings.Cut(line, chromaCatalogMarker); ok {
						var parsed []chromaUser
						// Lighting Engine can log the same JSON array twice on one line.
						if json.NewDecoder(strings.NewReader(payload)).Decode(&parsed) == nil && parsed != nil {
							catalog, catalogFound = parsed, true
						}
					}
				}
				return stateFound && (profileID == "" || catalogFound)
			})
		}
		file.Close()
		if err != nil || (stateFound && profileID == "") {
			return ""
		}
		if stateFound && catalogFound {
			break
		}
	}
	if stateFound {
		for _, user := range catalog {
			for _, profile := range user.Profiles {
				if profile.ID == profileID && strings.TrimSpace(profile.Name) != "" {
					return profile.Name
				}
			}
		}
	}
	return ""
}
