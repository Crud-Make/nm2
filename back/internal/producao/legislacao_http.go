package producao

import (
	"context"
	"errors"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/back/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/back/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/producao/internal/db"
)

// corpo-max da pergunta (contrato): 1.000 caracteres de até 4 bytes, mais a norma e o JSON.
const corpoMaxPergunta = 8192

// Enfileirar põe o job da carga na fila; *river.Client[pgx.Tx] cumpre.
type Enfileirar func(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error

// FilaDoRiver adapta o cliente do River ao Enfileirar.
func FilaDoRiver(fila *river.Client[pgx.Tx]) Enfileirar {
	return func(ctx context.Context, args river.JobArgs, opts *river.InsertOpts) error {
		_, err := fila.Insert(ctx, args, opts)
		return err
	}
}

// NormaCarregada é o schema NormaLegislacao do contrato.
type NormaCarregada struct {
	ID          string     `json:"id"`
	Apelido     string     `json:"apelido"`
	NomeOficial string     `json:"nomeOficial"`
	Area        string     `json:"area,omitempty"`
	Artigos     int32      `json:"artigos"`
	CarregadaEm *time.Time `json:"carregadaEm,omitempty"`
	// Spec 054: quantos artigos já têm embedding e o motivo da última carga que falhou.
	TrechosComEmbedding int32  `json:"trechosComEmbedding"`
	ErroCarga           string `json:"erroCarga,omitempty"`
}

// RotasLegislacao entrega a Fundamentação (spec 034-B): normas, pergunta e a carga pelo dono da plataforma.
func RotasLegislacao(v sessao.Validador, banco Banco, f *Fundamentador, enfileirar Enfileirar) []rota.Rota {
	proteger := func(porMinuto int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(porMinuto, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodGet, Caminho: "/v1/legislacao/normas", Handler: proteger(120, listarNormasHTTP(banco))},
		{Metodo: http.MethodGet, Caminho: "/v1/legislacao/busca", Handler: proteger(60, buscarArtigosHTTP(banco))},
		{Metodo: http.MethodPost, Caminho: "/v1/legislacao/perguntas", Handler: limitarCorpo(corpoMaxPergunta, proteger(20, perguntarHTTP(f)))},
		{Metodo: http.MethodPost, Caminho: "/v1/plataforma/legislacao/carga", Handler: limitarCorpo(0, proteger(5, soDonoPlataforma(cargaHTTP(enfileirar))))},
	}
}

func listarNormasHTTP(banco Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		linhas, err := db.New(banco).ListarNormas(r.Context())
		if err != nil {
			falhar(w, r, "listar normas", err)
			return
		}
		itens := make([]NormaCarregada, 0, len(linhas))
		for _, l := range linhas {
			n := NormaCarregada{ID: l.ID.String(), Apelido: l.Apelido, NomeOficial: l.NomeOficial, Area: l.Area.String, Artigos: l.ArtigosCount,
				TrechosComEmbedding: l.ComEmbedding, ErroCarga: l.ErroCarga.String}
			if l.CarregadaEm.Valid {
				n.CarregadaEm = &l.CarregadaEm.Time
			}
			itens = append(itens, n)
		}
		responder(w, http.StatusOK, map[string]any{"itens": itens})
	}
}

type corpoPergunta struct {
	Pergunta string `json:"pergunta"`
	Norma    string `json:"norma"`
}

func perguntarHTTP(f *Fundamentador) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var c corpoPergunta
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		res, err := f.Perguntar(r.Context(), identidade(r).TenantID, c.Pergunta, c.Norma)
		switch {
		case errors.Is(err, ErrPerguntaCurta):
			sessao.Problema(w, http.StatusUnprocessableEntity, MensagemPerguntaCurta)
		case errors.Is(err, ErrPerguntaLonga):
			sessao.Problema(w, http.StatusUnprocessableEntity, "A pergunta passa de 1.000 caracteres.")
		case err != nil:
			falhar(w, r, "perguntar à legislação", err)
		default:
			responder(w, http.StatusOK, res)
		}
	}
}

func cargaHTTP(enfileirar Enfileirar) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := enfileirar(r.Context(), CarregarLegislacaoArgs{Todas: true}, nil); err != nil {
			falhar(w, r, "enfileirar carga da legislação", err)
			return
		}
		responder(w, http.StatusAccepted, map[string]any{"enfileirada": true})
	}
}

// soDonoPlataforma responde 404 a quem não é dono da plataforma, como a Central de chaves (spec 025).
func soDonoPlataforma(h http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !identidade(r).DonoPlataforma {
			sessao.Problema(w, http.StatusNotFound, "Não encontrado")
			return
		}
		h(w, r)
	}
}
