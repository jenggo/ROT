package main

import (
	"encoding/json"
	"os"
	"slices"

	"github.com/godbus/dbus/v5"
)

// notify shows a desktop notification. Failures are ignored: the status bar
// says the same thing.
func notify(title, body string) {
	conn, err := dbus.SessionBus()
	if err != nil {
		return
	}
	obj := conn.Object("org.freedesktop.Notifications", "/org/freedesktop/Notifications")
	_ = obj.Call("org.freedesktop.Notifications.Notify", 0,
		"rot", uint32(0), "", title, body, []string{},
		map[string]dbus.Variant{}, int32(4000)).Err
}

// maxRecent is how many documents the recent list keeps.
const maxRecent = 10

// addRecent records the paths the user opened, newest first.
func (a *app) addRecent(paths []string) {
	file, err := a.dataPath(recentFile)
	if err != nil {
		return
	}
	var list []string
	if blob, err := os.ReadFile(file); err == nil {
		_ = json.Unmarshal(blob, &list)
	}
	for _, p := range paths {
		if i := slices.Index(list, p); i >= 0 {
			list = slices.Delete(list, i, i+1)
		}
		list = slices.Insert(list, 0, p)
	}
	if len(list) > maxRecent {
		list = list[:maxRecent]
	}
	blob, err := json.Marshal(list)
	if err != nil {
		return
	}
	_ = writeFileAtomic(file, blob)
}
