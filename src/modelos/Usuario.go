package modelos

import (
	"errors"
	"strings"
)

type Usuario struct {
	ID        uint64 `json:"id,omitempty"`
	FirstName string `json:"first_name,omitempty"`
	LastName  string `json:"last_name,omitempty"`
	Biography string `json:"biography,omitempty"`
}

func (usuario *Usuario) ValidarParametros() error {
	if usuario.FirstName == "" {
		return errors.New("O campo primeiro nome é obrigatório")
	}
	if usuario.LastName == "" {
		return errors.New("O campo último nome é obrigatório")
	}

	usuario.FirstName = strings.TrimSpace(usuario.FirstName)
	usuario.LastName = strings.TrimSpace(usuario.LastName)
	usuario.Biography = strings.TrimSpace(usuario.Biography)

	return nil
}
