package tarefa

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Conferência da config por tipo (spec 055-C, tabela de tipos): propriedade fora do tipo é 422, e a config volta com
// os padrões preenchidos e os ids das opções novas gerados aqui.

var padraoMoeda = regexp.MustCompile(`^[A-Z]{3}$`)

// citaveis são os tipos que a fórmula pode citar (nunca outra fórmula: sem ciclo).
var citaveis = map[string]bool{tipoCampoNumero: true, tipoCampoMoeda: true, tipoCampoAvaliacao: true, tipoCampoProgresso: true}

// propriedades diz quais chaves da config cada tipo aceita; o tipo fora do mapa não aceita nenhuma.
var propriedades = map[string]string{
	tipoCampoNumero: "casas", tipoCampoMoeda: "moeda", tipoCampoListaSuspensa: "opcoes", tipoCampoEtiquetas: "opcoes",
	tipoCampoPessoas: "varias", tipoCampoAvaliacao: "maximo", tipoCampoProgresso: "modo", tipoCampoFormula: "expressao",
	tipoCampoRelacao: "listaId",
}

// conferirConfig confere a config do tipo; anterior são as opções que já existiam (só elas podem vir com id).
func conferirConfig(ctx context.Context, q *db.Queries, quem sessao.Identidade, tipo string, c ConfigCampo, anterior []OpcaoCampo) (ConfigCampo, error) {
	for _, p := range presentes(c) {
		if propriedades[tipo] != p {
			return c, regra422("Configuração " + p + " não vale para o tipo " + tipo)
		}
	}
	switch tipo {
	case tipoCampoListaSuspensa, tipoCampoEtiquetas:
		ops, err := conferirOpcoes(c.Opcoes, anterior)
		c.Opcoes = ops
		return c, err
	case tipoCampoFormula:
		return c, conferirExpressao(ctx, q, quem, c.Expressao)
	case tipoCampoRelacao:
		return c, conferirListaDaRelacao(ctx, q, quem, c.ListaID)
	}
	return c, conferirSimples(tipo, &c)
}

// conferirSimples confere e preenche os padrões dos tipos sem consulta ao banco.
func conferirSimples(tipo string, c *ConfigCampo) error {
	switch tipo {
	case tipoCampoNumero:
		if c.Casas != nil && (*c.Casas < 0 || *c.Casas > 8) {
			return regra422("Casas devem ser de 0 a 8")
		}
	case tipoCampoMoeda:
		return padraoTexto(&c.Moeda, "BRL", padraoMoeda.MatchString(c.Moeda), "Moeda inválida")
	case tipoCampoPessoas:
		c.Varias = padraoDe(c.Varias, false)
	case tipoCampoAvaliacao:
		c.Maximo = padraoDe(c.Maximo, 5)
		if *c.Maximo < 1 || *c.Maximo > 5 {
			return regra422("Máximo da avaliação deve ser de 1 a 5")
		}
	case tipoCampoProgresso:
		ok := c.Modo == "manual" || c.Modo == "subtarefas" || c.Modo == "checklist"
		return padraoTexto(&c.Modo, "manual", ok, "Modo do progresso inválido")
	}
	return nil
}

// presentes lista as chaves que vieram na config.
func presentes(c ConfigCampo) []string {
	var p []string
	marcar := func(veio bool, nome string) {
		if veio {
			p = append(p, nome)
		}
	}
	marcar(c.Casas != nil, "casas")
	marcar(c.Moeda != "", "moeda")
	marcar(c.Opcoes != nil, "opcoes")
	marcar(c.Varias != nil, "varias")
	marcar(c.Maximo != nil, "maximo")
	marcar(c.Modo != "", "modo")
	marcar(c.Expressao != "", "expressao")
	marcar(c.ListaID != nil, "listaId")
	return p
}

func padraoDe[T any](v *T, padrao T) *T {
	if v == nil {
		return &padrao
	}
	return v
}

// padraoTexto preenche o texto ausente com o padrão; o que veio tem que ser válido.
func padraoTexto(campo *string, padrao string, valido bool, titulo string) error {
	if *campo == "" {
		*campo = padrao
		return nil
	}
	if !valido {
		return regra422(titulo)
	}
	return nil
}

// conferirOpcoes confere nome e cor, mantém o id da opção que já existia e gera o da nova.
func conferirOpcoes(ops, anterior []OpcaoCampo) ([]OpcaoCampo, error) {
	if len(ops) > 200 {
		return nil, regra422("Até 200 opções")
	}
	existia := map[string]bool{}
	for _, o := range anterior {
		existia[o.ID] = true
	}
	vistos := map[string]bool{}
	saida := make([]OpcaoCampo, 0, len(ops))
	for _, o := range ops {
		o.Nome = strings.TrimSpace(o.Nome)
		if n := utf8.RuneCountInString(o.Nome); n < 1 || n > 60 || temNUL(o.Nome) {
			return nil, regra422("Nome da opção deve ter de 1 a 60 caracteres")
		}
		if !padraoCor.MatchString(o.Cor) {
			return nil, regra422(tituloCorNo)
		}
		if o.ID == "" {
			o.ID = novoID()
		} else if !existia[o.ID] || vistos[o.ID] {
			return nil, regra422("Opção não encontrada")
		}
		vistos[o.ID] = true
		saida = append(saida, o)
	}
	return saida, nil
}

// novoID gera o UUID (versão 4) da opção nova.
func novoID() string {
	var id pgtype.UUID
	_, _ = rand.Read(id.Bytes[:]) // crypto/rand.Read nunca falha (documentado)
	id.Bytes[6] = id.Bytes[6]&0x0f | 0x40
	id.Bytes[8] = id.Bytes[8]&0x3f | 0x80
	id.Valid = true
	return id.String()
}

// removidas devolve os ids das opções anteriores que saíram.
func removidas(anterior, novas []OpcaoCampo) []string {
	fica := map[string]bool{}
	for _, o := range novas {
		fica[o.ID] = true
	}
	var saiu []string
	for _, o := range anterior {
		if !fica[o.ID] {
			saiu = append(saiu, o.ID)
		}
	}
	return saiu
}

// conferirExpressao analisa a fórmula e confere que cada campo citado existe e é numérico.
func conferirExpressao(ctx context.Context, q *db.Queries, quem sessao.Identidade, expr string) error {
	if expr == "" || utf8.RuneCountInString(expr) > 500 {
		return regra422("Fórmula deve ter de 1 a 500 caracteres")
	}
	f, err := analisarFormula(expr)
	if err != nil {
		return err
	}
	for _, id := range f.citados() {
		c, err := q.BuscarCampo(ctx, db.BuscarCampoParams{TenantID: quem.TenantID, ID: id})
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && c.ApagadoEm.Valid) {
			return erroFormula("o campo " + id.String() + " não foi encontrado")
		}
		if err != nil {
			return fmt.Errorf("buscar campo da fórmula: %w", err)
		}
		if !citaveis[c.Tipo] {
			return erroFormula("o campo " + id.String() + " não é número, moeda, avaliação ou progresso")
		}
	}
	return nil
}

// conferirListaDaRelacao: a lista que restringe a relação tem que ser do escritório e visível.
func conferirListaDaRelacao(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista *string) error {
	if lista == nil {
		return nil
	}
	var id pgtype.UUID
	if id.Scan(*lista) != nil {
		return regra422("Lista da relação não encontrada")
	}
	if _, err := listaVisivel(ctx, q, quem, id); errors.Is(err, ErrNoNaoEncontrado) {
		return regra422("Lista da relação não encontrada")
	} else if err != nil {
		return err
	}
	return nil
}
