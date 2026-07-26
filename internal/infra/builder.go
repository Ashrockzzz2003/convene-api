package infra

type builder struct {
	infra *Infra
	err   error
}

func New() *builder {
	return &builder{
		infra: &Infra{},
	}
}

func (b *builder) Build() (*Infra, error) {
	for _, r := range b.infra.resources {
		if err := r.Startup(); err != nil {
			_ = b.infra.Shutdown() // close if any client start fails
			return b.infra, err
		}
	}
	return b.infra, nil
}
