package funil

import (
	"context"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/plataforma/servidor"
)

// Spec 036-C: parecer guardado por última mensagem, sem conversa, falha do modelo, teto, 401 e tenant.

const parecerOK = `{"resumo":"Pediu ajuda com a aposentadoria.","emQuePe":"Primeiro contato","oQueFalta":"Documentos",
"pontosDeAtencao":[],"etapaSugerida":{"chave":"qualificacao","porque":"Já explicou o caso"},"dicas":["Pedir o CNIS"],
"mensagemSugerida":"Olá! Pode nos mandar o CNIS?","quandoFalar":"agora","limitacao":"Só li o texto"}`

// semCadastro é o escritório sem agente de Atendimento publicado.
func semCadastro(context.Context, pgtype.UUID) (string, error) { return "", nil }

// comParecer troca o handler da mesa pelas rotas do parecer, com o modelo falso e o teto pedido.
func (m *mesa) comParecer(t *testing.T, modelo ia.Modelo, estourado bool) {
	t.Helper()
	m.comParecerECadastro(t, modelo, estourado, semCadastro)
}

func (m *mesa) comParecerECadastro(t *testing.T, modelo ia.Modelo, estourado bool, cadastro Cadastro) {
	t.Helper()
	teto := Teto{
		Estourado: func(context.Context, pgtype.UUID) bool { return estourado },
		Somar:     func(context.Context, pgtype.UUID, float64) {},
	}
	m.h = servidor.New(m.pool, "teste", RotasParecer(m.sessoes, NovoParecerista(m.pool, modelo, teto, cadastro))...)
}

func (m mesa) mensagemNova(t *testing.T, token, contato, texto string) {
	t.Helper()
	m.inserir(t, `INSERT INTO mensagens (tenant_id, conversa_id, canal, id_externo, direcao, tipo, conteudo, status, enviada_em)
		SELECT $1, id, 'whatsapp', uuidv7()::text, 'entrada', 'text', jsonb_build_object('text', jsonb_build_object('body', $3::text)),
		'recebida', now() + interval '1 minute' FROM conversas WHERE tenant_id = $1 AND contato_id = $2::uuid RETURNING id`,
		m.tenant[token], contato, texto)
}

// pareceresGuardados conta só os do escritório a: o banco de teste é compartilhado com os outros testes.
func (m mesa) pareceresGuardados(t *testing.T) int {
	t.Helper()
	var n int
	if err := m.pool.QueryRow(t.Context(), `SELECT count(*) FROM pareceres_contato WHERE tenant_id = $1`, m.tenant["a"]).Scan(&n); err != nil {
		t.Fatal(err)
	}
	return n
}

// Itens 21, 23 e 25: abrir de novo sem mensagem nova não chama o modelo; mensagem nova invalida; etapa desligada some.
func TestParecer_Cache(t *testing.T) {
	m := novaMesa(t)
	falso := iateste.Novo(iateste.Texto(parecerOK), iateste.Texto(parecerOK))
	m.comParecer(t, falso, false)
	c := m.conversando(t, "a", "Maria", "5511999990001", "Quero me aposentar")
	caminho := "/v1/contatos/" + c + "/parecer"
	st, d := m.pedir(t, "a", http.MethodGet, caminho, "")
	p, _ := d["parecer"].(map[string]any)
	if st != http.StatusOK || d["estado"] != EstadoPronto || p["etapaSugerida"] == nil || d["conversaId"] == "" {
		t.Fatalf("primeira abertura = %d %v", st, d)
	}
	if st, d = m.pedir(t, "a", http.MethodGet, caminho, ""); st != http.StatusOK || d["estado"] != EstadoPronto || len(falso.Pedidos()) != 1 {
		t.Fatalf("segunda abertura = %d %v, chamadas %d (quero 1)", st, d, len(falso.Pedidos()))
	}
	m.mensagemNova(t, "a", c, "Mandei o documento")
	if _, err := m.pool.Exec(t.Context(), `UPDATE etapas_funil SET ativa = false WHERE tenant_id = $1 AND chave = 'qualificacao'`, m.tenant["a"]); err != nil {
		t.Fatal(err)
	}
	_, d = m.pedir(t, "a", http.MethodGet, caminho, "")
	if p, _ := d["parecer"].(map[string]any); len(falso.Pedidos()) != 2 || p == nil || p["etapaSugerida"] != nil {
		t.Errorf("mensagem nova = %v, chamadas %d (quero 2 e sem etapa desligada)", d, len(falso.Pedidos()))
	}
	if n := m.pareceresGuardados(t); n != 2 {
		t.Errorf("guardados = %d, quero 2", n)
	}
}

// Item 22: sem mensagem nenhuma, não chama o modelo.
func TestParecer_SemConversa(t *testing.T) {
	m := novaMesa(t)
	falso := iateste.Novo()
	m.comParecer(t, falso, false)
	c := m.inserir(t, `INSERT INTO contatos (tenant_id, canal, id_externo, nome) VALUES ($1, 'whatsapp', '5511999990002', 'João') RETURNING id`, m.tenant["a"])
	st, d := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+c.String()+"/parecer", "")
	if st != http.StatusOK || d["estado"] != EstadoSemConversa || len(falso.Pedidos()) != 0 {
		t.Errorf("sem conversa = %d %v, chamadas %d", st, d, len(falso.Pedidos()))
	}
}

// Itens 28 e 29: provedor fora, formato inválido e teto estourado viram sem_parecer e nada é guardado.
func TestParecer_Falhas(t *testing.T) {
	casos := []struct {
		nome      string
		passo     []iateste.Passo
		estourado bool
		chamadas  int
	}{
		{"fora do ar", []iateste.Passo{iateste.Falha(ia.ErrIndisponivel)}, false, 1},
		{"formato", []iateste.Passo{iateste.Texto("não sei")}, false, 1},
		{"teto", nil, true, 0},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			m := novaMesa(t)
			falso := iateste.Novo(tc.passo...)
			m.comParecer(t, falso, tc.estourado)
			c := m.conversando(t, "a", "Maria", "5511999990001", "Oi")
			st, d := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+c+"/parecer", "")
			if st != http.StatusOK || d["estado"] != EstadoSemParecer || d["motivo"] == "" || len(falso.Pedidos()) != tc.chamadas {
				t.Errorf("= %d %v, chamadas %d", st, d, len(falso.Pedidos()))
			}
			if n := m.pareceresGuardados(t); n != 0 {
				t.Errorf("guardados = %d, quero 0", n)
			}
		})
	}
}

// Item 12: o A não lê o parecer do contato do B; sem sessão, 401.
func TestParecer_TenantE401(t *testing.T) {
	m := novaMesa(t)
	falso := iateste.Novo()
	m.comParecer(t, falso, false)
	doB := m.conversando(t, "b", "Do B", "5511999990009", "Oi")
	if st, _ := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+doB+"/parecer", ""); st != http.StatusNotFound || len(falso.Pedidos()) != 0 {
		t.Errorf("A lendo o B = %d, quero 404 sem chamar o modelo", st)
	}
	if st, _ := m.pedir(t, "", http.MethodGet, "/v1/contatos/"+doB+"/parecer", ""); st != http.StatusUnauthorized {
		t.Errorf("sem sessão = %d, quero 401", st)
	}
}

// Item 24: o público e a área vêm do cadastro do Atendimento (029); sem cadastro, só a instrução genérica.
func TestParecer_Cadastro(t *testing.T) {
	casos := []struct{ nome, cadastro, quero string }{
		{"com cadastro", "Advocacia previdenciária no interior da Bahia", cabecaCadastro + "Advocacia previdenciária no interior da Bahia"},
		{"sem cadastro", "", ""},
	}
	for _, tc := range casos {
		t.Run(tc.nome, func(t *testing.T) {
			m := novaMesa(t)
			falso := iateste.Novo(iateste.Texto(parecerOK))
			m.comParecerECadastro(t, falso, false, func(context.Context, pgtype.UUID) (string, error) { return tc.cadastro, nil })
			c := m.conversando(t, "a", "Maria", "5511999990001", "Oi")
			if st, d := m.pedir(t, "a", http.MethodGet, "/v1/contatos/"+c+"/parecer", ""); st != http.StatusOK || d["estado"] != EstadoPronto {
				t.Fatalf("= %d %v", st, d)
			}
			p := falso.Pedidos()
			if len(p) != 1 || p[0].Volatil != tc.quero || p[0].Estavel != instrucaoParecer {
				t.Errorf("pedido = %+v, quero Volatil %q", p, tc.quero)
			}
		})
	}
}
