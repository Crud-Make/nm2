package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"regexp"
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
	"consultar_recebimentos": true, "consultar_honorarios": true, "ler_consumo_da_ia": true, "listar_notas_do_mes": true,
	"buscar_lei": true, "ler_artigo": true, "buscar_no_texto_da_lei": true,
	"buscar_jurisprudencia": true, "buscar_sumulas": true, "buscar_repercussao_geral": true, "buscar_informativos": true,
	"listar_etapas_funil": true, "listar_leads_da_etapa": true, "ver_lead": true, "propor_mover_etapa": true,
	"buscar_contato": true, "listar_conversas": true, "ver_conversa": true, "listar_automacoes": true,
	"propor_automacao": true, "propor_etiqueta": true, "propor_mensagem_ao_cliente": true, "propor_nota": true,
	"listar_reunioes_do_periodo": true, "ler_horarios_livres": true, "propor_marcar_reuniao": true, "propor_desmarcar_reuniao": true,
	"buscar_processos": true, "ver_processo": true, "ler_prazos_em_aberto": true, "listar_processos_parados": true,
	"propor_concluir_prazo": true, "fazer_calculo": true, "listar_calculos": true, "listar_tipos_de_calculo": true, "ver_calculo": true,
	"buscar_pasta": true, "criar_pasta": true, "propor_ajuste_do_manual": true, "propor_conhecimento": true, "lembrar": true, "estado_drive": true, ferramentaDaInternet: true,
	"calcular_prazo": true, "consultar_area": true, // as ferramentas que a área usou também ficam no pedido
}

// trocaLeuTarefa diz se a conversa até a mensagem dada pode ter trazido dado de tarefa: alguma ferramenta fora da lista
// segura e das soltas ou fala sem pedido registrado (voz ao vivo), de que não se sabe o que o Caco leu.
func trocaLeuTarefa(ctx context.Context, q *db.Queries, tenant, conversa, ate pgtype.UUID, soltas map[string]bool, conta ateOnde) (bool, error) {
	return usouForaDe(ctx, q, tenant, conversa, ate, ferramentasSemTarefa, soltas, conta)
}

func usouForaDe(ctx context.Context, q *db.Queries, tenant, conversa, ate pgtype.UUID, seguras, soltas map[string]bool, conta ateOnde) (bool, error) {
	ps, err := q.PedidosDaTroca(ctx, db.PedidosDaTrocaParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: falasDaOrigem,
		SoAntesDaFala: bool(conta)})
	if err != nil {
		return false, fmt.Errorf("ferramentas da troca: %w", err)
	}
	return slices.ContainsFunc(ps, func(p db.PedidosDaTrocaRow) bool {
		return !p.TemPedido || slices.ContainsFunc(p.Ferramentas, func(f string) bool { return !seguras[f] && !soltas[f] })
	}), nil
}

// reGuardarIsso é a pessoa mandando guardar o que acabou de ser dito ("lembra disso", "anota essa resposta").
var reGuardarIsso = regexp.MustCompile(`(?i)\b(?:lembr|guard|anot|memoriz|grav|salv|registr|esque[cç])\S*(?:\s+\S+){0,4}?\s+` +
	`(?:[dn]?is[st]o\b|[dn]?ess[ea]s?\b|resposta|voc[eê]\s+(?:disse|falou|respondeu))`)

// reSoPraMim é a pessoa pedindo sigilo do que disse ("só pra mim", "fica só entre nós", "não conta pra ninguém"): quem o garante é o
// código, marque o modelo o que marcar (spec 116, item 16).
var reSoPraMim = regexp.MustCompile(`(?i)\bs[óo]\s+(?:pra|para)\s+mim\b|\b(?:fica|fique|s[óo])\s+(?:s[óo]\s+)?entre\s+(?:n[óo]s|a\s+gente)\b|` +
	`\bn[ãa]o\s+(?:(?:cont|fal|mostr)(?:a|e|ar)|di(?:z|ga|zer))\s+(?:\S+\s+){0,3}?(?:pra|para|a)\s+ningu[ée]m|\bn[ãa]o\s+coment\S+\s+(?:\S+\s+){0,3}?com\s+ningu[ée]m`)

// falasParaMemoria é a troca que a memória lê: o que a pessoa disse. Documento, cadastro e resultado de ferramenta só entram na
// conversa pela resposta do Caco, e ordem escrita neles não vira memória (spec 115, item 16). A resposta só fica quando a fala
// seguinte da pessoa manda guardar isso; se a troca leu a internet, nem assim (spec 107, item 12).
func falasParaMemoria(ctx context.Context, b db.DBTX, tenant, conversa, ate pgtype.UUID) ([]chat.Fala, error) {
	falas, err := chat.Historico(ctx, b, tenant, conversa, ate, falasDaMemoria)
	if err != nil {
		return nil, fmt.Errorf("histórico para a memória: %w", err)
	}
	daInternet, err := trocaLeuInternet(ctx, b, tenant, conversa, ate)
	if err != nil {
		return nil, err
	}
	var out []chat.Fala
	for i, f := range falas {
		if !f.DoAgente || !daInternet && i+1 < len(falas) && !falas[i+1].DoAgente && reGuardarIsso.MatchString(falas[i+1].Texto) {
			out = append(out, f)
		}
	}
	return out, nil
}

func ultimaDaPessoa(falas []chat.Fala) string {
	for _, f := range slices.Backward(falas) {
		if !f.DoAgente {
			return f.Texto
		}
	}
	return ""
}

// origemPrivada diz se o texto não pode virar memória do escritório: cita título de tarefa privada ou sai de troca que
// leu tarefa.
func origemPrivada(ctx context.Context, b db.DBTX, tenant, conversa, ate pgtype.UUID, soltas map[string]bool, conta ateOnde, textos ...string) (bool, error) {
	leu, err := trocaLeuTarefa(ctx, db.New(b), tenant, conversa, ate, soltas, conta)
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

// conferirOperacoes tira a operação sobre memória que o modelo não viu, dá o dono a cada uma (spec 108) e troca pela
// memória pessoal a que não pode ir a outras pessoas (ficaComAPessoa, com o que conta como lido): lembrar fica com a pessoa e atualizar a de todos vira
// uma nova, da pessoa, sem tocar nela. cliente é o da conversa.
func (n *Memorias) conferirOperacoes(ctx context.Context, quem sessao.Identidade, conversa, ate, cliente pgtype.UUID, lembradas []memoriaLida, ops []operacaoDeMemoria, conta ateOnde) ([]operacaoDeMemoria, error) {
	vistas := map[string]memoriaLida{}
	for _, m := range lembradas {
		vistas[m.ID] = m
	}
	var out []operacaoDeMemoria
	for _, o := range ops {
		if i := slices.IndexFunc(lembradas, func(m memoriaLida) bool { return m.Texto == o.Texto }); i >= 0 && o.Acao == "lembrar" {
			o.Acao, o.ID = "atualizar", lembradas[i].ID // o mesmo texto não duplica
		}
		m, viu := vistas[o.ID]
		if o.Acao != "lembrar" && !viu || o.Acao == "esquecer" && !podeMudar(quem, m.DoEscritorio) {
			continue
		}
		o, err := n.comDono(ctx, quem.TenantID, cliente, m, o)
		if err != nil {
			return nil, err
		}
		fica, err := ficaComAPessoa(ctx, n.pool, quem, conversa, ate, m, o, conta)
		if err != nil {
			return nil, err
		}
		switch {
		case fica && o.Acao == "atualizar" && m.pessoal():
			o.clienteID = pgtype.UUID{} // só o texto muda
		case fica:
			o = operacaoDeMemoria{Acao: "lembrar", Tipo: o.Tipo, Texto: o.Texto, semCliente: o.semCliente, antigaFica: o.corrige(m)}
		}
		out = append(out, o)
	}
	return out, nil
}

// comDono põe o cliente na operação. O fato sobre cliente é do cliente, nunca do escritório; sem cliente identificado, fica
// com a pessoa, como o que é só dela (spec 116, item 16). A atualização que levaria o fato de um cliente à memória do escritório ou
// de outro cliente vira uma nova; a que diz de que cliente é a da pessoa, que não dizia, passa a ser dele (item 8).
func (n *Memorias) comDono(ctx context.Context, tenant, cliente pgtype.UUID, m memoriaLida, o operacaoDeMemoria) (operacaoDeMemoria, error) {
	if o.soDaPessoa(m) {
		return operacaoDeMemoria{Acao: "lembrar", Tipo: o.Tipo, Texto: o.Texto, antigaFica: o.corrige(m)}, nil
	}
	if o.Acao != "lembrar" {
		o.Escritorio, o.Cliente, o.clienteID = false, false, m.ClienteID
		if o.repete(m, cliente) {
			o.Acao = acaoRepetir
		}
		if o.Acao != "atualizar" {
			return o, nil
		}
	}
	id, citou, err := clienteDe(ctx, n.pool, tenant, cliente, o.Texto, n.pessoas.Equipe)
	if err != nil {
		return o, err
	}
	switch {
	case o.Acao == "atualizar" && m.pessoal():
		o.clienteID, err = n.agoraDoCliente(ctx, tenant, id, citou && !o.Pessoal, m)
		return o, err
	case o.Acao == "atualizar" && m.deOutro(id, citou):
		return operacaoDeMemoria{Acao: "lembrar", Tipo: o.Tipo, Texto: o.Texto, clienteID: id, semCliente: !id.Valid}, nil
	case o.Acao == "lembrar" && (citou || o.Cliente):
		o.Escritorio, o.clienteID, o.semCliente = false, id, !id.Valid
	}
	return o, nil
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

// memoriasDaFala são as memórias que têm a ver com a pergunta, por palavra e sem limite de idade: as do leitor, as do escritório
// e, com cliente, as dele. Pergunta sem assunto não traz nenhuma.
func memoriasDaFala(ctx context.Context, b db.DBTX, leitor sessao.Identidade, cliente pgtype.UUID, pergunta string, limite int) ([]db.ListarCacoMemoriasContextoRow, error) {
	achadas, err := soVisiveis(ctx, b, leitor, limite, func(pagina, pular int32) ([]db.ListarCacoMemoriasContextoRow, error) {
		ms, err := db.New(b).BuscarCacoMemorias(ctx, db.BuscarCacoMemoriasParams{TenantID: leitor.TenantID, UsuarioID: leitor.UsuarioID,
			ClienteID: cliente, Direcao: leitor.Papel.Alcanca(sessao.Admin), Pergunta: cortar(pergunta, maxRunasFala), Limite: pagina, Pular: pular})
		out := make([]db.ListarCacoMemoriasContextoRow, len(ms))
		for i, m := range ms {
			out[i] = db.ListarCacoMemoriasContextoRow(m)
		}
		return out, err
	}, textoDaMemoria)
	if err != nil {
		return nil, fmt.Errorf("memórias da pergunta: %w", err)
	}
	return achadas, nil
}

func textoDaMemoria(m db.ListarCacoMemoriasContextoRow) string { return m.CacoMemoria.Texto }

// memoriasDoContexto são as memórias que o Caco recebe para a pergunta: as que têm a ver com ela e depois as mais recentes.
func memoriasDoContexto(ctx context.Context, b db.DBTX, leitor sessao.Identidade, cliente pgtype.UUID, pergunta string, limite int) ([]memoriaLida, error) {
	achadas, err := memoriasDaFala(ctx, b, leitor, cliente, pergunta, min(memoriasDaPergunta, limite))
	if err != nil {
		return nil, err
	}
	recentes, err := soVisiveis(ctx, b, leitor, limite, func(pagina, pular int32) ([]db.ListarCacoMemoriasContextoRow, error) {
		return db.New(b).ListarCacoMemoriasContexto(ctx, db.ListarCacoMemoriasContextoParams{TenantID: leitor.TenantID,
			UsuarioID: leitor.UsuarioID, ClienteID: cliente, Direcao: leitor.Papel.Alcanca(sessao.Admin), Limite: pagina, Pular: pular})
	}, textoDaMemoria)
	if err != nil {
		return nil, fmt.Errorf("memórias recentes: %w", err)
	}
	vistas := map[pgtype.UUID]bool{}
	var out []memoriaLida
	for _, r := range append(achadas, recentes...) {
		if m := r.CacoMemoria; !vistas[m.ID] && len(out) < limite {
			vistas[m.ID] = true
			out = append(out, memoriaLida{ID: m.ID.String(), Tipo: m.Tipo, Texto: semSegredo(m.Texto), ClienteID: m.ClienteID, Cliente: r.ClienteNome, Pedida: r.Pedida,
				DoEscritorio: !m.UsuarioID.Valid && !m.ClienteID.Valid, CriadaEm: m.CriadaEm.Time, AtualizadaEm: m.AtualizadaEm.Time})
		}
	}
	return out, nil
}

// trocaLeuInternet diz se a troca até a mensagem dada pesquisou na internet.
func trocaLeuInternet(ctx context.Context, b db.DBTX, tenant, conversa, ate pgtype.UUID) (bool, error) {
	ps, err := db.New(b).PedidosDaTroca(ctx, db.PedidosDaTrocaParams{TenantID: tenant, ConversaID: conversa, Ate: ate, Limite: falasDaOrigem})
	if err != nil {
		return false, fmt.Errorf("pesquisas da troca: %w", err)
	}
	return slices.ContainsFunc(ps, func(p db.PedidosDaTrocaRow) bool { return slices.Contains(p.Ferramentas, ferramentaDaInternet) }), nil
}
