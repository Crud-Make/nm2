package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// A memória do escritório é da direção (spec 113, itens 8 a 10): só ela a escreve, edita e apaga, e o que ela leu de dado só
// dela não vai para todos.

// errSoADirecao é a mudança da memória do escritório por quem não é da direção.
var errSoADirecao = errors.New("memória do escritório só muda pela direção")

const tituloSoADirecao = "Só a direção edita ou apaga a memória do escritório"

func podeMudar(quem sessao.Identidade, doEscritorio bool) bool {
	return !doEscritorio || quem.Papel.Alcanca(sessao.Admin)
}

// ferramentasParaTodos são as que só leem o que a equipe inteira vê. A que não está aqui (financeiro, e-mail, consumo da IA,
// atendimento) conta como dado só da direção: a ferramenta nova nasce do lado seguro.
var ferramentasParaTodos = map[string]bool{
	"buscar_lei": true, "ler_artigo": true, "buscar_no_texto_da_lei": true,
	"buscar_jurisprudencia": true, "buscar_sumulas": true, "buscar_repercussao_geral": true, "buscar_informativos": true,
	"listar_etapas_funil": true, "listar_leads_da_etapa": true, "ver_lead": true, "propor_mover_etapa": true,
	"listar_reunioes_do_periodo": true, "ler_horarios_livres": true, "propor_marcar_reuniao": true, "propor_desmarcar_reuniao": true,
	"buscar_processos": true, "ver_processo": true, "ler_prazos_em_aberto": true, "listar_processos_parados": true,
	"propor_concluir_prazo": true, "calcular_prazo": true, "fazer_calculo": true, "listar_tipos_de_calculo": true,
	"buscar_pasta": true, "criar_pasta": true, "propor_conhecimento": true, "lembrar": true, ferramentaDaInternet: true,
	"consultar_area": true, // as ferramentas que a área usou também ficam no pedido
}

// soTarefaPrivada são as que só escondem o que é de espaço privado, menos o que soltas confere (spec 116, item 29). A que restringe por outro
// motivo (área, e-mail, ligação, painel) não entra.
var soTarefaPrivada = map[string]bool{
	"ver_historico_do_cliente": true, "ver_tarefa_clickup": true, "ver_operacao": true,
	"listar_listas": true, "listar_tarefas_da_lista": true, "ver_status_da_lista": true, "ver_tarefas_a_distribuir": true,
	"criar_tarefa_pela_conversa": true, "criar_prazo": true, "atribuir_responsavel": true, "vincular_tarefa_a_pasta": true,
	"propor_distribuicao": true, "propor_acompanhamento": true,
}

// soltas são as de soTarefaPrivada que hoje não mostram a quem leu nada que outros não vejam; falha ao conferir não solta nenhuma. Só
// para a memória: o que vai para a base não pode sair nem do histórico do cliente, que toda a equipe lê.
func soltas(ctx context.Context, b db.DBTX, quem sessao.Identidade) map[string]bool {
	daDirecao := quem.Papel.Alcanca(sessao.Admin)
	privados, err := tarefa.TitulosPrivadosDo(ctx, b, quem.TenantID)
	var travados []pgtype.UUID
	if err == nil && daDirecao { // o que é de cliente travado só ela vê
		travados, err = controladoria.ClientesTravados(ctx, b, quem.TenantID)
	}
	var doAcervo bool
	if err == nil {
		doAcervo, err = conhecimento.TemTarefaRestrita(ctx, b, quem.TenantID)
	}
	if err != nil {
		slog.WarnContext(ctx, "caco.memoria_restrita", "tenant_id", quem.TenantID.String(), "erro", err)
		return nil
	}
	if privados.TemTarefa || len(travados) > 0 {
		return nil
	}
	livres := maps.Clone(soTarefaPrivada)
	if daDirecao {
		delete(livres, "ver_operacao") // mostra a ela a tarefa do colega
	}
	if privados.TemEspaco { // o nome das listas dele já é restrito
		delete(livres, "listar_listas")
		delete(livres, "ver_status_da_lista")
	}
	if doAcervo {
		delete(livres, "ver_tarefa_clickup") // traz também o texto da base
	}
	return livres
}

// ficaComAPessoa diz se a operação que iria ao escritório ou a um cliente tem de ficar com quem falou: a do escritório dita
// por quem não é da direção, a da direção depois de ler dado só dela, a que veio de tarefa privada e a de quem leu fonte de uma área.
func ficaComAPessoa(ctx context.Context, b db.DBTX, quem sessao.Identidade, conversa, ate pgtype.UUID, m memoriaLida, o operacaoDeMemoria, conta ateOnde) (bool, error) {
	doEscritorio := o.Escritorio || o.Acao == "atualizar" && m.DoEscritorio
	deCliente := o.clienteID.Valid && (o.Acao == "lembrar" || o.Acao == "atualizar")
	if !doEscritorio && !deCliente {
		return false, nil
	}
	if !podeMudar(quem, doEscritorio) {
		return true, nil
	}
	if doEscritorio {
		conta = comAResposta // só a memória de um cliente, pedida, dispensa o que se leu para responder (spec 117, item 1)
	}
	livres := soltas(ctx, b, quem)
	privada, err := origemPrivada(ctx, b, quem.TenantID, conversa, ate, livres, conta, o.Texto)
	if privada || err != nil {
		return privada, err
	}
	if quem.Papel.Alcanca(sessao.Admin) { // só a direção lê dado só dela
		return leuSoDaDirecao(ctx, b, quem, conversa, ate, livres, conta)
	}
	return leuFonteRestrita(ctx, b, quem, conversa, ate, conta)
}

// ateOnde diz que leitura do Caco conta, da base e das ferramentas. A memória que a pessoa pediu sai do que ela disse: só conta o que veio antes da última fala dela, porque o
// que se leu para responder essa fala não pode tê-la ditado (spec 117). A proposta, a correção e a memória
// que o job tira sem ninguém pedir contam tudo: a pergunta pode citar dado só da direção.
type ateOnde bool

const (
	antesDaFala  ateOnde = true
	comAResposta ateOnde = false
)

// leuSoDaDirecao diz se a conversa até a mensagem dada pode ter trazido dado que nem toda a equipe vê: pela ferramenta do pedido ou pela
// fonte restrita.
func leuSoDaDirecao(ctx context.Context, b db.DBTX, quem sessao.Identidade, conversa, ate pgtype.UUID, soltas map[string]bool, conta ateOnde) (bool, error) {
	if leu, err := usouForaDe(ctx, db.New(b), quem.TenantID, conversa, ate, ferramentasParaTodos, soltas, conta); leu || err != nil {
		return leu, err
	}
	return leuFonteRestrita(ctx, b, quem, conversa, ate, conta)
}

// leuFonteRestrita diz se a base devolveu na conversa até a mensagem dada uma fonte só da direção ou de uma área (spec 116, item 29),
// também na busca antecipada, que não fica no pedido.
func leuFonteRestrita(ctx context.Context, b db.DBTX, quem sessao.Identidade, conversa, ate pgtype.UUID, conta ateOnde) (bool, error) {
	fontes, err := db.New(b).FontesLidasNaTroca(ctx, db.FontesLidasNaTrocaParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
		ConversaID: conversa, Ate: ate, Limite: falasDaOrigem, SoAntesDaFala: bool(conta)})
	if err != nil {
		return false, fmt.Errorf("fontes da troca: %w", err)
	}
	return conhecimento.AlgumaRestrita(ctx, b, quem.TenantID, fontes)
}
