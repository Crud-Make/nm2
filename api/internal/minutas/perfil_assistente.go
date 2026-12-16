package minutas

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/minutas/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites do assistente de perfil (spec 056, item 12).
const (
	minPecasAssistente   = 3
	maxTokensAssistente  = 2000
	motivoPerfilInvalido = "a IA não propôs um perfil válido; tente de novo"
	instrucoesAssistente = `Você lê peças jurídicas de um advogado brasileiro e descreve como ele escreve, para as próximas minutas seguirem o estilo dele.
Responda SOMENTE com um objeto JSON, sem texto antes ou depois, com estes campos:
- "tom" (obrigatório, até 300 caracteres): o tom da escrita, ex.: "firme e técnico, sem adjetivos".
- "formalidade" (obrigatório): "formal", "equilibrada" ou "simples".
- "extensao" (obrigatório): "concisa", "media" ou "detalhada".
- "estrutura" (até 2000 caracteres): a estrutura que as peças seguem (tópicos, ordem).
- "usar" (até 30 itens de até 120 caracteres): expressões que o advogado costuma usar.
- "evitar" (até 30 itens de até 120 caracteres): expressões que ele evita.
Descreva só a forma, nunca o conteúdo dos casos. Não inclua nomes, marcadores como [NOME_0001], datas, valores nem fatos.`
)

// motivosPecaAssistente é como o advogado lê a peça que não serve.
var motivosPecaAssistente = map[string]string{
	arqExtraindo: "ainda está sendo lida", arqIlegivel: "está ilegível", arqGrande: "é grande demais",
}

// ErrPecasAssistente é a lista com menos de 3 ou mais de 10 peças, ou repetida: vira 422.
var ErrPecasAssistente = errors.New("minutas: escolha de 3 a 10 peças diferentes")

// ProporPerfil lê de 3 a 10 peças de estilo prontas do advogado (tarjadas) e devolve os campos que a IA propõe;
// nada é gravado.
func (m *Modulo) ProporPerfil(ctx context.Context, q Quem, ids []pgtype.UUID) (CamposPerfil, error) {
	if len(ids) < minPecasAssistente || len(ids) > maxPecasPerfil || !semRepetir(ids) {
		return CamposPerfil{}, ErrPecasAssistente
	}
	trechos, err := m.trechosAssistente(ctx, q, ids)
	if err != nil {
		return CamposPerfil{}, err
	}
	r, err := m.modelo.Conversar(ctx, ia.Pedido{
		Modelo: ia.ModeloConversa, Esforco: ia.EsforcoMedio, Estavel: instrucoesAssistente, MaxTokens: maxTokensAssistente,
		Mensagens: usuario("Peças do advogado:\n\n" + strings.Join(trechos, "\n\n---\n\n")),
	})
	registrarUsoAssistente(ctx, q, r.Uso)
	m.gastarIA(ctx, q.TenantID, r.Uso)
	if motivo, ok := motivoIA(err); ok {
		return CamposPerfil{}, ErrIAFora{Motivo: string(motivo)}
	}
	if err != nil {
		return CamposPerfil{}, fmt.Errorf("chamar modelo no assistente de perfil: %w", err)
	}
	campos, err := lerProposta([]byte(objetoJSON(r.Texto)))
	if err != nil {
		slog.WarnContext(ctx, "minutas: assistente de perfil fora do esquema", "tenant_id", q.TenantID.String())
		return CamposPerfil{}, ErrIAFora{Motivo: motivoPerfilInvalido}
	}
	return campos, nil
}

// trechosAssistente confere cada peça (do advogado, pronta) e devolve o começo de cada uma tarjado também com os
// nomes de terceiros, como as peças de estilo na geração.
func (m *Modulo) trechosAssistente(ctx context.Context, q Quem, ids []pgtype.UUID) ([]string, error) {
	achadas, err := db.New(m.pool).ListarPecasEstiloPorIds(ctx, db.ListarPecasEstiloPorIdsParams{
		TenantID: q.TenantID, CriadoPor: q.UsuarioID, Ids: ids,
	})
	if err != nil {
		return nil, fmt.Errorf("ler peças do assistente: %w", err)
	}
	porID := make(map[pgtype.UUID]db.ListarPecasEstiloPorIdsRow, len(achadas))
	for _, a := range achadas {
		porID[a.ID] = a
	}
	anon := novoAnonimizador()
	trechos := make([]string, 0, len(ids))
	for _, id := range ids {
		a, ok := porID[id]
		if !ok {
			return nil, PecaInvalida{ID: id, Motivo: "não é uma peça de estilo sua"}
		}
		if a.Estado != arqPronto {
			return nil, PecaInvalida{ID: id, Motivo: motivosPecaAssistente[a.Estado]}
		}
		t, err := anon.tarjarComPessoas(cortar(a.Texto, charsPorTrecho), "a peça "+id.String())
		if err != nil {
			return nil, err
		}
		trechos = append(trechos, t)
	}
	return trechos, nil
}

// objetoJSON tira o que o modelo puser em volta do objeto (cerca de código, frase); o esquema é conferido depois.
func objetoJSON(texto string) string {
	ini, fim := strings.Index(texto, "{"), strings.LastIndex(texto, "}")
	if ini < 0 || fim < ini {
		return texto
	}
	return texto[ini : fim+1]
}

// registrarUsoAssistente loga tokens e custo da chamada (também da recusa): o assistente não tem minuta onde somar.
func registrarUsoAssistente(ctx context.Context, q Quem, uso ia.Uso) {
	slog.InfoContext(ctx, "perfil.proposto", "tenant_id", q.TenantID.String(), "modelo", uso.Modelo,
		"tokens_entrada", uso.Entrada+uso.CacheLida+uso.CacheEscrita, "tokens_saida", uso.Saida, "custo_centavos", uso.CustoCentavos)
}

// corpoMaxAssistente é o x-limites do POST /v1/perfis-escrita/assistente.
const corpoMaxAssistente = 4 << 10

func (m *Modulo) proporPerfilHTTP(w http.ResponseWriter, r *http.Request) {
	var c struct {
		PecaIDs []string `json:"pecaIds"`
	}
	if !lerJSON(w, r, &c) {
		return
	}
	ids, ok := lerIDs(c.PecaIDs)
	if !ok {
		sessao.Problema(w, http.StatusBadRequest, "pecaIds invalido")
		return
	}
	campos, err := m.ProporPerfil(r.Context(), quemDe(r), ids)
	peca, pecaFora := errors.AsType[PecaInvalida](err)
	sobrou, temDado := errors.AsType[ErrDadoPessoalSobrou](err)
	fora, semIA := errors.AsType[ErrIAFora](err)
	switch {
	case err == nil:
		responder(w, http.StatusOK, campos)
	case errors.Is(err, ErrPecasAssistente):
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "pecas fora do limite", "Escolha de 3 a 10 peças diferentes.")
	case pecaFora:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "peca invalida", peca.Error())
	case temDado:
		problemaComDetalhe(w, http.StatusUnprocessableEntity, "dado pessoal na peca", sobrou.Error())
	case semIA:
		problemaComDetalhe(w, http.StatusServiceUnavailable, "provedor de ia indisponivel", fora.Motivo)
	default:
		responderErro(w, r, "propor perfil", err)
	}
}
