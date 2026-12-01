package template

import (
	_ "embed"
	"strings"
)

//go:embed osmap
var mapData string

type OSVersion struct {
	Default string
	Labels  []string
}

func OSMap() map[string][]OSVersion {
	osmap := map[string][]OSVersion{}
	var name string
	for _, line := range strings.Split(mapData, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			for i, field := range strings.Split(line, " ") {
				switch i {
				case 0:
					name = field
					osmap[name] = []OSVersion{}
				default:
					version := OSVersion{Labels: []string{}}
					for _, label := range strings.Split(field, ",") {
						version.Labels = append(version.Labels, label)
					}
					version.Default = version.Labels[len(version.Labels)-1]
					osmap[name] = append(osmap[name], version)
				}
			}
		}
	}
	return osmap
}
