package repositorios

import (
	"database/sql"
	"desafio-crud-persistencia-usuario/src/modelos"
)

type Usuarios struct {
	db *sql.DB
}

func NovoRepositorioUsuarios(db *sql.DB) *Usuarios {
	return &Usuarios{db}
}

func (repositorio Usuarios) CriarUsuario(usuario modelos.Usuario) (uint64, error) {
	statement, erro := repositorio.db.Prepare(
		"INSERT INTO usuarios(first_name , last_name , biography) values (?,?,?)",
	)
	if erro != nil {
		return 0, erro
	}

	defer statement.Close()

	resultado, erro := statement.Exec(usuario.FirstName, usuario.LastName, usuario.Biography)
	if erro != nil {
		return 0, erro
	}

	ultimoIDInserido, erro := resultado.LastInsertId()
	if erro != nil {
		return 0, erro
	}

	return uint64(ultimoIDInserido), nil
}

func (repositorio Usuarios) BuscarUsuarios() ([]modelos.Usuario, error) {
	linhas, erro := repositorio.db.Query("SELECT * FROM usuarios")
	if erro != nil {
		return nil, erro
	}

	defer linhas.Close()
	var usuarios []modelos.Usuario

	for linhas.Next() {
		var usuario modelos.Usuario

		if erro := linhas.Scan(
			&usuario.ID,
			&usuario.FirstName,
			&usuario.LastName,
			&usuario.Biography,
		); erro != nil {
			return nil, erro
		}

		usuarios = append(usuarios, usuario)
	}

	return usuarios, nil
}

func (repositorio Usuarios) BuscarUsuarioPorID(ID uint64) (modelos.Usuario, error) {
	var usuario modelos.Usuario

	query := "SELECT * FROM usuarios WHERE id=?"

	erro := repositorio.db.QueryRow(query, ID).Scan(&usuario.ID, &usuario.FirstName, &usuario.LastName, &usuario.Biography)

	if erro != nil {
		return modelos.Usuario{}, erro
	}

	return usuario, nil
}

func (repositorio Usuarios) AtualizarUsuario(ID uint64, usuario modelos.Usuario) error {
	statement, erro := repositorio.db.Exec(
		"UPDATE usuarios set first_name=?, last_name=?, biography=? WHERE id=?",
		usuario.FirstName, usuario.LastName, usuario.Biography, ID,
	)
	if erro != nil {
		return erro
	}

	linhasAfetadas, erro := statement.RowsAffected()
	if erro != nil {
		return erro
	}

	if linhasAfetadas == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (repositorio Usuarios) DeletarUsuario(ID uint64) error {
	statement, erro := repositorio.db.Exec(
		"DELETE FROM usuarios WHERE id=?", ID,
	)
	if erro != nil {
		return erro
	}

	linhasAfetadas, erro := statement.RowsAffected()
	if erro != nil {
		return erro
	}

	if linhasAfetadas == 0 {
		return sql.ErrNoRows
	}

	return nil
}
