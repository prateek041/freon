package provider

type Provider interface {
	Name() string
	Dirs() []string         // directories relevant for this provider
	Match(path string) bool // does this file belong to this provider
	Parse()                 // Reads the items of the file and put them in the database.
}
