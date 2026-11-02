package bi

import (
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Spec 039-D pelas rotas: quem entra, aniversário na janela, registro com 409, 401 e tenant. Agora é 29/10/2026.

func (m *mesa) cliente(t *testing.T, token, nome, status string, nascimento any) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO clientes (tenant_id, nome, status, nascimento) VALUES ($1, $2, $3, $4) RETURNING id`,
		m.tenant[token], nome, status, nascimento)
}

func (m *mesa) usuario(t *testing.T, token string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO usuarios (tenant_id, email, nome, papel, senha_hash)
		VALUES ($1, uuidv7()::text || '@x.com', 'Dra. Lia', 'atendente', 'x') RETURNING id`, m.tenant[token])
}

func TestNaData_29DeFevereiroEmAnoComum(t *testing.T) {
	nasc := quando("2000-02-29 00:00")
	if got := naData(nasc, 2027).Format("01-02"); got != "02-28" {
		t.Errorf("2027: %s, quero 02-28", got)
	}
	if got := naData(nasc, 2028).Format("01-02"); got != "02-29" {
		t.Errorf("2028: %s, quero 02-29", got)
	}
}

func TestPosVenda_QuemEntraEJanelaComTenant(t *testing.T) {
	m := novaMesa(t)
	m.cliente(t, "a", "Ana", "concluido", "1960-11-05")     // 7 dias: entra
	m.cliente(t, "a", "Bia", "acompanhar", "1970-12-20")    // 52 dias: só na janela 60
	m.cliente(t, "a", "Caio", "em_andamento", "1960-11-05") // fase de montagem: fora
	m.cliente(t, "a", "Duda", "concluido", nil)             // sem nascimento
	m.cliente(t, "b", "Eva", "concluido", "1960-11-05")     // outro escritório
	arq := m.cliente(t, "a", "Fábio", "concluido", "1960-11-05")
	if _, err := m.pool.Exec(t.Context(), `UPDATE clientes SET arquivado_em = now() WHERE id = $1`, arq); err != nil {
		t.Fatal(err)
	}

	var p PainelPosVenda
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda", "", &p); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	if len(p.Aniversarios) != 1 || p.Aniversarios[0].Nome != "Ana" || p.Aniversarios[0].Dias != 7 ||
		p.Aniversarios[0].Idade != 66 || p.Aniversarios[0].Ocasiao != "aniversario:2026" {
		t.Errorf("aniversários = %+v, quero só a Ana em 7 dias", p.Aniversarios)
	}
	if len(p.SemNascimento) != 1 || p.SemNascimento[0].Nome != "Duda" || p.ClientesNaBase != 3 {
		t.Errorf("sem nascimento = %+v, base = %d", p.SemNascimento, p.ClientesNaBase)
	}
	if p.Beneficio != nil || p.Marcos != nil {
		t.Errorf("benefício e marco devem vir null")
	}
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda?janela=60", "", &p); st != http.StatusOK || len(p.Aniversarios) != 2 {
		t.Errorf("janela 60 = %d, %d aniversários, quero 2", st, len(p.Aniversarios))
	}
}

func TestPosVenda_JanelaForaDaLista422(t *testing.T) {
	m := novaMesa(t)
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda?janela=15", "", nil); st != http.StatusUnprocessableEntity {
		t.Errorf("janela 15 = %d, quero 422", st)
	}
}

func TestPosVenda_RegistroSomeDaListaE409(t *testing.T) {
	m := novaMesa(t)
	ana := m.cliente(t, "a", "Ana", "concluido", "1960-11-05")
	eva := m.cliente(t, "b", "Eva", "concluido", "1960-11-05")
	s := m.sessoes["a"]
	s.UsuarioID = m.usuario(t, "a")
	m.sessoes["a"] = s

	corpo := `{"clienteId":"` + ana.String() + `","motivo":"aniversario","ocasiao":"aniversario:2026"}`
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/pos-venda/contatos", corpo, nil); st != http.StatusCreated {
		t.Fatalf("registrar = %d, quero 201", st)
	}
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM eventos WHERE tenant_id = $1 AND nome = $2
		AND dados->>'motivo' = 'aniversario' AND dados->>'canal' = 'whatsapp'`, m.tenant["a"], string(EventoContatoRegistrado)).Scan(&n); err != nil || n != 1 {
		t.Errorf("evento publicado = %d (%v), quero 1", n, err)
	}
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/pos-venda/contatos", corpo, nil); st != http.StatusConflict {
		t.Errorf("repetir = %d, quero 409", st)
	}
	var p PainelPosVenda
	m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda", "", &p)
	if len(p.Aniversarios) != 0 || len(p.JaFalamos) != 1 || p.JaFalamos[0].RegistradoPor != "Dra. Lia" || p.Contatos30d != 1 {
		t.Errorf("depois do registro: %+v", p)
	}
	outro := `{"clienteId":"` + eva.String() + `","motivo":"aniversario","ocasiao":"aniversario:2026"}`
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/pos-venda/contatos", outro, nil); st != http.StatusNotFound {
		t.Errorf("cliente de outro escritório = %d, quero 404", st)
	}
	m.pedir(t, "b", http.MethodGet, "/v1/bi/pos-venda", "", &p)
	if len(p.JaFalamos) != 0 || len(p.Aniversarios) != 1 {
		t.Errorf("escritório b viu o registro de a: %+v", p)
	}
	ruim := `{"clienteId":"` + ana.String() + `","motivo":"brinde","ocasiao":"x"}`
	if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/pos-venda/contatos", ruim, nil); st != http.StatusUnprocessableEntity {
		t.Errorf("motivo inválido = %d, quero 422", st)
	}
}

func TestPosVenda_401(t *testing.T) {
	m := novaMesa(t)
	for _, r := range [][2]string{{"GET", "/v1/bi/pos-venda"}, {"POST", "/v1/bi/pos-venda/contatos"}} {
		if st := m.pedir(t, "", r[0], r[1], `{}`, nil); st != http.StatusUnauthorized {
			t.Errorf("%s %s sem sessão = %d, quero 401", r[0], r[1], st)
		}
	}
}
