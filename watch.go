package main

import (
	"fmt"
	"os"
	"time"
)

const (
	alarmAt = 25.0 // percent of periods throttled that is worth a message
	calmAt  = 5.0  // below this, the problem is over
)

// status is what we remember about one app between two scans.
type status struct {
	bad  int  // scans in a row above alarmAt
	told bool // we have sent a message about it
}

// watch keeps scanning, and sends a message when an app starts or stops being
// throttled. It never ends by itself.
func watch(top, webhook string) error {
	host, _ := os.Hostname()
	if err := alert(webhook, "CPUeater is watching "+host); err != nil {
		return err // better to find out now than at the first problem
	}
	fmt.Println("Checking every 30 seconds, and quiet until something changes. Stop with Ctrl+C.")

	throttledBefore := -1
	known := make(map[string]status)
	for {
		groups, err := findGroups(top)
		if err != nil {
			return err
		}
		apps := scan(groups, 10*time.Second)
		pods := podNames("/var/log/containers")
		seen := make(map[string]status)
		throttled := 0
		for _, app := range apps {
			if app.Rates.Throttled >= alarmAt {
				throttled++
			}
			name := nameOf(app.Folder, top, pods) + " on " + host
			now, text := compare(known[app.Folder], app, name)
			if text != "" {
				if err := alert(webhook, text); err != nil {
					fmt.Println("could not send that:", err)
					now.told = known[app.Folder].told // try again after the next scan
				}
			}
			seen[app.Folder] = now
		}
		known = seen // this also forgets apps that are gone

		if throttled != throttledBefore {
			fmt.Printf("%s checked %d apps, %d throttled\n", time.Now().Format("15:04:05"), len(apps), throttled)
			throttledBefore = throttled
		}
		time.Sleep(20 * time.Second)
	}
}

// compare looks at an app before and now, and returns a message if something
// changed. It waits for two bad scans in a row, because one can be a short
// peak that nobody needs to hear about.
func compare(before status, app App, name string) (status, string) {
	now := before
	if app.Rates.Throttled >= alarmAt {
		now.bad++
	} else {
		now.bad = 0
	}

	switch {
	case !before.told && now.bad >= 2:
		now.told = true
		return now, fmt.Sprintf("%s is throttled in %.0f%% of periods\nCause: %s\nFix: %s",
			name, app.Rates.Throttled, app.Cause, app.Fix)
	case before.told && app.Rates.Throttled < calmAt:
		now.told = false
		return now, "" + name + " is no longer throttled"
	}
	return now, ""
}
