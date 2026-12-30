package painel

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// contatoDe cria o contato ligado à pasta; o banco só deixa uma (0069).
func (m *mesaOperacao) contatoDe(t *testing.T, nome string, pasta pgtype.UUID) pgtype.UUID {
	t.Helper()
	id := inserir(t, m.pool, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', uuidv7()::text, $2) RETURNING id`, m.a, nome)
	inserir(t, m.pool, `INSERT INTO clientes_contatos (tenant_id, cliente_id, contato_id) VALUES ($1, $2, $3) RETURNING cliente_id`, m.a, pasta, id)
	return id
}

// Spec 116, item 22: o processo, o prazo e a tarefa concluída de um cliente só dizem de quem é a leitura; de dois clientes, não. O processo
// sem contato e o que tem audiência de outro cliente não são de ninguém, tenha ele outro motivo ou não.
func TestOperacao_AlvoDoProcessoEDaConcluida(t *testing.T) {
	m := novaMesaOperacao(t)
	ana := m.sessoes["ana"].UsuarioID
	jandira, ivo := m.pasta(t, m.a, "Jandira Umbuzeiro", ana, nil, false), m.pasta(t, m.a, "Ivo Juazeiro", ana, nil, false)
	contatoDela, contatoDele := m.contatoDe(t, "Jandira", jandira), m.contatoDe(t, "Ivo", ivo)
	processo := func(numero string, contato any, dias int, prazo any, audienciasDe ...pgtype.UUID) {
		id := m.processo(t, m.a, numero, contato, dias, prazo)
		for i, c := range audienciasDe {
			m.audiencia(t, c, id, m.agora.AddDate(0, 0, i+2), ana)
		}
	}
	const dela, semContato, outraAudiencia, duasAudiencias, soAudiencia = "50010010120265050001", "50010030320265050003",
		"50010040420265050004", "50010050520265050005", "50010060620265050006"
	processo(dela, contatoDela, 40, -1, jandira)
	processo(semContato, nil, 40, -1, jandira)
	processo(outraAudiencia, contatoDele, 40, -1, jandira)
	processo(duasAudiencias, contatoDele, 2, nil, ivo, jandira)
	processo(soAudiencia, contatoDele, 2, nil, jandira)
	m.tarefaAberta(t, m.a, "Protocolar o pedido", ana, jandira, nil, "concluida")
	m.tarefaAberta(t, m.a, "Protocolar a réplica", ana, ivo, nil, "concluida")
	for _, c := range []struct {
		assunto, termo string
		quer           pgtype.UUID
	}{
		{OperacaoProcessos, dela, jandira}, {OperacaoPrazos, dela, jandira}, {OperacaoHoje, dela, jandira}, {OperacaoRiscos, dela, jandira},
		{OperacaoCarteira, dela, jandira}, {OperacaoResponsavel, dela, jandira}, {OperacaoResponsavel, "jandira", jandira},
		{OperacaoResponsavel, "pedido", jandira}, {OperacaoResponsavel, "réplica", ivo}, {OperacaoResponsavel, "protocolar", pgtype.UUID{}},
		{OperacaoProcessos, "", pgtype.UUID{}}, {OperacaoPrazos, "", pgtype.UUID{}}, {OperacaoCarteira, "", pgtype.UUID{}},
		{OperacaoProcessos, semContato, pgtype.UUID{}}, {OperacaoCarteira, semContato, pgtype.UUID{}},
		{OperacaoProcessos, outraAudiencia, pgtype.UUID{}}, {OperacaoHoje, outraAudiencia, ivo}, {OperacaoProcessos, duasAudiencias, pgtype.UUID{}},
		{OperacaoProcessos, soAudiencia, pgtype.UUID{}},
	} {
		v, itens := m.ver(t, "admin", c.assunto, "", c.termo), 0
		for _, p := range v.Partes {
			itens += len(p.Itens)
		}
		if _, id := v.AlvoDaConsulta(); id != c.quer.String() || itens == 0 {
			t.Errorf("%s %q é de %q, quero %q; %+v", c.assunto, c.termo, id, c.quer, v.Partes)
		}
	}
}

// Spec 115, item 15: na carteira e no responsável o termo também acha o processo pelo nome da pasta do cliente, como a tela dos processos.
func TestOperacao_ProcessoPeloNomeDaPasta(t *testing.T) {
	m := novaMesaOperacao(t)
	jandira := m.pasta(t, m.a, "Jandira Umbuzeiro", m.sessoes["ana"].UsuarioID, nil, false)
	m.processo(t, m.a, "50010010120265050001", m.contatoDe(t, "Filha dela", jandira), 2, nil)
	m.processo(t, m.a, "50010020220265050002", nil, 2, nil)
	conferirNomes(t, "carteira", m.ver(t, "admin", OperacaoCarteira, "", "jandira").parte(t, leituraAtivos).Itens, "5001001-01.2026.5.05.0001")
	conferirNomes(t, "responsável", m.ver(t, "admin", OperacaoResponsavel, "", "jandira").parte(t, "processos").Itens, "5001001-01.2026.5.05.0001")
}

// Spec 116, item 21: a senha escrita no título, na pendência ou no nome do documento não sai em assunto nenhum, nem partida pelo corte do
// título comprido.
func TestOperacao_SemSenha(t *testing.T) {
	m := novaMesaOperacao(t)
	ana, ontem := m.sessoes["ana"].UsuarioID, m.agora.AddDate(0, 0, -1)
	jandira := m.pasta(t, m.a, "Jandira Umbuzeiro", ana, nil, false)
	m.pendenciaDe(t, m.a, jandira, "outro", "Entrar no gov.br com a senha: abacate-123", 3, false)
	m.itemBarema(t, m.a, jandira, "Senha do gov.br: abacate-123", 1, "pendente")
	m.audiencia(t, jandira, pgtype.UUID{}, m.agora.AddDate(0, 0, 3), ana)
	for _, titulo := range []string{"Entrar no gov.br, senha: abacate-123", "Entrar " + strings.Repeat("no gov.br ", 14) + "abacate-123 é a senha"} {
		m.tarefaCom(t, m.a, titulo, ana, "alta", ontem, m.agora.Add(-90*24*time.Hour))
		m.tarefaAberta(t, m.a, titulo, ana, jandira, nil, "concluida")
	}
	for assunto, termo := range map[string]string{OperacaoAtrasadas: "", OperacaoPrioritarias: "", OperacaoParadas: "", OperacaoHoje: "", OperacaoRiscos: "",
		OperacaoPrazos: "", OperacaoCarteira: "", OperacaoPendencias: "", OperacaoDocumentos: "", OperacaoResponsavel: "entrar"} {
		saiu, err := json.Marshal(m.ver(t, "admin", assunto, "todos", termo))
		if err != nil {
			t.Fatal(err)
		}
		if s := string(saiu); !strings.Contains(s, "gov.br") || strings.Contains(s, "abac") {
			t.Errorf("%s: %s", assunto, s)
		}
	}
}
