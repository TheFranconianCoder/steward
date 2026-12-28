// Package mise contains the mise domain entity and use cases.
package mise

// InstallURL is the documentation page shown when mise is missing.
const InstallURL = "https://mise.jdx.dev/getting-started.html"

// Source identifies the config file that requested a tool.
type Source struct {
	Type string
	Path string
}

// ToolRecord is one entry in `mise ls --json`.
type ToolRecord struct {
	Version          string
	RequestedVersion string
	InstallPath      string
	Source           *Source
	Installed        bool
	Active           bool
}

// Outdated describes one tool that mise can upgrade.
type Outdated struct {
	Name      string
	Requested string
	Current   *string
	Bump      *string
	Latest    string
	Source    *Source
}
