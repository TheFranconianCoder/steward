package miseconfig

// Repository is the outgoing boundary for local mise config files.
type Repository interface {
	ListFiles() ([]File, error)
	LoadFile(path string) (File, error)
	SaveFile(File) (File, error)
}
