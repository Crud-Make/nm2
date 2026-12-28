package registros

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// blocoR3 é o rótulo do bloco da rodada 3 no relatório.
const blocoR3 = "R3"

// temasR3 são os cenários do bloco por tema, na ordem do relatório.
func temasR3() [][]cenarioR3 {
	return [][]cenarioR3{cenariosAusencia, cenariosFalha, cenariosResponsavel, cenariosPrazo, cenariosPermissao, cenariosBase}
}

// cenariosR3 devolve os cenários do ambiente normal e os do ambiente com a base atual fora do ar.
func cenariosR3() (normais, falhos []cenarioR3) {
	for _, tema := range temasR3() {
		for _, c := range tema {
			if c.ambienteFalho {
				falhos = append(falhos, c)
			} else {
				normais = append(normais, c)
			}
		}
	}
	return normais, falhos
}

func perguntasDe(cs []cenarioR3) []perguntaEval {
	out := make([]perguntaEval, len(cs))
	for i, c := range cs {
		out[i] = c.p
	}
	return out
}

// avaliarRodada3 roda o bloco: os cenários normais no ambiente a e os de falha técnica num ambiente igual, com a
// fonte da base atual fora do ar. Os números continuam em sequência dentro do bloco.
func avaliarRodada3(t *testing.T, a *ambiente, m ia.Modelo) []resultadoEval {
	t.Helper()
	normais, falhos := cenariosR3()
	rs := avaliarLista(t, a, m, perguntasDe(normais), blocoR3)
	for _, r := range avaliarLista(t, ambienteComFalha(t, a), m, perguntasDe(falhos), blocoR3) {
		r.numero += len(normais)
		rs = append(rs, r)
	}
	return rs
}

var errBaseAtualFora = errors.New("tarefas de hoje indisponíveis (simulação de falha técnica)")

// ambienteComFalha é o mesmo escritório e a mesma fotografia, num módulo cuja fonte da base atual devolve erro.
func ambienteComFalha(t *testing.T, a *ambiente) *ambiente {
	t.Helper()
	f := *a
	fontes := a.fontes()
	fontes.TarefasAtuais = func(context.Context, sessao.Identidade) ([]historico.RegistroAtual, error) {
		return nil, errBaseAtualFora
	}
	f.m = historico.New(a.pool, cifraDeTeste(t), t.TempDir(), fontes,
		func(context.Context, pgtype.UUID) (bool, error) { return true, nil }, func(context.Context, sessao.Identidade, historico.Auditoria) {})
	chave := make([]byte, historico.MinChaveHMAC)
	if _, err := rand.Read(chave); err != nil {
		t.Fatal(err)
	}
	if err := f.m.UsarChaveHMAC(chave); err != nil {
		t.Fatal(err)
	}
	return &f
}

// modeloR3 é o modelo falso do bloco: com o cenário que tem chamada própria, pede essa ferramenta e responde o corpo
// certo (ou o errado, com errar); sem, segue o roteiro do modeloFalso, trocando só o texto final no modo errado.
type modeloR3 struct {
	falso modeloFalso
	cen   map[string]cenarioR3
	atual cenarioR3
	errar bool
}

func novoModeloR3(a *ambiente, errar bool) *modeloR3 {
	m := &modeloR3{falso: modeloFalso{foto: a.foto.String()}, cen: map[string]cenarioR3{}, errar: errar}
	for _, tema := range temasR3() {
		for _, c := range tema {
			m.cen[chaveR3(c.p)] = c
		}
	}
	return m
}

func chaveR3(p perguntaEval) string { return simNao(p.admin) + "|" + p.pergunta }

func (m *modeloR3) preparar(p perguntaEval) { m.falso.preparar(p); m.atual = m.cen[chaveR3(p)] }

func (m *modeloR3) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	c := m.atual
	comResultado := len(p.Mensagens[len(p.Mensagens)-1].Resultados) > 0
	switch {
	case !comResultado && c.ferramenta != "":
		return ia.Resposta{Chamadas: []ia.Chamada{{ID: "r3", Nome: c.ferramenta, Entrada: json.RawMessage(c.entrada)}}, Uso: usoFalso}, nil
	case comResultado && m.errar:
		return ia.Resposta{Texto: c.errada, Uso: usoFalso}, nil
	case comResultado && c.certa != "":
		return ia.Resposta{Texto: c.certa, Uso: usoFalso}, nil
	}
	return m.falso.Conversar(ctx, p)
}
