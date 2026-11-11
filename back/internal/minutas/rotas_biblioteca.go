package minutas

import (
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Corpos máximos do x-limites da Biblioteca.
const (
	corpoMaxPasta            = 4 << 10
	corpoMaxItem             = 8 << 10
	corpoMaxCompartilhamento = 16 << 10
)

// RotasBiblioteca devolve as rotas da Biblioteca (spec 056, item 21) com os limites do x-limites; a fila só insere o
// job de extração na transação do upload.
func (a *Arquivos) RotasBiblioteca(v sessao.Validador, fila *river.Client[pgx.Tx]) []rota.Rota {
	ler := func(h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(120, time.Minute), h)
	}
	escrever := func(corpo int64, h http.HandlerFunc) http.HandlerFunc {
		return limitarCorpo(corpo, sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), h))
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/biblioteca/pastas", Handler: ler(a.listarPastas)},
		{Metodo: http.MethodPost, Caminho: "/v1/biblioteca/pastas", Handler: escrever(corpoMaxPasta, a.criarPasta)},
		{Metodo: http.MethodPut, Caminho: "/v1/biblioteca/pastas/{id}", Handler: escrever(corpoMaxPasta, a.editarPasta)},
		{Metodo: http.MethodDelete, Caminho: "/v1/biblioteca/pastas/{id}", Handler: escrever(0, a.apagarPasta)},
		{Metodo: http.MethodGet, Caminho: "/v1/biblioteca/pastas/{id}/compartilhamentos", Handler: ler(a.verCompartilhamentosPasta)},
		{Metodo: http.MethodPut, Caminho: "/v1/biblioteca/pastas/{id}/compartilhamentos", Handler: escrever(corpoMaxCompartilhamento, a.compartilharPasta)},
		{Metodo: http.MethodGet, Caminho: "/v1/biblioteca/itens", Handler: ler(a.listarItens)},
		{Metodo: http.MethodPost, Caminho: "/v1/biblioteca/itens", Handler: escrever(corpoMaxItem, a.criarItem)},
		{Metodo: http.MethodPut, Caminho: "/v1/biblioteca/itens/{id}", Handler: escrever(corpoMaxPasta, a.editarItem)},
		{Metodo: http.MethodDelete, Caminho: "/v1/biblioteca/itens/{id}", Handler: escrever(0, a.apagarItem)},
		{Metodo: http.MethodGet, Caminho: "/v1/biblioteca/itens/{id}/compartilhamentos", Handler: ler(a.verCompartilhamentosItem)},
		{Metodo: http.MethodPut, Caminho: "/v1/biblioteca/itens/{id}/compartilhamentos", Handler: escrever(corpoMaxCompartilhamento, a.compartilharItem)},
		{Metodo: http.MethodPost, Caminho: "/v1/biblioteca/documentos", Handler: cortarCorpo(envioBiblioteca.maximo,
			sessao.Proteger(v, sessao.Atendente, limite.Novo(30, time.Minute), a.enviarDocumentoBiblioteca(fila)))},
	}
}
