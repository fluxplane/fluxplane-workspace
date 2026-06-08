// Package workspace defines portable workspace identity and selection models.
//
// The package is intentionally inert: it describes selected or declared
// workspace boundaries but does not resolve local paths, read files, load
// declarations, or bind to an agent runtime. Runtime resolution belongs in host
// packages such as fluxplane-core/runtime/workspace.
package workspace
