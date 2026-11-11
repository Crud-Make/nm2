package automacao

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/automacao/acao"
	"github.com/Crud-Make/nm2/back/internal/automacao/gatilho"
)

// maxValor é o limite do valor da condição no contrato (CondicaoAutomacao).
const maxValor = 200

// limites são os tetos de condições (somando os grupos) e de ações por alvo (spec 055-E0); conversa é o de antes.
var limites = map[gatilho.Alvo]struct{ condicoes, acoes int }{
	gatilho.AlvoConversa: {10, 10},
	gatilho.AlvoTarefa:   {15, 6},
}

var (
	operadores = []string{"e", "nao_e", "contem"}
	direcoes   = []string{"do_cliente", "da_equipe", "qualquer"}
)

// CamposDoGatilho são os campos de condição que o motor preenche para o gatilho: canal, origem e etiquetas vêm da
// conversa; o texto, só da mensagem recebida. A tela oferece só estes (item 3).
func CamposDoGatilho(g gatilho.Gatilho) []string {
	d, _ := gatilho.DefinicaoDe(g)
	return slices.Clone(d.Campos)
}

// formaValida confere o formato do contrato; fora dele é 400. O gatilho desconhecido passa aqui e é 422 em validar,
// porque qual gatilho existe é decidido pelo motor (gatilho.Valido), não pelo formato.
func formaValida(e Entrada) bool {
	n := utf8.RuneCountInString(e.Nome)
	lim, ok := limites[gatilho.AlvoDe(gatilho.Gatilho(e.Gatilho))]
	if !ok {
		lim = limites[gatilho.AlvoConversa]
	}
	return n >= 1 && n <= 80 && e.Gatilho != "" && contarCondicoes(e.Condicoes) <= lim.condicoes &&
		len(e.Acoes) >= 1 && len(e.Acoes) <= lim.acoes
}

// validar recusa a regra que o motor não saberia rodar (422): gatilho sem motor, escopo fora do alvo, condição
// incompleta, configuração que não é do gatilho, ação que o pacote acao recusa. Nada é descartado em silêncio
// (item 2). Devolve o escopo resolvido para gravar.
func (m *Modulo) validar(ctx context.Context, tenantID pgtype.UUID, e Entrada, cfg ConfigGatilho) (Escopo, error) {
	g := gatilho.Gatilho(e.Gatilho)
	if !gatilho.Valido(e.Gatilho) {
		return Escopo{}, &InvalidaError{Motivo: "Gatilho desconhecido: " + e.Gatilho}
	}
	escopo, err := escopoDe(gatilho.AlvoDe(g), e.Escopo)
	if err != nil {
		return Escopo{}, err
	}
	if err := validarAcoesDoAlvo(gatilho.AlvoDe(g), e.Acoes); err != nil {
		return Escopo{}, err
	}
	if err := m.validarNo(ctx, tenantID, escopo); err != nil {
		return Escopo{}, err
	}
	if err := validarConfig(g, cfg); err != nil {
		return Escopo{}, err
	}
	if err := validarCondicoes(g, e.Condicoes); err != nil {
		return Escopo{}, err
	}
	for i, a := range e.Acoes {
		err := m.acoes.Validar(ctx, tenantID, a)
		if invalida, ok := errors.AsType[*acao.ErrInvalida](err); ok {
			return Escopo{}, &InvalidaError{Motivo: rotuloDoCampo(invalida.Campo, i) + invalida.Motivo}
		}
		if err != nil {
			return Escopo{}, fmt.Errorf("validar ação %d: %w", i+1, err)
		}
	}
	return escopo, nil
}

// validarCondicoes numera pelo item da lista: as condições de um grupo levam o número do grupo.
func validarCondicoes(g gatilho.Gatilho, itens []ItemCondicao) error {
	for i, item := range itens {
		if item.Ou != nil && (len(item.Ou) == 0 || item.Condicao != (Condicao{})) {
			return &InvalidaError{Motivo: fmt.Sprintf("Condição %d: o grupo OU leva só as condições, ao menos uma", i+1)}
		}
		for _, c := range item.folhas() {
			if motivo := motivoDaCondicao(g, c); motivo != "" {
				return &InvalidaError{Motivo: fmt.Sprintf("Condição %d: %s", i+1, motivo)}
			}
		}
	}
	return nil
}

// rotuloDoCampo começa o title do 422 pela palavra que a tela usa para achar o campo (template, destino).
func rotuloDoCampo(campo string, i int) string {
	switch campo {
	case "templateId":
		return "Template: "
	case "destinoId":
		return "Destino: "
	case "statusId", "usuarioIds", "modo", "prioridade", "listaId", "tagId", "pastaId":
		return fmt.Sprintf("Ação %d (%s): ", i+1, campo)
	}
	return fmt.Sprintf("Ação %d: ", i+1)
}

func validarConfig(g gatilho.Gatilho, c ConfigGatilho) error {
	if g == gatilho.SemResposta {
		if c.Horas < 1 || c.Horas > 8760 || !slices.Contains(direcoes, c.Direcao) || c.FonteID.Valid {
			return &InvalidaError{Motivo: "Sem resposta pede horas (1 a 8760) e de quem se espera a resposta"}
		}
		return nil
	}
	if c.Horas != 0 || c.Direcao != "" {
		return &InvalidaError{Motivo: "Horas e direção são só do gatilho sem resposta"}
	}
	if c.FonteID.Valid && g != gatilho.LeadRecebido {
		return &InvalidaError{Motivo: "A fonte filtra só o gatilho lead novo"}
	}
	return nil
}

// motivoDaCondicao diz o que falta na condição; vazio é condição válida.
func motivoDaCondicao(g gatilho.Gatilho, c Condicao) string {
	switch {
	case c.Campo == "" || c.Operador == "" || (strings.TrimSpace(c.Valor) == "" && !semValor(c.Operador)):
		return "falta campo, operador ou valor"
	case !slices.Contains(CamposDoGatilho(g), c.Campo):
		return "o campo " + c.Campo + " não existe para este gatilho"
	case !slices.Contains(operadores, c.Operador) && !slices.Contains(operadoresDe(c.Campo), c.Operador):
		return "operador desconhecido"
	case !slices.Contains(operadoresDe(c.Campo), c.Operador):
		return "o operador " + c.Operador + " não vale para o campo " + c.Campo
	case utf8.RuneCountInString(c.Valor) > maxValor:
		return "valor acima de 200 caracteres"
	}
	return motivoDoValor(c)
}
