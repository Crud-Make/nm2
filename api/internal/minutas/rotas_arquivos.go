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

// Rotas devolve modelos de peça, documentos do processo e timbrado com os limites do x-limites;
// a fila só insere o job de extração na transação do upload.
func (a *Arquivos) Rotas(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	ler := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	escrever := func(p sessao.Papel, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, p, limite.Novo(30, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/modelos-peca", Handler: ler(a.listarModelos)},
		{Metodo: http.MethodPost, Caminho: "/v1/modelos-peca", Handler: escrever(sessao.Atendente, a.criarModelo(fila))},
		{Metodo: http.MethodDelete, Caminho: "/v1/modelos-peca/{id}", Handler: escrever(sessao.Atendente, a.desativarModelo)},
		{Metodo: http.MethodGet, Caminho: "/v1/contatos/{id}/documentos-minuta", Handler: ler(a.listarDocumentos)},
		{Metodo: http.MethodPost, Caminho: "/v1/contatos/{id}/documentos-minuta", Handler: escrever(sessao.Atendente, a.enviarDocumento(fila))},
		{Metodo: http.MethodGet, Caminho: "/v1/timbrado", Handler: ler(a.verTimbrado)},
		{Metodo: http.MethodPut, Caminho: "/v1/timbrado", Handler: escrever(sessao.Admin, a.trocarTimbrado)},
	}
}
