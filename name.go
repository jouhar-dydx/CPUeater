package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// A container id is 64 characters long, using only 0-9 and a-f.
var containerID = regexp.MustCompile(`[0-9a-f]{64}`)

// nameOf turns the folder of a group into a name that people recognise.
func nameOf(folder, top string, pods map[string]string) string {
	if folder == top {
		return "this container" // we are inside it, so it's all we can see
	}

	base := filepath.Base(folder)
	if id := containerID.FindString(base); id != "" {
		if name, ok := pods[id]; ok {
			return name
		}
		return "container " + id[:12] // the same short id that docker ps shows
	}
	if strings.Contains(base, "-spawn-") {
		return "terminal tab"
	}

	name := strings.TrimSuffix(base, filepath.Ext(base)) // cut .service or .scope
	parts := strings.Split(name, "-")
	switch {
	case strings.HasPrefix(name, "snap."): // snap.firefox.firefox-1a2b
		name = strings.Split(name, ".")[1]
	case parts[0] == "app" && strings.HasSuffix(base, ".scope") && len(parts) > 2: // app-gnome-firefox-1234
		name = parts[len(parts)-2]
	case parts[0] == "app" && len(parts) > 1: // app-gnome-firefox@1a2b
		name, _, _ = strings.Cut(parts[len(parts)-1], "@")
	}
	return strings.ReplaceAll(name, `\x2d`, "-") // how systemd writes a dash
}

// podNames maps container ids to "namespace/pod (container)". Kubernetes
// keeps a log file for each container on the node, and its name says it all:
//
//	<pod>_<namespace>_<container>-<id>.log
func podNames(logs string) map[string]string {
	pods := make(map[string]string)
	files, _ := os.ReadDir(logs) // no such folder means this isn't a Kubernetes node
	for _, file := range files {
		id := containerID.FindString(file.Name())
		parts := strings.Split(file.Name(), "_")
		if id == "" || len(parts) != 3 {
			continue
		}
		container, _, _ := strings.Cut(parts[2], "-"+id)
		pods[id] = parts[1] + "/" + parts[0] + " (" + container + ")"
	}
	return pods
}
