package bi

import (
	"net/http"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/bi/internal/db"
)

// Spec 039-D, itens 16 e 17: benefício por semestre e marco da concessão. Agora é 29/10/2026.

func (m *mesa) recebimento(t *testing.T, token string, cliente pgtype.UUID, deferido, status string) pgtype.UUID {
	t.Helper()
	return m.inserir(t, `INSERT INTO recebimentos (tenant_id, tipo, cliente_id, tipo_beneficio, data_deferimento,
		valor_mensal_centavos, status) VALUES ($1, 'administrativo', $2, 'Aposentadoria', $3, 151800, $4) RETURNING id`,
		m.tenant[token], cliente, deferido, status)
}

func TestOcasiaoDoSemestre(t *testing.T) {
	if got := ocasiaoDoSemestre(quando("2026-06-30 10:00")); got != "beneficio:2026-S1" {
		t.Errorf("junho = %s", got)
	}
	if got := ocasiaoDoSemestre(quando("2026-07-01 10:00")); got != "beneficio:2026-S2" {
		t.Errorf("julho = %s", got)
	}
}

func TestMarcoNaJanela_OlhaSeteDiasParaTrasEUmAnoNoMinimo(t *testing.T) {
	hoje := diaEmSaoPaulo(quando("2026-10-29 10:00"))
	casos := []struct {
		deferido string
		entra    bool
		dias     int
		anos     int
	}{
		{"2024-11-03", true, 5, 2},  // 2 anos em 5 dias
		{"2025-10-23", true, -6, 1}, // 1 ano há 6 dias: ainda vale
		{"2025-10-20", false, 0, 0}, // há 9 dias: o próximo é 2027, fora da janela
		{"2026-01-10", false, 0, 0}, // menos de 1 ano até a janela
		{"2025-11-28", true, 30, 1}, // no limite da janela
		{"2025-11-29", false, 0, 0}, // um dia depois da janela
	}
	for _, c := range casos {
		l := db.ConcessoesDoPosVendaRow{DataDeferimento: pgtype.Date{Time: quando(c.deferido + " 00:00"), Valid: true}}
		mc, ok := marcoNaJanela(l, hoje, 30)
		if ok != c.entra || (ok && (mc.Dias != c.dias || mc.Anos != c.anos)) {
			t.Errorf("%s: entra=%v %+v, quero entra=%v dias=%d anos=%d", c.deferido, ok, mc, c.entra, c.dias, c.anos)
		}
	}
}

func TestPosVenda_BeneficioEMarcoComRegistroETenant(t *testing.T) {
	m := novaMesa(t)
	ana := m.cliente(t, "a", "Ana", "acompanhar", nil)
	rAna := m.recebimento(t, "a", ana, "2024-11-03", "pago")
	bia := m.cliente(t, "a", "Bia", "acompanhar", nil)
	m.recebimento(t, "a", bia, "2020-11-01", "cancelado") // cancelado: fora
	caio := m.cliente(t, "a", "Caio", "concluido", nil)   // pasta encerrada, sem recebimento
	m.cliente(t, "a", "Duda", "acompanhar", nil)          // nem benefício nem pasta encerrada
	eva := m.cliente(t, "b", "Eva", "concluido", nil)
	m.recebimento(t, "b", eva, "2024-11-03", "pago")
	s := m.sessoes["a"]
	s.UsuarioID = m.usuario(t, "a")
	m.sessoes["a"] = s

	var p PainelPosVenda
	if st := m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda", "", &p); st != http.StatusOK {
		t.Fatalf("GET = %d", st)
	}
	confereBeneficio(t, p, "Ana:beneficio", "Caio:pasta_encerrada")
	if v := p.Beneficio[0].ValorMensalCentavos; v == nil || *v != 151800 {
		t.Errorf("valor mensal da Ana = %v, quero 151800", v)
	}
	marco := "marco:" + rAna.String() + ":2"
	confereMarcos(t, p, marco)
	if p.Marcos[0].Dias != 5 || p.Marcos[0].Data != "2026-11-03" {
		t.Errorf("marco = %+v, quero em 5 dias, 03/11", p.Marcos[0])
	}

	for _, c := range []string{
		`{"clienteId":"` + caio.String() + `","motivo":"beneficio","ocasiao":"beneficio:2026-S2"}`,
		`{"clienteId":"` + ana.String() + `","motivo":"marco","ocasiao":"` + marco + `"}`,
	} {
		if st := m.pedir(t, "a", http.MethodPost, "/v1/bi/pos-venda/contatos", c, nil); st != http.StatusCreated {
			t.Fatalf("registrar %s = %d", c, st)
		}
	}
	m.pedir(t, "a", http.MethodGet, "/v1/bi/pos-venda", "", &p)
	confereBeneficio(t, p, "Ana:beneficio")
	confereMarcos(t, p)
	if p.Beneficio[0].UltimoContato == nil {
		t.Errorf("último contato da Ana deve vir do registro do marco")
	}

	m.pedir(t, "b", http.MethodGet, "/v1/bi/pos-venda", "", &p)
	confereBeneficio(t, p, "Eva:beneficio")
	if len(p.Marcos) != 1 || p.Marcos[0].Nome != "Eva" {
		t.Errorf("escritório b: marcos = %+v; quero só a Eva", p.Marcos)
	}
}

// confereBeneficio quer a lista na ordem, cada item como "nome:origem", com a ocasião do semestre (S2 de 2026).
func confereBeneficio(t *testing.T, p PainelPosVenda, quero ...string) {
	t.Helper()
	got := make([]string, 0, len(p.Beneficio))
	for _, b := range p.Beneficio {
		got = append(got, b.Nome+":"+b.Origem)
		if b.Ocasiao != "beneficio:2026-S2" {
			t.Errorf("%s: ocasião %s, quero beneficio:2026-S2", b.Nome, b.Ocasiao)
		}
	}
	if !slices.Equal(got, quero) {
		t.Fatalf("benefício = %v, quero %v", got, quero)
	}
}

func confereMarcos(t *testing.T, p PainelPosVenda, quero ...string) {
	t.Helper()
	got := make([]string, 0, len(p.Marcos))
	for _, mc := range p.Marcos {
		got = append(got, mc.Ocasiao)
	}
	if !slices.Equal(got, quero) {
		t.Fatalf("marcos = %v, quero %v", got, quero)
	}
}
