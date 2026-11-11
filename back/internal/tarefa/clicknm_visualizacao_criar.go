package tarefa

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// NovaVisualizacao é o corpo do POST /v1/clicknm/visualizacoes.
type NovaVisualizacao struct {
	Tipo          string              `json:"tipo"`
	Nome          string              `json:"nome"`
	Dono          *DonoVisualizacao   `json:"dono"`
	Config        *ConfigVisualizacao `json:"config"`
	Privada       bool                `json:"privada"`
	Protegida     bool                `json:"protegida"`
	Fixada        bool                `json:"fixada"`
	Padrao        bool                `json:"padrao"`
	SalvarSozinho bool                `json:"salvarSozinho"`
}

func nomeVisualizacao(nome string) (string, bool) {
	n := strings.TrimSpace(nome)
	return n, n != "" && utf8.RuneCountInString(n) <= 60 && !temNUL(n)
}

// CriarVisualizacao cria a visualização no nó; padrão tira a anterior na mesma transação e a mesma Idempotency-Key
// devolve a já criada.
func CriarVisualizacao(ctx context.Context, b Transacional, d Donos, quem sessao.Identidade, n NovaVisualizacao, chave pgtype.UUID) (Visualizacao, error) {
	nome, ok := nomeVisualizacao(n.Nome)
	if !ok || !tiposVisualizacao[n.Tipo] || n.Dono == nil {
		return Visualizacao{}, ErrPedidoInvalido
	}
	if n.Privada && n.Padrao {
		return Visualizacao{}, regra422(tituloPrivadaPadrao)
	}
	n.Nome = nome
	var v db.Visualizaco
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		v, err = criarVisualizacao(ctx, db.New(tx), quem, n, chave)
		return err
	})
	if err != nil {
		return Visualizacao{}, err
	}
	return umaVisualizacao(ctx, d, quem, v)
}

func criarVisualizacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, n NovaVisualizacao, chave pgtype.UUID) (db.Visualizaco, error) {
	if err := travarArvore(ctx, q, quem.TenantID); err != nil {
		return db.Visualizaco{}, err
	}
	dono, err := resolverDono(ctx, q, quem, *n.Dono)
	if err != nil {
		return db.Visualizaco{}, err
	}
	// o nó que ganha visualização antes da primeira leitura também nasce com as de fábrica
	if err := semearVisualizacoes(ctx, q, quem, dono); err != nil {
		return db.Visualizaco{}, err
	}
	p, err := paramsDaNova(ctx, q, quem, dono, n)
	if err != nil {
		return db.Visualizaco{}, err
	}
	p.Chave = chave
	v, err := q.CriarVisualizacao(ctx, p)
	if semLinha(err) {
		return jaCriada(ctx, q, quem, chave)
	}
	if err != nil {
		return v, fmt.Errorf("criar visualização: %w", err)
	}
	if n.Padrao {
		return trocarPadrao(ctx, q, quem, v.ID, true)
	}
	return v, nil
}

func paramsDaNova(ctx context.Context, q *db.Queries, quem sessao.Identidade, dono donoVis, n NovaVisualizacao) (db.CriarVisualizacaoParams, error) {
	var cfg ConfigVisualizacao
	if n.Config != nil {
		cfg = *n.Config
	}
	if n.Tipo == tipoPainel && len(cfg.Cards) == 0 {
		cfg.Cards = ModeloSimplesPainel()
	}
	config, err := configGravavel(ctx, q, quem, dono.DonoVisualizacao, cfg)
	if err != nil {
		return db.CriarVisualizacaoParams{}, err
	}
	ultima, err := q.UltimaOrdemVisualizacao(ctx, db.UltimaOrdemVisualizacaoParams{TenantID: quem.TenantID,
		EspacoID: dono.espaco, PastaID: dono.pasta, ListaID: dono.lista})
	if err != nil {
		return db.CriarVisualizacaoParams{}, fmt.Errorf("última ordem da visualização: %w", err)
	}
	ordem, err := ChaveEntre(ultima, "")
	if err != nil {
		return db.CriarVisualizacaoParams{}, fmt.Errorf("ordem da visualização: %w", err)
	}
	return db.CriarVisualizacaoParams{TenantID: quem.TenantID, Tipo: n.Tipo, Nome: n.Nome, EspacoID: dono.espaco,
		PastaID: dono.pasta, ListaID: dono.lista, Config: config, Privada: n.Privada, Protegida: n.Protegida,
		Fixada: n.Fixada, SalvarSozinho: n.SalvarSozinho, CriadaPor: quem.UsuarioID,
		Ordem: pgtype.Text{String: ordem, Valid: true}}, nil
}

// jaCriada devolve a criada antes com a mesma chave, pela regra de quem vê (a privada de outra pessoa é 404).
func jaCriada(ctx context.Context, q *db.Queries, quem sessao.Identidade, chave pgtype.UUID) (db.Visualizaco, error) {
	v, err := q.VisualizacaoPorChave(ctx, db.VisualizacaoPorChaveParams{TenantID: quem.TenantID, Chave: chave})
	if err != nil {
		return v, fmt.Errorf("visualização por chave: %w", err)
	}
	return buscarVisualizacao(ctx, q, quem, v.ID)
}
