package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNameOf(t *testing.T) {
	top := "/sys/fs/cgroup"
	web := strings.Repeat("ab", 32) // a made-up container id
	api := strings.Repeat("cd", 32)

	logs := t.TempDir()
	file := filepath.Join(logs, "checkout-7d9f_shop_my-api-"+api+".log")
	if err := os.WriteFile(file, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	pods := podNames(logs)

	tests := []struct{ folder, want string }{
		{"", "this container"},
		{"/system.slice/burst.service", "burst"},
		{"/system.slice/docker-" + web + ".scope", "container abababababab"},
		{"/kubepods.slice/cri-containerd-" + api + ".scope", "shop/checkout-7d9f (my-api)"},
		{"/kubepods/burstable/pod1234/" + api, "shop/checkout-7d9f (my-api)"},
		{"/app.slice/app-gnome-firefox-4321.scope", "firefox"},
		{"/app.slice/app-gnome-google\\x2dchrome-4321.scope", "google-chrome"},
		{"/app.slice/app-org.gnome.Nautilus@1a2b.service", "org.gnome.Nautilus"},
		{"/app.slice/snap.code.code-1a2b-3c4d.scope", "code"},
		{"/app.slice/vte-spawn-1a2b-3c4d.scope", "terminal tab"},
	}
	for _, test := range tests {
		if got := nameOf(top+test.folder, top, pods); got != test.want {
			t.Errorf("%s: got %q, want %q", test.folder, got, test.want)
		}
	}
}
