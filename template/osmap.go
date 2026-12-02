package template

import (
	_ "embed"
	"github.com/rstms/netboot/message"
	"strings"
)

//go:embed osmap
var mapData string

/*
type OSVersion struct {
	Name    string
	Arch    string
	Default string
	Latest  bool
	Labels  []string
}
*/

func OSMap() map[string][]message.NetbootOSMap {
	osmap := map[string][]message.NetbootOSMap{}
	var name string
	var arch string
	for _, line := range strings.Split(mapData, "\n") {
		line = strings.TrimSpace(line)

		if line != "" {
			words := strings.Split(line, " ")
			for i, field := range words {
				switch i {
				case 0:
					name = field
					osmap[name] = []message.NetbootOSMap{}
				case 1:
					arch = field
				default:
					version := message.NetbootOSMap{Labels: []string{}}
					for _, label := range strings.Split(field, ",") {
						version.Labels = append(version.Labels, label)
					}
					version.Name = name
					version.Arch = arch
					version.Default = version.Labels[len(version.Labels)-1]
					version.Latest = i == len(words)-1
					osmap[name] = append(osmap[name], version)
				}
			}
		}
	}
	return osmap
}
