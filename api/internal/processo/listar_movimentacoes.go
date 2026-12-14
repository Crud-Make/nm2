package processo

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo/internal/db"
)

// Banco é o que as consultas precisam: pool ou transação.
type Banco = db.DBTX

// porPagina é o tamanho fixo da aba (spec 004, parte B).
const porPagina = 30

// PaginaMovimentacoes traz a página e o cursor da próxima, vazio quando acabou.
type PaginaMovimentacoes struct {
	Itens   []Movimentacao
	Proximo string
}

// FiltroDaCaixa recorta a aba Movimentações. Os booleanos saem dos cliques do painel (spec 042, cenário 4).
type FiltroDaCaixa struct {
	SoSemCliente bool
	SoNaoLidas   bool
	SoComPrazo   bool
	Ciencia      string // "", pendente ou dada
	AdvogadoID   pgtype.UUID
	CaixaID      pgtype.UUID
	Tribunal     string
	Cursor       string
}

// ListarMovimentacoes pagina a mais recente primeiro; os nomes dos clientes vêm numa consulta do módulo contato.
func ListarMovimentacoes(ctx context.Context, b Banco, tenantID pgtype.UUID, f FiltroDaCaixa) (PaginaMovimentacoes, error) {
	em, id, err := posicao(f.Cursor)
	if err != nil {
		return PaginaMovimentacoes{}, err
	}
	linhas, err := db.New(b).ListarCaixaMovimentacoes(ctx, db.ListarCaixaMovimentacoesParams{
		TenantID: tenantID, SoSemCliente: f.SoSemCliente, SoNaoLidas: f.SoNaoLidas, SoComPrazo: f.SoComPrazo,
		Ciencia: f.Ciencia, AdvogadoID: f.AdvogadoID, CaixaFiltro: f.CaixaID, Tribunal: f.Tribunal,
		CursorEm: em, CursorID: id, Limite: porPagina + 1, // a sobra diz se há próxima
	})
	if err != nil {
		return PaginaMovimentacoes{}, fmt.Errorf("listar movimentações: %w", err)
	}
	var p PaginaMovimentacoes
	var contatos []pgtype.UUID
	for i, l := range linhas {
		if i == porPagina {
			p.Proximo = novoCursor(p.Itens[i-1].RecebidoEm, p.Itens[i-1].ID)
			break
		}
		p.Itens = append(p.Itens, Movimentacao{
			ID: l.ID, ProcessoID: l.ProcessoID, NumeroCNJ: l.NumeroCnj, Origem: l.Origem, Assunto: l.Assunto,
			Remetente: l.Remetente, RecebidoEm: l.RecebidoEm.Time, DataMovimento: l.DataMovimento.Time,
			Leitura: leituraDe(l.LeituraSituacao, l.LeituraTipo, l.ResumoEquipe, l.ResumoCliente, l.LeituraEditada, l.AvisadaEm),
			Prazo:   prazoDe(l.PrazoID, l.PrazoDias, l.PrazoCorrido, l.PrazoDataLimite, l.PrazoCumpridoEm),
			Ciencia: cienciaDe(l.CienciaEm, l.CienciaPor, l.CienciaPorNome), Advogado: pessoaDe(l.AdvogadoID, l.AdvogadoNome),
			Caixa: pessoaDe(l.CaixaID, l.CaixaNome.String), Tribunal: l.Tribunal,
		})
		if l.ContatoID.Valid {
			contatos = append(contatos, l.ContatoID)
			p.Itens[i].Cliente = &Cliente{ID: l.ContatoID}
		}
	}
	return p, nomear(ctx, b, tenantID, p.Itens, contatos)
}

// nomear completa o nome dos clientes de uma vez, sem uma consulta por linha.
func nomear(ctx context.Context, b Banco, tenantID pgtype.UUID, itens []Movimentacao, contatos []pgtype.UUID) error {
	nomes, err := contato.Nomes(ctx, b, tenantID, contatos)
	if err != nil {
		return fmt.Errorf("nomes dos clientes: %w", err)
	}
	for i := range itens {
		if c := itens[i].Cliente; c != nil {
			c.Nome = nomes[c.ID]
		}
	}
	return nil
}

func listarHTTP(pool Banco) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		f, err := filtroDaCaixa(r)
		if err != nil {
			sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
			return
		}
		tenant, _ := sessao.TenantID(r.Context())
		p, err := ListarMovimentacoes(r.Context(), pool, tenant, f)
		if errors.Is(err, ErrCursorInvalido) {
			sessao.Problema(w, http.StatusBadRequest, "filtro invalido")
			return
		}
		if err != nil {
			falhar(w, r, "listar movimentações", err)
			return
		}
		itens := make([]movimentacaoJSON, len(p.Itens))
		for i, m := range p.Itens {
			itens[i] = m.paraJSON()
		}
		corpo := map[string]any{"itens": itens}
		if p.Proximo != "" {
			corpo["proximoCursor"] = p.Proximo
		}
		responder(w, corpo)
	}
}

func filtroDaCaixa(r *http.Request) (FiltroDaCaixa, error) {
	so, err := consultaBool(r, "semCliente")
	if err != nil {
		return FiltroDaCaixa{}, err
	}
	q := r.URL.Query()
	leitura, prazo, ciencia, tribunal := q.Get("leitura"), q.Get("prazo"), q.Get("ciencia"), q.Get("tribunal")
	if (leitura != "" && leitura != "naoLidas") || (prazo != "" && prazo != "com") ||
		(ciencia != "" && ciencia != "pendente" && ciencia != "dada") || len(tribunal) > 60 {
		return FiltroDaCaixa{}, errFiltroInvalido
	}
	f := FiltroDaCaixa{
		SoSemCliente: so, SoNaoLidas: leitura == "naoLidas", SoComPrazo: prazo == "com",
		Ciencia: ciencia, Tribunal: tribunal, Cursor: q.Get("cursor"),
	}
	if a := q.Get("advogadoId"); a != "" && f.AdvogadoID.Scan(a) != nil {
		return FiltroDaCaixa{}, errFiltroInvalido
	}
	if c := q.Get("caixaId"); c != "" && f.CaixaID.Scan(c) != nil {
		return FiltroDaCaixa{}, errFiltroInvalido
	}
	return f, nil
}

func consultaBool(r *http.Request, nome string) (bool, error) {
	v := r.URL.Query().Get(nome)
	if v == "" {
		return false, nil
	}
	ligado, err := strconv.ParseBool(v)
	if err != nil {
		return false, errFiltroInvalido
	}
	return ligado, nil
}
