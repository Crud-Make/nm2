package minutas

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// Citacao é a citação da versão como sai na API (spec 056, item 23).
type Citacao struct {
	ID     string `json:"id"`
	Versao int32  `json:"versao"`
	Texto  string `json:"texto"`
	Tipo   string `json:"tipo,omitempty"`
	Norma  string `json:"norma,omitempty"`
	Numero string `json:"numero,omitempty"`
	Estado string `json:"estado"`
	Motivo string `json:"motivo,omitempty"`
}

// CitacoesDaVersao é a lista do painel: a versão e as citações dela.
type CitacoesDaVersao struct {
	Versao int32     `json:"versao"`
	Itens  []Citacao `json:"itens"`
}

// contextoDasCitacoes é o texto dos documentos do contexto, sem a tarja, onde a jurisprudência citada tem de estar.
func contextoDasCitacoes(c contextoGeracao) string {
	return c.anon.devolver(c.caso + "\n" + c.estrutura)
}

// gravarCitacoes grava as citações da versão na transação dela; a mesma citação repetida não duplica.
func gravarCitacoes(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, versao int32, cs []citacaoConferida) error {
	if len(cs) == 0 {
		return nil
	}
	p := db.InserirCitacoesParams{TenantID: tenant, MinutaID: minutaID, Versao: versao}
	for _, c := range cs {
		p.Textos, p.Tipos, p.Normas = append(p.Textos, c.texto), append(p.Tipos, c.tipo), append(p.Normas, c.norma)
		p.Numeros, p.Estados, p.Motivos = append(p.Numeros, c.numero), append(p.Estados, c.estado), append(p.Motivos, c.motivo)
	}
	if _, err := q.InserirCitacoes(ctx, p); err != nil {
		return fmt.Errorf("gravar citações: %w", err)
	}
	return nil
}

// ListarCitacoes devolve as citações da versão atual; de outro tenant ou sigilosa alheia dá ErrNaoEncontrada.
func (m *Modulo) ListarCitacoes(ctx context.Context, quem Quem, id pgtype.UUID) (CitacoesDaVersao, error) {
	mi, err := m.acharPara(ctx, quem, id)
	if err != nil {
		return CitacoesDaVersao{}, err
	}
	return citacoesDa(ctx, db.New(m.pool), mi.TenantID, mi.ID, mi.VersaoAtual)
}

func citacoesDa(ctx context.Context, q *db.Queries, tenant, minutaID pgtype.UUID, versao int32) (CitacoesDaVersao, error) {
	linhas, err := q.ListarCitacoesDaVersao(ctx, db.ListarCitacoesDaVersaoParams{TenantID: tenant, MinutaID: minutaID, Versao: versao})
	if err != nil {
		return CitacoesDaVersao{}, fmt.Errorf("listar citações: %w", err)
	}
	saida := CitacoesDaVersao{Versao: versao, Itens: make([]Citacao, 0, len(linhas))}
	for _, c := range linhas {
		saida.Itens = append(saida.Itens, Citacao{
			ID: c.ID.String(), Versao: c.Versao, Texto: c.Texto, Tipo: c.Tipo, Norma: c.Norma, Numero: c.Numero,
			Estado: c.Estado, Motivo: c.Motivo,
		})
	}
	return saida, nil
}

// ConferirCitacoes confere a versão atual contra o acervo e grava a marcação [CONFERIR] numa versão nova; versaoBase
// que não é a atual, minuta fora de pronta ou do chat dá ErrVersaoVelha (409).
func (m *Modulo) ConferirCitacoes(ctx context.Context, quem Quem, id pgtype.UUID, versaoBase int32) (CitacoesDaVersao, error) {
	mi, err := m.acharPara(ctx, quem, id)
	if err != nil {
		return CitacoesDaVersao{}, err
	}
	if mi.Modo == ModoChat || mi.Estado != EstadoPronta || mi.VersaoAtual != versaoBase {
		return CitacoesDaVersao{}, ErrVersaoVelha
	}
	doc, err := lerVersaoAtual(ctx, db.New(m.pool), mi)
	if err != nil {
		return CitacoesDaVersao{}, err
	}
	contexto, err := m.contextoParaConferir(ctx, mi)
	if err != nil {
		return CitacoesDaVersao{}, err
	}
	cs, err := conferirCitacoes(ctx, m.lerArtigos, doc, contexto) // fora da transação: lê o acervo
	if err != nil {
		return CitacoesDaVersao{}, err
	}
	var saida CitacoesDaVersao
	err = pgx.BeginFunc(ctx, m.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		numero, err := gravarVersaoAlterada(ctx, q, quem, mi, doc)
		if err != nil {
			return err
		}
		if err := gravarCitacoes(ctx, q, mi.TenantID, mi.ID, numero, cs); err != nil {
			return err
		}
		saida, err = citacoesDa(ctx, q, mi.TenantID, mi.ID, numero)
		return err
	})
	return saida, err
}

// contextoParaConferir monta o contexto da minuta para achar a jurisprudência; documento que sumiu não o derruba.
func (m *Modulo) contextoParaConferir(ctx context.Context, mi db.Minuta) (string, error) {
	c, err := m.montarContexto(ctx, mi)
	if _, ok := errors.AsType[motivoFalha](err); ok {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return contextoDasCitacoes(c), nil
}
