package rotas

import (
	"desafio-crud-persistencia-usuario/src/controllers"
	"net/http"
)

var rotasUsuario = []Rota{
	{
		URI:    "/api/users",
		Metodo: http.MethodPost,
		Funcao: controllers.CriarUsuario,
	},
	{
		URI:    "/api/users",
		Metodo: http.MethodGet,
		Funcao: controllers.BuscarUsuarios,
	},
	{
		URI:    "/api/users/{usuarioId}",
		Metodo: http.MethodGet,
		Funcao: controllers.BuscarUsuarioPorId,
	},
	{
		URI:    "/api/users/{usuarioId}",
		Metodo: http.MethodPut,
		Funcao: controllers.AtualizarUsuario,
	},
	{
		URI:    "/api/users/{usuarioId}",
		Metodo: http.MethodDelete,
		Funcao: controllers.DeletarUsuario,
	},
}
