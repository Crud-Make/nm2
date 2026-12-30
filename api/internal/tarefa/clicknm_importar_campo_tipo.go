package tarefa

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/tarefa/clickup"
)

// tipoDoCampoClickUp é a tabela de tipos da spec 055-K; o tipo fora dela vai para camposSemPar.
var tipoDoCampoClickUp = map[string]string{
	"short_text": TipoCampoTexto, "text": TipoCampoTextoLongo, "number": TipoCampoNumero, "currency": TipoCampoMoeda,
	"date": TipoCampoData, "drop_down": TipoCampoListaSuspensa, "labels": TipoCampoEtiquetas, "checkbox": TipoCampoCaixa,
	"email": TipoCampoEmail, "phone": TipoCampoTelefone, "url": TipoCampoURL, "users": TipoCampoPessoas,
	"attachment": TipoCampoArquivos, "emoji": TipoCampoAvaliacao, "manual_progress": TipoCampoProgresso,
	"automatic_progress": TipoCampoProgresso, "location": TipoCampoLocal, "formula": TipoCampoFormula,
	"tasks": TipoCampoRelacao, "votes": TipoCampoVotacao,
}

// configClickUp é o pedaço do type_config que o NM aproveita.
type configClickUp struct {
	Precisao    *int   `json:"precision"`
	Moeda       string `json:"currency_type"`
	UmSo        bool   `json:"single_user"`
	Quantidade  *int   `json:"count"`
	Formula     string `json:"formula"`
	Acompanhado struct {
		Subtarefas bool `json:"subtasks"`
		Checklists bool `json:"checklists"`
	} `json:"tracking"`
}

// citacaoClickUp é o field("…") da fórmula do ClickUp, pelo id ou pelo nome do campo.
var citacaoClickUp = regexp.MustCompile(`field\("([^"]*)"\)`)

// configDoCampo monta a config do NM para o tipo já traduzido; as opções usam os ids dados em idOpcao.
func configDoCampo(tipo string, c clickup.Campo, idOpcao map[string]pgtype.UUID) (ConfigCampo, error) {
	var bruto configClickUp
	if len(c.ConfigBruta) > 0 && !bytes.Equal(c.ConfigBruta, []byte("null")) {
		if err := json.Unmarshal(c.ConfigBruta, &bruto); err != nil {
			return ConfigCampo{}, fmt.Errorf("type_config do campo: %w", err)
		}
	}
	var cfg ConfigCampo
	switch tipo {
	case TipoCampoNumero:
		if bruto.Precisao != nil {
			cfg.Casas = new(min(max(*bruto.Precisao, 0), 8))
		}
	case TipoCampoMoeda:
		if PadraoMoeda.MatchString(bruto.Moeda) {
			cfg.Moeda = bruto.Moeda
		}
	case TipoCampoListaSuspensa, TipoCampoEtiquetas:
		cfg.Opcoes = opcoesDoCampo(c.Config.Opcoes, idOpcao)
	case TipoCampoPessoas:
		cfg.Varias = new(!bruto.UmSo)
	case TipoCampoAvaliacao:
		if bruto.Quantidade != nil {
			cfg.Maximo = new(min(max(*bruto.Quantidade, 1), 5))
		}
	case TipoCampoProgresso:
		cfg.Modo = modoDoProgresso(c.Tipo, bruto)
	}
	return cfg, conferirSimples(tipo, &cfg)
}

func modoDoProgresso(tipoClickUp string, bruto configClickUp) string {
	switch {
	case tipoClickUp == "manual_progress":
		return "manual"
	case bruto.Acompanhado.Checklists && !bruto.Acompanhado.Subtarefas:
		return "checklist"
	}
	return "subtarefas"
}

const maxNomeOpcao = 60

// nomeDaOpcao: drop_down usa name, labels usa label.
func nomeDaOpcao(o clickup.OpcaoCampo) string {
	return cmp.Or(strings.TrimSpace(o.Nome), strings.TrimSpace(o.Rotulo))
}

// opcoesDoCampo traduz as opções com o nome cortado no limite e a cor do NM.
func opcoesDoCampo(ops []clickup.OpcaoCampo, idOpcao map[string]pgtype.UUID) []OpcaoCampo {
	saida := make([]OpcaoCampo, 0, len(ops))
	for _, o := range ops {
		nome, _ := CortarRunas(nomeDaOpcao(o), maxNomeOpcao)
		saida = append(saida, OpcaoCampo{ID: idOpcao[o.ID].String(), Nome: nome, Cor: corImportada(o.Cor)})
	}
	return saida
}

// expressaoDaFormula troca cada field("…") pelo {id} do campo já importado e confere com o analisador da 055-C; ok
// falso quando a fórmula não cabe (função do ClickUp, campo não numérico ou não importado).
func expressaoDaFormula(formulaClickUp string, citavel func(ref string) (pgtype.UUID, bool)) (string, bool) {
	cabe := true
	expr := citacaoClickUp.ReplaceAllStringFunc(formulaClickUp, func(m string) string {
		id, ok := citavel(citacaoClickUp.FindStringSubmatch(m)[1])
		if !ok {
			cabe = false
			return m
		}
		return "{" + id.String() + "}"
	})
	if !cabe || expr == "" || utf8.RuneCountInString(expr) > 500 {
		return "", false
	}
	if _, err := analisarFormula(expr); err != nil {
		return "", false
	}
	return expr, true
}
