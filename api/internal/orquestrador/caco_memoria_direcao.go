package orquestrador

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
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

// ficaComAPessoa diz se a operação que iria ao escritório ou a um cliente tem de ficar com quem falou: a do escritório dita
// por quem não é da direção, a da direção depois de ler dado só dela e a que veio de tarefa privada.
func ficaComAPessoa(ctx context.Context, b db.DBTX, quem sessao.Identidade, conversa, ate pgtype.UUID, m memoriaLida, o operacaoDeMemoria) (bool, error) {
	doEscritorio := o.Escritorio || o.Acao == "atualizar" && m.DoEscritorio
	deCliente := o.clienteID.Valid && (o.Acao == "lembrar" || o.Acao == "atualizar")
	if !doEscritorio && !deCliente {
		return false, nil
	}
	if !podeMudar(quem, doEscritorio) {
		return true, nil
	}
	privada, err := origemPrivada(ctx, b, quem.TenantID, conversa, ate, o.Texto)
	if privada || err != nil || !quem.Papel.Alcanca(sessao.Admin) { // só a direção lê dado só dela
		return privada, err
	}
	return leuSoDaDirecao(ctx, b, quem, conversa, ate)
}

// leuSoDaDirecao diz se a conversa até a mensagem dada pode ter trazido dado só da direção: pela ferramenta do pedido ou pela
// fonte marcada que a base devolveu, também na busca antecipada, que não fica no pedido.
func leuSoDaDirecao(ctx context.Context, b db.DBTX, quem sessao.Identidade, conversa, ate pgtype.UUID) (bool, error) {
	q := db.New(b)
	if leu, err := usouForaDe(ctx, q, quem.TenantID, conversa, ate, ferramentasParaTodos); leu || err != nil {
		return leu, err
	}
	fontes, err := q.FontesLidasNaTroca(ctx, db.FontesLidasNaTrocaParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
		ConversaID: conversa, Ate: ate, Limite: falasDaOrigem})
	if err != nil {
		return false, fmt.Errorf("fontes da troca: %w", err)
	}
	return conhecimento.AlgumaSoDaDirecao(ctx, b, quem.TenantID, fontes)
}
