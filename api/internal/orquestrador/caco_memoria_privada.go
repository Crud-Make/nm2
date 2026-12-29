package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Tarefa de espaço privado (055-A1) na memória do Caco: na escrita, o que veio dela não vira memória do escritório; na
// leitura, a memória que cita o título some para quem não vê a tarefa, também a que já estava gravada.

const (
	falasDaMemoria = 4 // a troca que o modelo da memória lê
	// falasDaOrigem é até onde se procura a ferramenta que leu tarefa: a troca e o histórico com que o Caco a respondeu.
	falasDaOrigem    = falasDaMemoria + falasDoHistorico
	paginaDeMemorias = 200
)

// errMemoriaPrivada é a edição que poria na memória do escritório um texto que cita tarefa de espaço privado.
var errMemoriaPrivada = errors.New("texto cita tarefa de espaço privado")

// tituloMemoriaPrivada não confirma que a tarefa existe.
const tituloMemoriaPrivada = "Este texto não pode ficar na memória do escritório: pode citar tarefa de acesso restrito"

// ferramentasSemTarefa são as que com certeza não leem tarefa do ClickNM. A que não está aqui conta como se lesse: a
// ferramenta nova nasce do lado seguro.
var ferramentasSemTarefa = map[string]bool{
	"consultar_recebimentos": true, "ler_consumo_da_ia": true, "listar_notas_do_mes": true,
	"buscar_lei": true, "ler_artigo": true, "buscar_no_texto_da_lei": true,
	"buscar_jurisprudencia": true, "buscar_sumulas": true, "buscar_repercussao_geral": true, "buscar_informativos": true,
	"listar_etapas_funil": true, "listar_leads_da_etapa": true, "ver_lead": true, "propor_mover_etapa": true,
	"buscar_contato": true, "listar_conversas": true, "ver_conversa": true, "listar_automacoes": true,
	"propor_automacao": true, "propor_etiqueta": true, "propor_mensagem_ao_cliente": true, "propor_nota": true,
	"listar_reunioes_do_periodo": true, "ler_horarios_livres": true, "propor_marcar_reuniao": true, "propor_desmarcar_reuniao": true,
	"buscar_processos": true, "ver_processo": true, "ler_prazos_em_aberto": true, "listar_processos_parados": true,
	"propor_concluir_prazo": true, "fazer_calculo": true, "listar_calculos": true, "listar_tipos_de_calculo": true, "ver_calculo": true,
	"buscar_pasta": true, "criar_pasta": true, "propor_ajuste_do_manual": true, "estado_drive": true, ferramentaDaInternet: true,
}

// trocaLeuTarefa diz se a conversa até a mensagem dada pode ter trazido dado de tarefa: alguma ferramenta fora da lista
// segura ou fala sem pedido registrado (voz ao vivo), de que não se sabe o que o Caco leu.
func trocaLeuTarefa(ctx context.Context, q *db.Queries, tenant, conversa, ate pgtype.UUID) (bool, error) {
	ps, err := q.PedidosDaTroca(ctx, db.PedidosDaTrocaParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: falasDaOrigem})
	if err != nil {
		return false, fmt.Errorf("ferramentas da troca: %w", err)
	}
	return slices.ContainsFunc(ps, func(p db.PedidosDaTrocaRow) bool {
		return !p.TemPedido || slices.ContainsFunc(p.Ferramentas, func(f string) bool { return !ferramentasSemTarefa[f] })
	}), nil
}

// falasParaMemoria é a troca que a memória lê. Se ela leu a internet, sem as falas do Caco, também a de depois que repete a
// resposta: o que veio de página não vira memória (spec 107, item 12). O que a pessoa disse continua valendo.
func falasParaMemoria(ctx context.Context, b db.DBTX, tenant, conversa, ate pgtype.UUID) ([]chat.Fala, error) {
	falas, err := chat.Historico(ctx, b, tenant, conversa, ate, falasDaMemoria)
	if err != nil {
		return nil, fmt.Errorf("histórico para a memória: %w", err)
	}
	ps, err := db.New(b).PedidosDaTroca(ctx, db.PedidosDaTrocaParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: falasDaOrigem})
	if err != nil {
		return nil, fmt.Errorf("pesquisas da troca: %w", err)
	}
	if slices.ContainsFunc(ps, func(p db.PedidosDaTrocaRow) bool { return slices.Contains(p.Ferramentas, ferramentaDaInternet) }) {
		falas = slices.DeleteFunc(falas, func(f chat.Fala) bool { return f.DoAgente })
	}
	return falas, nil
}

// origemPrivada diz se o texto não pode virar memória do escritório: cita título de tarefa privada ou sai de troca que
// leu tarefa.
func origemPrivada(ctx context.Context, b db.DBTX, tenant, conversa, ate pgtype.UUID, textos ...string) (bool, error) {
	leu, err := trocaLeuTarefa(ctx, db.New(b), tenant, conversa, ate)
	if leu || err != nil {
		return leu, err
	}
	return citaPrivada(ctx, b, tenant, textos...)
}

func citaPrivada(ctx context.Context, b db.DBTX, tenant pgtype.UUID, textos ...string) (bool, error) {
	privados, err := tarefa.TitulosPrivadosDo(ctx, b, tenant)
	if err != nil {
		return false, fmt.Errorf("conferir memória do escritório: %w", err)
	}
	return privados.Citado(textos...), nil
}

// conferirOperacoes tira a operação sobre memória que o modelo não viu e troca pela memória pessoal a que levaria ao
// escritório o que veio de tarefa privada: lembrar perde o escritorio e atualizar a do escritório vira uma nova, da
// pessoa, sem tocar na de todos.
func (n *Interno) conferirOperacoes(ctx context.Context, tenant, conversa, ate pgtype.UUID, lembradas []memoriaLida, ops []operacaoDeMemoria) ([]operacaoDeMemoria, error) {
	doEscritorio := map[string]bool{}
	for _, m := range lembradas {
		doEscritorio[m.ID] = m.DoEscritorio
	}
	var out []operacaoDeMemoria
	for _, o := range ops {
		if _, viu := doEscritorio[o.ID]; o.Acao != "lembrar" && !viu {
			continue
		}
		paraTodos := o.Acao == "lembrar" && o.Escritorio || o.Acao == "atualizar" && doEscritorio[o.ID]
		if paraTodos {
			privada, err := origemPrivada(ctx, n.pool, tenant, conversa, ate, o.Texto)
			if err != nil {
				return nil, err
			}
			if privada {
				o = operacaoDeMemoria{Acao: "lembrar", Tipo: o.Tipo, Texto: o.Texto}
			}
		}
		out = append(out, o)
	}
	return out, nil
}

// soVisiveis lê as memórias em páginas e deixa de fora as que citam tarefa privada que o leitor não vê, até encher o
// limite. ler recebe o tamanho da página e quantas pular.
func soVisiveis[M any](ctx context.Context, b db.DBTX, leitor sessao.Identidade, limite int, ler func(pagina, pular int32) ([]M, error), texto func(M) string) ([]M, error) {
	var out []M
	var ocultos *tarefa.TitulosPrivados
	for pular := int32(0); ; pular += paginaDeMemorias {
		ms, err := ler(paginaDeMemorias, pular)
		if err != nil {
			return nil, err
		}
		if len(ms) > 0 && ocultos == nil {
			if ocultos, err = tarefa.TitulosOcultosDe(ctx, b, leitor); err != nil {
				return nil, fmt.Errorf("conferir memórias: %w", err)
			}
		}
		for _, m := range ms {
			if len(out) == limite {
				return out, nil
			}
			if !ocultos.Citado(texto(m)) {
				out = append(out, m)
			}
		}
		if len(ms) < paginaDeMemorias {
			return out, nil
		}
	}
}

// memoriasDoContexto são as memórias do leitor e do escritório que ele vê, as do cliente citado primeiro.
func memoriasDoContexto(ctx context.Context, b db.DBTX, leitor sessao.Identidade, cliente pgtype.UUID, limite int) ([]db.CacoMemoria, error) {
	q := db.New(b)
	return soVisiveis(ctx, b, leitor, limite, func(pagina, pular int32) ([]db.CacoMemoria, error) {
		return q.ListarCacoMemoriasContexto(ctx, db.ListarCacoMemoriasContextoParams{TenantID: leitor.TenantID,
			UsuarioID: leitor.UsuarioID, ClienteID: cliente, Limite: pagina, Pular: pular})
	}, func(m db.CacoMemoria) string { return m.Texto })
}
