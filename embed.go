// Package workflowtracker embeds the files that install copies to the user's machine.
package workflowtracker

import "embed"

// Assets holds the systemd units and the GNOME Shell extension.
//
//go:embed assets/systemd gnome-extension/workflow-tracker@erlonl
var Assets embed.FS
