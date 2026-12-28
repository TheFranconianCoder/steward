package miseconfig

// UseCases lists, loads, validates and saves local mise config files.
type UseCases struct {
	repo Repository
}

// New creates the mise config use cases around a repository gateway.
func New(repo Repository) *UseCases {
	return &UseCases{repo: repo}
}

// ListFiles returns config.toml and existing conf.d files.
func (u *UseCases) ListFiles() ([]File, error) {
	return u.repo.ListFiles()
}

// LoadFile loads one allowed local config file.
func (u *UseCases) LoadFile(path string) (File, error) {
	return u.repo.LoadFile(path)
}

// SaveFile validates and persists one local config file.
func (u *UseCases) SaveFile(file File) (File, error) {
	if err := Validate(file); err != nil {
		return File{}, err
	}

	return u.repo.SaveFile(file)
}
