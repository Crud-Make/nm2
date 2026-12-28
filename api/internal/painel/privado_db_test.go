package painel

import (
	"context"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Responsável sem acesso ao espaço privado: a linha, o prazo e a contagem ficam; título, cliente, CNJ e área somem.

const tituloQueroOculto = "Tarefa de espaço privado: peça acesso ao gestor"

// segredos são os textos da tarefa privada que só quem vê o espaço lê.
var segredos = []string{"SIGILO-TITULO", "SIGILO-CLIENTE", "SIGILO-AREA", "9999999"}

type mesaPrivada struct {
	mesaLembretes
	privada, espaco pgtype.UUID
}

// novaMesaPrivada: cada pessoa (exceto a de fora) é responsável por uma tarefa atrasada do espaço privado, uma do aberto e
// uma sem lista.
func novaMesaPrivada(t *testing.T) mesaPrivada {
	t.Helper()
	m := mesaPrivada{mesaLembretes: novaMesaLembretes(t)}
	a := m.sessoes["admin"].TenantID
	for nome, papel := range map[string]sessao.Papel{"gestor": sessao.Gestor, "membro": sessao.Atendente,
		"responsavel": sessao.Atendente, "fora": sessao.Atendente} {
		m.sessoes[nome] = sessao.Identidade{TenantID: a, Papel: papel, UsuarioID: inserir(t, m.pool, `INSERT INTO usuarios
			(tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7()::text || '@teste.local', $2, $3, 'x') RETURNING id`, a, nome, string(papel))}
	}
	lista := func(privado bool) (espaco, id pgtype.UUID) {
		espaco = inserir(t, m.pool, `INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'E', 'a', $2) RETURNING id`, a, privado)
		return espaco, inserir(t, m.pool, `INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'L', 'a') RETURNING id`, a, espaco)
	}
	sigilo, listaPriv := lista(true)
	_, listaAberta := lista(false)
	inserir(t, m.pool, `INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3) RETURNING espaco_id`,
		a, sigilo, m.sessoes["membro"].UsuarioID)
	cliente := inserir(t, m.pool, `INSERT INTO clientes (tenant_id, nome, area) VALUES ($1, 'SIGILO-CLIENTE', 'SIGILO-AREA') RETURNING id`, a)
	processo := inserir(t, m.pool, `INSERT INTO processos (tenant_id, numero_cnj) VALUES ($1, '99999991220268260100') RETURNING id`, a)
	tarefa := func(titulo string, lista, resp, cliente, processo pgtype.UUID) pgtype.UUID {
		return inserir(t, m.pool, `INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, lista_id, cliente_id, processo_id, prazo)
			VALUES ($1, $2, 'pessoa', $3, $4, $5, $6, now() - interval '1 day') RETURNING id`, a, titulo, resp, lista, cliente, processo)
	}
	for _, quem := range []string{"admin", "gestor", "membro", "responsavel"} {
		resp := m.sessoes[quem].UsuarioID
		m.privada = tarefa("SIGILO-TITULO", listaPriv, resp, cliente, processo)
		tarefa("Tarefa aberta", listaAberta, resp, pgtype.UUID{}, pgtype.UUID{})
		tarefa("Tarefa sem lista", pgtype.UUID{}, resp, pgtype.UUID{}, pgtype.UUID{})
	}
	m.espaco = sigilo
	m.h = servidor.New(m.pool, "teste", append(Rotas(m.sessoes, m.pool, nomesVazios), RotasInformes(m.sessoes, m.pool)...)...)
	return m
}

func nomesVazios(context.Context, pgtype.UUID, []pgtype.UUID) (map[pgtype.UUID]string, error) {
	return map[pgtype.UUID]string{}, nil
}

// papeisPrivados diz quem lê o título; a de fora e a do outro tenant não têm linha nenhuma.
var papeisPrivados = []struct {
	quem     string
	temLinha bool
	ve       bool
}{{"admin", true, true}, {"gestor", true, true}, {"membro", true, true}, {"responsavel", true, false}, {"fora", false, false},
	{"outro", false, false}}

func conferirPrivado(t *testing.T, onde, corpo string, temLinha, ve bool) {
	t.Helper()
	for _, s := range segredos {
		if !ve && strings.Contains(corpo, s) {
			t.Errorf("%s vazou %q: %s", onde, s, corpo)
		}
	}
	if strings.Contains(corpo, "SIGILO-TITULO") != ve || strings.Contains(corpo, tituloQueroOculto) != (temLinha && !ve) {
		t.Errorf("%s: título visível deveria ser %v: %s", onde, ve, corpo)
	}
	for _, s := range []string{"Tarefa aberta", "Tarefa sem lista"} {
		if strings.Contains(corpo, s) != temLinha {
			t.Errorf("%s: %q deveria aparecer = %v", onde, s, temLinha)
		}
	}
}

func TestPaineisMascaramTarefaPrivadaDoResponsavelSemAcesso(t *testing.T) {
	m := novaMesaPrivada(t)
	for _, c := range papeisPrivados {
		for _, caminho := range []string{"/v1/painel/juridico", "/v1/painel/semana", "/v1/painel/pendencias-equipe"} {
			rec := m.pedir(t, c.quem, http.MethodGet, caminho, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s = %d", c.quem, caminho, rec.Code)
			}
			conferirPrivado(t, c.quem+" "+caminho, rec.Body.String(), c.temLinha, c.ve)
		}
	}
	if rec := m.pedir(t, "", http.MethodGet, "/v1/painel/semana", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("sem sessão = %d", rec.Code)
	}
}

// O prazo fatal do responsável sem acesso continua contado e na lista, com o id e o prazo.
func TestTarefaMascaradaMantemPrazoEContagem(t *testing.T) {
	m := novaMesaPrivada(t)
	quem := m.sessoes["responsavel"]
	p, err := VerJuridico(t.Context(), m.pool, nomesVazios, quem, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if p.Contadores != (Contadores{Pendentes: 3, PrazoFatal: 3}) || len(p.Tarefas) != 3 || len(p.MinhasPendentes) != 3 {
		t.Fatalf("contagem mudou: %+v lista %d pendentes %d", p.Contadores, len(p.Tarefas), len(p.MinhasPendentes))
	}
	i := slices.IndexFunc(p.Tarefas, func(x TarefaDoPainel) bool { return x.TarefaID == m.privada.String() })
	if i < 0 || p.Tarefas[i].Prazo == nil {
		t.Fatalf("a tarefa privada sumiu ou perdeu o prazo: %+v", p.Tarefas)
	}
	quero := TarefaDoPainel{TarefaID: m.privada.String(), Titulo: tituloQueroOculto, Prazo: p.Tarefas[i].Prazo, Status: "pendente", PrazoFatal: true}
	if p.Tarefas[i] != quero {
		t.Errorf("mascarada = %+v, quero %+v", p.Tarefas[i], quero)
	}
	s, err := VerSemana(t.Context(), m.pool, quem, time.Now())
	if err != nil || s.Fazer.Atrasadas != 3 || len(s.Fazer.Tarefas) != 3 {
		t.Fatalf("semana = %+v %v", s.Fazer, err)
	}
}

func TestPendenciaMascaradaMantemPrazoEContagem(t *testing.T) {
	m := novaMesaPrivada(t)
	pes := m.pendenciasDe(t, "responsavel")[0]
	i := slices.IndexFunc(pes.Itens, func(it ItemPendente) bool { return it.ID == m.privada })
	if pes.Total != 3 || pes.Fatais != 3 || i < 0 {
		t.Fatalf("pendências = %+v", pes)
	}
	if it := pes.Itens[i]; it.Titulo != tituloQueroOculto || it.Prazo == nil || !it.Fatal || it.ClienteID != nil || it.ClienteNome != "" {
		t.Errorf("pendência mascarada = %+v", it)
	}
}

func resumidorDe(m mesaPrivada, falso *iateste.Falso) *Resumidor {
	return &Resumidor{Banco: m.pool, Nomes: nomesVazios, Modelo: falso, TemChave: func(context.Context) bool { return true },
		Teto: func(context.Context, sessao.Identidade) bool { return false }, Somar: func(context.Context, sessao.Identidade, float64) {}}
}

func TestResumoDoDiaMandaATarefaPrivadaMascarada(t *testing.T) {
	m := novaMesaPrivada(t)
	for _, c := range papeisPrivados {
		falso := iateste.Novo(iateste.Texto("Resumo."))
		if _, err := resumidorDe(m, falso).Ver(t.Context(), m.sessoes[c.quem], false); err != nil {
			t.Fatal(err)
		}
		conferirPrivado(t, "resumo do dia de "+c.quem, falso.Pedidos()[0].Mensagens[0].Texto, c.temLinha, c.ve)
	}
}

// O resumo do dia já guardado cita a tarefa: quem perdeu o acesso ao espaço não o recebe de novo.
func TestResumoDoDiaGuardadoNaoValeDepoisDePerderOAcesso(t *testing.T) {
	m := novaMesaPrivada(t)
	falso := iateste.Novo(iateste.Texto("Cita SIGILO-TITULO."), iateste.Texto("Novo."))
	r := resumidorDe(m, falso)
	membro := m.sessoes["membro"]
	for _, quero := range []string{"Cita SIGILO-TITULO.", "Cita SIGILO-TITULO.", "Novo.", "Novo."} {
		if quero == "Novo." {
			if _, err := m.pool.Exec(t.Context(), `DELETE FROM espacos_membros WHERE tenant_id = $1 AND espaco_id = $2`, membro.TenantID, m.espaco); err != nil {
				t.Fatal(err)
			}
		}
		if v, err := r.Ver(t.Context(), membro, false); err != nil || v.Texto != quero {
			t.Fatalf("resumo = %+v %v, quero %q", v, err, quero)
		}
	}
	if len(falso.Pedidos()) != 2 {
		t.Fatalf("chamadas à IA = %d, quero 2", len(falso.Pedidos()))
	}
}

// O aviso antigo entra no painel jurídico (tela e ferramenta do Caco) com o corpo neutro para quem não vê a tarefa.
func TestPainelJuridicoMascaraOAvisoAntigo(t *testing.T) {
	m := novaMesaPrivada(t)
	inserir(t, m.pool, `INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
		VALUES ($1, 'tarefa_fatal', 'critico', 'Tarefa', 'SIGILO-AVISO', 'tarefa', $2) RETURNING id`, m.sessoes["admin"].TenantID, m.privada)
	for quem, ve := range map[string]bool{"admin": true, "gestor": true, "membro": true, "responsavel": false, "fora": false} {
		p, err := VerJuridico(t.Context(), m.pool, nomesVazios, m.sessoes[quem], time.Now())
		if err != nil {
			t.Fatal(err)
		}
		b, _ := json.Marshal(p.Avisos)
		if p.AvisosAbertos != 1 || len(p.Avisos) != 1 || strings.Contains(string(b), "SIGILO-AVISO") != ve {
			t.Errorf("%s vê %s", quem, b)
		}
	}
}
