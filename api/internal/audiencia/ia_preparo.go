package audiencia

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Modos do preparo (useIaAudiencia.ts:18) e limites da blindagem do NM ONE (ia-preparar-audiencia/index.ts:193-198).
const (
	ModoResumo       = "resumo"
	ModoPerguntas    = "perguntas"
	maxBlocosPreparo = 4
	corpoMaxPreparo  = 131072
)

// errModoInvalido vira 422 sem chamar a IA (index.ts:93-95).
var errModoInvalido = errors.New("modo deve ser resumo, perguntas ou livre")

// Bloco é um grupo do preparo: "Pontos de atenção" ou "Ao cliente", com os itens.
type Bloco struct {
	Titulo string   `json:"titulo"`
	Itens  []string `json:"itens"`
}

// Preparo é o rascunho da IA para o advogado ler (schema PreparoDaAudiencia); nada é gravado.
type Preparo struct {
	Modo       string    `json:"modo"`
	Titulo     string    `json:"titulo"`
	Paragrafos []string  `json:"paragrafos"`
	Blocos     []Bloco   `json:"blocos"`
	Aviso      *string   `json:"aviso"`
	GeradoEm   time.Time `json:"geradoEm"`
}

// Preparar lê a audiência do tenant, o processo, o barema e as testemunhas, junta o texto colado e o comando
// da equipe e pede o preparo à IA (spec 055, parte B, e spec 079).
func Preparar(ctx context.Context, b Banco, a *processo.Assistente, tenant, id pgtype.UUID, pp PedidoDePreparo, agora time.Time) (Preparo, error) {
	if err := pp.validar(); err != nil {
		return Preparo{}, err
	}
	d, err := Ver(ctx, b, tenant, id)
	if err != nil {
		return Preparo{}, err
	}
	ts, err := ListarTestemunhas(ctx, b, tenant, id)
	if err != nil {
		return Preparo{}, err
	}
	ficha, err := fichaDoProcesso(ctx, b, tenant, d.ProcessoID)
	if err != nil {
		return Preparo{}, err
	}
	var p Preparo
	pedido := processo.Pedido{Onde: "preparo da audiência", Instrucao: pp.instrucao(),
		Contexto: contextoDoPreparo(d, ficha, ts, agora) + pp.complemento(), MaxTokens: 2400}
	if err := a.PedirJSON(ctx, tenant, pedido, &p); err != nil {
		return Preparo{}, err
	}
	return normalizarPreparo(p, pp.Modo, agora), nil
}

// fichaDoProcesso devolve nil quando a audiência não tem processo cadastrado (index.ts:151).
func fichaDoProcesso(ctx context.Context, b Banco, tenant pgtype.UUID, processoID string) (*processo.Ficha, error) {
	var pid pgtype.UUID
	if processoID == "" || pid.Scan(processoID) != nil {
		return nil, nil //nolint:nilnil // sem processo não é erro: o contexto diz que não há vínculo
	}
	f, err := processo.VerFicha(ctx, b, tenant, pid)
	if err != nil {
		return nil, fmt.Errorf("processo da audiência: %w", err)
	}
	return &f, nil
}

// normalizarPreparo tira bloco vazio e corta em 4, como o NM ONE (index.ts:194-198).
func normalizarPreparo(p Preparo, modo string, agora time.Time) Preparo {
	blocos := make([]Bloco, 0, maxBlocosPreparo)
	for _, bl := range p.Blocos {
		if len(bl.Itens) > 0 && len(blocos) < maxBlocosPreparo {
			blocos = append(blocos, bl)
		}
	}
	if p.Paragrafos == nil {
		p.Paragrafos = []string{}
	}
	p.Blocos, p.Modo, p.GeradoEm = blocos, modo, agora
	return p
}

// RotasIA entrega o preparo da audiência pela IA (spec 055, parte B): sessão, papel e 10 por minuto, só no clique.
func RotasIA(v sessao.Validador, b Banco, a *processo.Assistente) []rota.Rota {
	h := sessao.Proteger(v, sessao.Atendente, limite.Novo(10, time.Minute), prepararHTTP(b, a))
	return []rota.Rota{{Metodo: http.MethodPost, Caminho: "/v1/audiencias/{id}/preparo-ia", Handler: limitarCorpo(corpoMaxPreparo, h)}}
}

func prepararHTTP(b Banco, a *processo.Assistente) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := idDoCaminho(w, r, tituloNaoEncontrada)
		if !ok {
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		// Audiência de outro tenant dá 404 antes de ler o corpo (Security Gate).
		if _, err := Ver(r.Context(), b, tenant, id); err != nil {
			responderPreparo(w, r, Preparo{}, err)
			return
		}
		var corpo PedidoDePreparo
		if err := lerCorpo(r, &corpo); err != nil {
			recusarCorpo(w, err)
			return
		}
		p, err := Preparar(r.Context(), b, a, tenant, id, corpo, time.Now())
		responderPreparo(w, r, p, err)
	}
}

func responderPreparo(w http.ResponseWriter, r *http.Request, p Preparo, err error) {
	e, eia := errors.AsType[*processo.ErroIA](err)
	switch {
	case errors.Is(err, errModoInvalido):
		sessao.Problema(w, http.StatusUnprocessableEntity, "Escolha resumo, perguntas ou livre.")
	case errors.Is(err, errSemComando), errors.Is(err, errTextoLongo), errors.Is(err, errComandoLong):
		sessao.Problema(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, ErrNaoEncontrada):
		sessao.Problema(w, http.StatusNotFound, tituloNaoEncontrada)
	case eia:
		slog.WarnContext(r.Context(), "audiencia: preparo sem resposta", "motivo", e.Motivo, "erro", e)
		processo.ProblemaIA(w, e.Motivo)
	case err != nil:
		falhar(w, r, "preparo da audiência", err)
	default:
		responder(w, http.StatusOK, p)
	}
}
