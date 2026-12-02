package template

import (
	_ "embed"
	"strings"
)

//go:embed osmap
var mapData string

type OSVersion struct {
	Name    string
	Arch    string
	Default string
	Labels  []string
}

func OSMap() map[string][]OSVersion {
	osmap := map[string][]OSVersion{}
	var name string
	var arch string
	for _, line := range strings.Split(mapData, "\n") {
		line = strings.TrimSpace(line)
		if line != "" {
			for i, field := range strings.Split(line, " ") {
				switch i {
				case 0:
					name = field
					osmap[name] = []OSVersion{}
				case 1:
					arch = field
				default:
					version := OSVersion{Labels: []string{}}
					for _, label := range strings.Split(field, ",") {
						version.Labels = append(version.Labels, label)
					}
					version.Name = name
					version.Arch = arch
					version.Default = version.Labels[len(version.Labels)-1]
					osmap[name] = append(osmap[name], version)
				}
			}
		}
	}
	return osmap
}
