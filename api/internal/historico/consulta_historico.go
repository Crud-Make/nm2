package historico

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// leitura é o que a transação só de leitura entrega: a fotografia, a versão das permissões e as queries.
type leitura struct {
	q      *db.Queries
	foto   db.FotografiaHistorica
	versao int64
	esc    escopo
}

// naFotografia roda a consulta numa transação REPEATABLE READ só de leitura (cenário 22): a fotografia indicada
// (validada, do tenant) ou a de referência; sem fotografia validada é ErrNaoEncontrado.
func (m *Modulo) naFotografia(ctx context.Context, tenant, foto pgtype.UUID, esc escopo, f func(leitura) error) error {
	tx, err := m.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return fmt.Errorf("abrir leitura: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // depois do Commit não faz nada
	q := db.New(tx)
	var fh db.FotografiaHistorica
	if foto.Valid {
		fh, err = q.LerFotografia(ctx, db.LerFotografiaParams{TenantID: tenant, ID: foto})
	} else {
		fh, err = q.FotografiaReferencia(ctx, db.FotografiaReferenciaParams{TenantID: tenant, Fonte: "clickup", Entidade: "tarefa"})
	}
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && fh.Estado != "validada") {
		return ErrNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("ler fotografia: %w", err)
	}
	versao, err := q.LerVersaoPermissoes(ctx, tenant)
	if err != nil {
		return fmt.Errorf("ler versão das permissões: %w", err)
	}
	esc.versao = versao
	if err := f(leitura{q: q, foto: fh, versao: versao, esc: esc}); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("fechar leitura: %w", err)
	}
	return nil
}

// resolverNoBanco resolve os nomes pedidos contra os valores que a pessoa vê nesta fotografia.
func (l leitura) resolverNoBanco(ctx context.Context, f Filtros) (filtroResolvido, error) {
	linhas, err := l.q.ValoresDosFiltrosHistoricos(ctx, db.ValoresDosFiltrosHistoricosParams{TenantID: l.foto.TenantID,
		FotografiaID: l.foto.ID, EhAdmin: l.esc.admin, EspacosVisiveis: naoNulos(l.esc.espacos),
		AreasUsuario: naoNulos(l.esc.areas), ClientesTravados: naoNulos(l.esc.travados), ClientesValidos: naoNulos(l.esc.validos)})
	if err != nil {
		return filtroResolvido{}, fmt.Errorf("valores dos filtros: %w", err)
	}
	return resolver(f, permitidosDoBanco(linhas))
}

// nomesDoBanco liga a dimensão da query ao nome do filtro no contrato.
var nomesDoBanco = map[string]string{"espaco": "espacos", "pasta": "pastas", "lista": "listas", "status": "status",
	"prioridade": "prioridades", "arquivada": "arquivada", "validacao_operacional": "validacaoOperacional",
	"responsavel": "responsaveis"}

func permitidosDoBanco(linhas []db.ValoresDosFiltrosHistoricosRow) map[string][]string {
	p := map[string][]string{}
	for _, l := range linhas {
		if nome, ok := nomesDoBanco[l.Dimensao]; ok {
			p[nome] = append(p[nome], l.Valor)
		}
	}
	return p
}

// naoNulos: a query recebe array vazio, nunca NULL, nos parâmetros de escopo.
func naoNulos[T any](v []T) []T {
	if v == nil {
		return []T{}
	}
	return v
}

func instanteSQL(t *time.Time) pgtype.Timestamptz {
	if t == nil {
		return pgtype.Timestamptz{}
	}
	return pgtype.Timestamptz{Time: *t, Valid: true}
}

// contarHistorico conta, agrupa e confere IDs distintos contra linhas na mesma leitura.
func (m *Modulo) contarHistorico(ctx context.Context, quem sessao.Identidade, c Consulta, foto pgtype.UUID,
	esc escopo) (Contagem, error) {
	var saida Contagem
	err := m.naFotografia(ctx, quem.TenantID, foto, esc, func(l leitura) error {
		fr, err := l.resolverNoBanco(ctx, c.Filtros)
		if err != nil {
			return err
		}
		p := l.params(fr)
		conta, err := l.q.ContarRegistrosHistoricos(ctx, p)
		if err != nil {
			return fmt.Errorf("contar registros: %w", err)
		}
		if conta.Total != conta.Linhas {
			return errors.New("historico: contagem não confere com as linhas")
		}
		if saida.Avisos, err = l.avisos(ctx, p); err != nil {
			return err
		}
		if c.AgruparPor != "" {
			if saida.Grupos, err = l.grupos(ctx, p, c.AgruparPor, fr.pessoas); err != nil {
				return err
			}
			saida.MultiValor = c.AgruparPor == "responsavel"
		}
		norm := consultaNormalizada{Entidade: c.Entidade, Base: BaseHistorico, Fotografia: l.foto.ID.String(), Filtros: fr, AgruparPor: c.AgruparPor}
		saida.Total, saida.Base, saida.Fotografia, saida.FiltrosAplicados = int(conta.Total), BaseHistorico, resumo(l.foto, esc.admin), aplicados(fr)
		saida.Assinatura = assinar(l.foto.ID.String(), l.foto.Sha256, norm, esc.hash(quem.Papel), conta.Assinatura, saida.Total)
		return nil
	})
	return saida, err
}

// resumo: o sha256 do arquivo original inteiro fica só com o admin (Thiago, 20/12/2026: MD5 e SHA256 com acesso restrito);
// a data de validação vai a todos.
func resumo(f db.FotografiaHistorica, admin bool) *FotografiaDaConsulta {
	r := &FotografiaDaConsulta{ID: f.ID.String(), Estado: f.Estado, Referencia: f.Referencia}
	if admin {
		r.Sha256 = f.Sha256
	}
	if f.DriveArquivoID.Valid {
		r.DriveArquivoID = &f.DriveArquivoID.String
	}
	if f.ValidadaEm.Valid { // metadado de versão da base: vai a todo papel que consulta o histórico
		r.ValidadaEm = &f.ValidadaEm.Time
	}
	return r
}

// avisos: o aviso de pendência sai se algum valor de validação operacional do resultado contém "pendente".
func (l leitura) avisos(ctx context.Context, p db.ContarRegistrosHistoricosParams) ([]string, error) {
	grupos, err := l.q.AgruparRegistrosHistoricos(ctx, agruparParams(p, "validacao_operacional"))
	if err != nil {
		return nil, fmt.Errorf("validação operacional: %w", err)
	}
	for _, g := range grupos {
		if g.Tipo == "valor" && strings.Contains(normalizarFiltro(g.Chave), "pendente") {
			return []string{avisoPendente}, nil
		}
	}
	return []string{}, nil
}
