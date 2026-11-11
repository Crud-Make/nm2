package tarefa

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// Limites da consulta (spec 055-D, item 35; decisão 025).
const (
	porGrupoConsulta  = 50
	maxGruposConsulta = 500
	maxFilhasConsulta = 2000
)

// GrupoConsulta é um grupo da resposta, com o total de todas as páginas.
type GrupoConsulta struct {
	Chave           string           `json:"chave"`
	Rotulo          string           `json:"rotulo"`
	Cor             string           `json:"cor,omitempty"`
	LimiteAndamento *int32           `json:"limiteAndamento,omitempty"`
	Total           int64            `json:"total"`
	Tarefas         []ItemDaConsulta `json:"tarefas"`
}

// ResultadoConsulta é a resposta do POST consulta-tarefas.
type ResultadoConsulta struct {
	Grupos []GrupoConsulta `json:"grupos"`
	Total  int64           `json:"total"`
}

// PedidoConsulta é o corpo do POST consulta-tarefas; Grupo nil = a primeira página de todos os grupos.
type PedidoConsulta struct {
	Dono   DonoVisualizacao   `json:"dono"`
	Config ConfigVisualizacao `json:"config"`
	Grupo  *string            `json:"grupo,omitempty"`
	Pagina int                `json:"pagina,omitempty"`
	// 055-D2: com Periodo, um grupo só (o agrupamento e o grupo são ignorados), até 500 tarefas.
	Periodo         *PeriodoConsulta `json:"periodo,omitempty"`
	ComDependencias bool             `json:"comDependencias,omitempty"`
	periodo         *periodoDatas
}

// ConsultarTarefasClickNM filtra, agrupa e ordena as tarefas do nó pela config, numa transação de leitura com
// statement_timeout de 5 s; o tenant e o espaço privado são a base fixa da consulta, fora da config.
func ConsultarTarefasClickNM(ctx context.Context, b Transacional, quem sessao.Identidade, p PedidoConsulta) (ResultadoConsulta, error) {
	n, err := donoDaConsulta(p.Dono)
	if err != nil {
		return ResultadoConsulta{}, err
	}
	if p.periodo, err = lerPeriodo(p.Periodo); err != nil {
		return ResultadoConsulta{}, err
	}
	if p.periodo != nil {
		p.Grupo, p.Pagina = nil, 1
	}
	var res ResultadoConsulta
	err = pgx.BeginFunc(ctx, b, func(tx pgx.Tx) error {
		if err := prepararLeitura(ctx, tx); err != nil {
			return err
		}
		q := db.New(tx)
		if n.tipo != donoEscritorio {
			if _, err := carregarNo(ctx, q, quem, n.tipo, n.id); err != nil {
				return err
			}
		}
		cfg, err := validarConfig(ctx, q, quem, p.Dono, p.Config)
		if err != nil {
			return err
		}
		if p.periodo != nil {
			cfg.AgruparPor = nil
		}
		res, err = consultar(ctx, tx, quem, n, cfg, p)
		return err
	})
	return res, err
}

// prepararLeitura deixa a transação da consulta só de leitura e com statement_timeout de 5 s (SET LOCAL: some no fim).
func prepararLeitura(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, "SET TRANSACTION READ ONLY"); err != nil {
		return fmt.Errorf("transação de leitura: %w", err)
	}
	if _, err := tx.Exec(ctx, "SET LOCAL statement_timeout = '5s'"); err != nil {
		return fmt.Errorf("tempo da consulta: %w", err)
	}
	return nil
}

// donoDaConsulta confere o dono: o id é obrigatório fora do escritório e proibido nele (422).
func donoDaConsulta(d DonoVisualizacao) (noConsulta, error) {
	n := noConsulta{tipo: d.Tipo}
	switch d.Tipo {
	case donoEscritorio:
		if d.ID != "" {
			return n, erroConfig("dono.id", "O escritório não leva id")
		}
		return n, nil
	case noEspaco, noPasta, noLista:
		if n.id.Scan(d.ID) != nil {
			return n, erroConfig("dono.id", "Dono sem id")
		}
		return n, nil
	}
	return n, erroConfig("dono.tipo", "Dono inválido")
}

// sqlConsulta é o SQL montado: o total (só o WHERE) e a página dos grupos, cada um com os parâmetros dele.
type sqlConsulta struct {
	total, pagina         string
	argsTotal, argsPagina []any
	opcoes                []OpcaoCampo
}

func montarConsulta(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, n noConsulta, cfg ConfigVisualizacao, p PedidoConsulta) (sqlConsulta, error) {
	m := novoMontador(quem)
	onde, err := m.onde(cfg, n)
	if err != nil {
		return sqlConsulta{}, err
	}
	janela := m.janela
	if p.periodo != nil {
		onde += m.periodo(p.periodo)
		janela = func(*string, int) string { return "n <= " + strconv.Itoa(maxPeriodoConsulta) }
	}
	s := sqlConsulta{total: "SELECT count(*) FROM tarefas t WHERE " + onde, argsTotal: slices.Clone(m.args)}
	ordem, err := m.ordenacao(cfg.OrdenarPor)
	if err != nil {
		return s, err
	}
	if s.opcoes, err = opcoesDoAgrupamento(ctx, tx, quem.TenantID, cfg.AgruparPor); err != nil {
		return s, err
	}
	chaves, err := m.chaves(cfg.AgruparPor, idsDasOpcoes(s.opcoes))
	if err != nil {
		return s, err
	}
	s.pagina = consultaPagina(onde, ordem, chaves, janela(p.Grupo, p.Pagina))
	s.argsPagina = m.args
	return s, nil
}

// consultar roda o total e a página, junta as subtarefas no modo expandidas, completa as tarefas e monta os grupos.
func consultar(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, n noConsulta, cfg ConfigVisualizacao, p PedidoConsulta) (ResultadoConsulta, error) {
	res := ResultadoConsulta{Grupos: []GrupoConsulta{}}
	s, err := montarConsulta(ctx, tx, quem, n, cfg, p)
	if err != nil {
		return res, err
	}
	if err := tx.QueryRow(ctx, s.total, s.argsTotal...).Scan(&res.Total); err != nil {
		return res, fmt.Errorf("total da consulta: %w", err)
	}
	linhas, err := lerLinhas(ctx, tx, s.pagina, s.argsPagina)
	if err == nil && cfg.Subtarefas == "expandidas" {
		linhas, err = comFilhas(ctx, tx, quem, cfg.IncluirFechadas, linhas)
	}
	if err != nil {
		return res, err
	}
	ts := make([]ItemDaConsulta, len(linhas))
	for i, l := range linhas {
		ts[i] = l.tarefa
	}
	pg := novaPagina(ts)
	if err := pg.completar(ctx, tx, quem, camposPedidos(cfg)); err != nil {
		return res, err
	}
	if p.ComDependencias {
		if err := pg.bloqueios(ctx, tx, quem); err != nil {
			return res, err
		}
	}
	esperados, err := gruposEsperados(ctx, tx, quem, n, cfg, s.opcoes)
	res.Grupos = montarGrupos(linhas, pg.ts, esperados, p.Grupo)
	return res, err
}

// comFilhas põe as subtarefas diretas logo depois de cada pai, no mesmo grupo (não contam no total).
func comFilhas(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, fechadas bool, linhas []linhaConsulta) ([]linhaConsulta, error) {
	if len(linhas) == 0 {
		return linhas, nil
	}
	pais := make([]pgtype.UUID, 0, len(linhas))
	for _, l := range linhas {
		pais = append(pais, mustUUID(l.tarefa.ID))
	}
	m := novoMontador(quem)
	filhas, err := lerFilhas(ctx, tx, m.consultaFilhas(fechadas, pais), m.args)
	if err != nil {
		return nil, err
	}
	porPai := map[string][]ItemDaConsulta{}
	for _, f := range filhas {
		porPai[f.TarefaPaiID] = append(porPai[f.TarefaPaiID], f)
	}
	out := make([]linhaConsulta, 0, len(linhas)+len(filhas))
	for _, l := range linhas {
		out = append(out, l)
		for _, f := range porPai[l.tarefa.ID] {
			out = append(out, linhaConsulta{tarefa: f, grupo: l.grupo})
		}
	}
	return out, nil
}
