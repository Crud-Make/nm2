package registros

import (
	"errors"
	"fmt"
	"regexp"
	"slices"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/Crud-Make/nm2/api/internal/historico"
)

// O relatório e o t.Log da Fase 3 saem do ambiente restrito: espaço, pasta, lista, status e responsável são dado
// do escritório (nome de cliente, número de processo, telefone, nome da equipe, link) e aparecem só como
// dimensão e número ordinal. Ficam legíveis só os rótulos que o código fixa (sem responsável, sem prazo, prazo sem
// data válida, situação do prazo) e o mês do prazo (AAAA-MM), que não identifica cliente nem pessoa.

var f3Mes = regexp.MustCompile(`^\d{4}-\d{2}$`)

// f3SituacoesPrazo são os valores que o próprio contador produz para situacao_prazo.
var f3SituacoesPrazo = []string{"valido", "nulo", "texto_nao_data"}

// f3RotuloSeguro devolve o rótulo que pode ir ao relatório: o texto fixo do código ou "dimensão, grupo N", em que
// N é a posição (1, 2, ...) da chave na ordem estável das chaves da dimensão.
func f3RotuloSeguro(dim, k string, ordinal int) string {
	switch {
	case k == f3Nulo || k == f3Vazia || k == f3NaoDat:
		return dim + " = " + RotuloExibicao(dim, k[1:])
	case dim == "mes_prazo" && f3Mes.MatchString(k):
		return dim + " = " + k
	case dim == "situacao_prazo" && slices.Contains(f3SituacoesPrazo, k):
		return dim + " = " + k
	}
	return fmt.Sprintf("%s, grupo %d", dim, ordinal)
}

// f3ConferirGrupos compara os grupos de uma dimensão e devolve quantos conferiu; o relatório recebe só o rótulo
// seguro de cada grupo.
func f3ConferirGrupos(b *f3Bloco, dim string, esperado, obtido map[string]int) int {
	ks := f3UniaoChaves(esperado, obtido)
	difs := 0
	for i, k := range ks {
		rot := f3RotuloSeguro(dim, k, i+1)
		b.detalhe("%s: %d (independente %d)", rot, obtido[k], esperado[k])
		if obtido[k] != esperado[k] {
			difs++
			b.falha("%s: contar_registros %d, contador independente %d", rot, obtido[k], esperado[k])
		}
	}
	b.detalhe("%s: %d grupos conferidos, %d diferenças", dim, len(ks), difs)
	return len(ks)
}

// f3ConferirCombinacao registra uma combinação pelo rótulo (sem texto de dado; ver f3Combinacao).
func f3ConferirCombinacao(b *f3Bloco, rotulo string, obtido, esperado int) {
	b.detalhe("combinação %s: %d (independente %d)", rotulo, obtido, esperado)
	if obtido != esperado {
		b.falha("combinação %s: contar_registros %d, contador independente %d", rotulo, obtido, esperado)
	}
}

// f3Erro resume um erro para o relatório sem o texto dele, que pode trazer o valor que falhou (o Postgres põe o
// valor na mensagem): os erros fixos do historico pelo próprio texto; o do banco pelo SQLSTATE; o resto pelo tipo
// do erro mais interno.
func f3Erro(err error) string {
	for _, fixo := range []error{historico.ErrNaoEncontrado, historico.ErrConsultaInvalida, historico.ErrPermissoesMudaram} {
		if errors.Is(err, fixo) {
			return fixo.Error()
		}
	}
	if pe, ok := errors.AsType[*pgconn.PgError](err); ok {
		return "erro do banco, SQLSTATE " + pe.Code
	}
	for errors.Unwrap(err) != nil {
		err = errors.Unwrap(err)
	}
	return fmt.Sprintf("erro do tipo %T", err)
}
