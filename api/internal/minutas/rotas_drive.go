package minutas

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Rotas devolve a conexão, a busca, a importação e a exportação do Google Drive (spec 066-I), com o x-limites.
func (d *Drive) Rotas(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	p := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/drive", Handler: p(120, d.verDrive)},
		{Metodo: http.MethodDelete, Caminho: "/v1/minutas/drive", Handler: p(10, d.desconectarDrive)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/drive/conectar", Handler: p(10, d.conectarDrive)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/drive/retorno", Handler: p(10, d.retornoDrive)},
		{Metodo: http.MethodGet, Caminho: "/v1/minutas/drive/arquivos", Handler: p(60, d.listarDrive)},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta/drive", Handler: limitarCorpo(corpoMaxDriveImportar, p(10, d.importarDrive(fila)))},
		{Metodo: http.MethodPost, Caminho: "/v1/minutas/{id}/drive", Handler: limitarCorpo(corpoMaxDriveExportar, p(10, d.exportarDrive))},
	}
}
