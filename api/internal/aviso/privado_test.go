package aviso

import (
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/servidor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Aviso guardado com o título da tarefa de espaço privado: só quem vê a tarefa lê o corpo, e o cartão continua.

type cenarioPrivado struct {
	cenario
	privada, aberta, semLista, apagada pgtype.UUID
}

func (c cenario) inserir(sql string, args ...any) pgtype.UUID {
	c.t.Helper()
	var id pgtype.UUID
	if err := c.pool.QueryRow(c.t.Context(), sql, args...).Scan(&id); err != nil {
		c.t.Fatal(err)
	}
	return id
}

// tarefaEm cria a tarefa numa lista nova do espaço dado; espaço inválido é tarefa sem lista.
func (c cenario) tarefaEm(espaco, responsavel pgtype.UUID) pgtype.UUID {
	c.t.Helper()
	var lista pgtype.UUID
	if espaco.Valid {
		lista = c.inserir(`INSERT INTO listas (tenant_id, espaco_id, nome, ordem) VALUES ($1, $2, 'L', 'a') RETURNING id`, c.tenantA, espaco)
	}
	return c.inserir(`INSERT INTO tarefas (tenant_id, descricao, origem, responsavel_id, lista_id)
		VALUES ($1, 'T', 'pessoa', $2, $3) RETURNING id`, c.tenantA, responsavel, lista)
}

func novoCenarioPrivado(t *testing.T) cenarioPrivado {
	t.Helper()
	c := cenarioPrivado{cenario: novoCenario(t)}
	s := sessoesFalsas{"outro-tenant": {TenantID: c.inserir(`INSERT INTO tenants (nome) VALUES ('B') RETURNING id`), Papel: sessao.Admin}}
	for nome, papel := range map[string]sessao.Papel{"admin": sessao.Admin, "gestor": sessao.Gestor, "membro": sessao.Atendente,
		"responsavel": sessao.Atendente, "fora": sessao.Atendente} {
		s[nome] = sessao.Identidade{TenantID: c.tenantA, Papel: papel, UsuarioID: c.inserir(`INSERT INTO usuarios
			(tenant_id, email, nome, papel, senha_hash) VALUES ($1, uuidv7() || '@teste.local', $2, $3, 'x') RETURNING id`, c.tenantA, nome, string(papel))}
	}
	espaco := func(privado bool) pgtype.UUID {
		return c.inserir(`INSERT INTO espacos (tenant_id, nome, ordem, privado) VALUES ($1, 'E', 'a', $2) RETURNING id`, c.tenantA, privado)
	}
	sigilo := espaco(true)
	c.inserir(`INSERT INTO espacos_membros (tenant_id, espaco_id, usuario_id) VALUES ($1, $2, $3) RETURNING espaco_id`,
		c.tenantA, sigilo, s["membro"].UsuarioID)
	resp := s["responsavel"].UsuarioID
	c.privada, c.aberta, c.semLista = c.tarefaEm(sigilo, resp), c.tarefaEm(espaco(false), resp), c.tarefaEm(pgtype.UUID{}, resp)
	c.apagada = c.inserir(`SELECT uuidv7()`)
	c.h = servidor.New(c.pool, "teste", Rotas(s, c.pool)...)
	return c
}

// gravar põe o aviso como a versão antiga deixou no banco.
func (c cenarioPrivado) gravar(tipo Tipo, refTipo any, ref pgtype.UUID, corpo string) pgtype.UUID {
	c.t.Helper()
	return c.inserir(`INSERT INTO avisos (tenant_id, tipo, gravidade, titulo, corpo, ref_tipo, ref_id)
		VALUES ($1, $2, 'critico', 'Tarefa', $3, $4, $5) RETURNING id`, c.tenantA, string(tipo), corpo, refTipo, ref)
}

func TestAvisoAntigoDeTarefaPrivadaSoQuemVeLeOCorpo(t *testing.T) {
	c := novoCenarioPrivado(t)
	c.gravar(TarefaFatal, "tarefa", c.privada, "SIGILO-FATAL Responsável: Ana.")
	c.gravar(TarefaParada, nil, c.privada, "SIGILO-PARADA")
	c.gravar("tipo_antigo", "tarefa", c.privada, "SIGILO-ANTIGO")
	c.gravar(TarefaFatal, "tarefa", c.apagada, "APAGADA")
	c.gravar(TarefaFatal, "tarefa", pgtype.UUID{}, "SEM-REF")
	c.gravar(TarefaFatal, "tarefa", c.aberta, "TITULO-ABERTO")
	c.gravar(TarefaFatal, "tarefa", c.semLista, "TITULO-SEM-LISTA")
	c.gravar(ConexaoCaiu, "canal", c.privada, "OUTRO-ASSUNTO")
	comuns := []string{"TITULO-ABERTO", "TITULO-SEM-LISTA", "OUTRO-ASSUNTO"}
	privados := []string{"SIGILO-FATAL", "SIGILO-PARADA", "SIGILO-ANTIGO"}
	sumidos := []string{"APAGADA", "SEM-REF"}
	for _, resolvidos := range []bool{false, true} {
		status := "aberto"
		if resolvidos {
			status = "resolvido"
			if _, err := c.pool.Exec(t.Context(), `UPDATE avisos SET status = 'resolvido', resolvido_em = now() WHERE tenant_id = $1`, c.tenantA); err != nil {
				t.Fatal(err)
			}
		}
		for quem, ve := range map[string][2]bool{"admin": {true, true}, "gestor": {true, true}, "membro": {true, false},
			"responsavel": {false, false}, "fora": {false, false}} {
			var l lista
			if n := c.pedir(http.MethodGet, "/v1/avisos?status="+status, quem, "", &l); n != http.StatusOK || len(l.Itens) != 8 {
				t.Fatalf("%s %s: %d com %d cartões, quero 8", quem, status, n, len(l.Itens))
			}
			var corpos strings.Builder
			for _, a := range l.Itens {
				corpos.WriteString(a.Corpo + "\n")
			}
			conferirTextos(t, quem+" "+status, corpos.String(), comuns, true)
			conferirTextos(t, quem+" "+status, corpos.String(), privados, ve[0])
			conferirTextos(t, quem+" "+status, corpos.String(), sumidos, ve[1])
		}
	}
	var l lista
	if c.pedir(http.MethodGet, "/v1/avisos", "outro-tenant", "", &l); len(l.Itens) != 0 {
		t.Fatalf("outro tenant vê %+v", l.Itens)
	}
}

func conferirTextos(t *testing.T, quem, tudo string, textos []string, ve bool) {
	t.Helper()
	for _, x := range textos {
		if strings.Contains(tudo, x) != ve {
			t.Errorf("%s: %q visível = %v, quero %v", quem, x, !ve, ve)
		}
	}
}

// Resolver, reabrir e repetir o pedido devolvem o aviso: o corpo segue a mesma regra e o banco guarda o texto.
func TestMudarAvisoDeTarefaPrivadaNaoDevolveOCorpo(t *testing.T) {
	c := novoCenarioPrivado(t)
	id := c.gravar(TarefaFatal, "tarefa", c.privada, "SIGILO")
	for _, p := range []struct {
		quem, status string
		ve           bool
	}{{"responsavel", "resolvido", false}, {"responsavel", "resolvido", false}, {"fora", "aberto", false},
		{"membro", "resolvido", true}, {"gestor", "resolvido", true}, {"admin", "aberto", true}} {
		var a Aviso
		if n := c.pedir(http.MethodPatch, "/v1/avisos/"+id.String(), p.quem, `{"status":"`+p.status+`"}`, &a); n != http.StatusOK ||
			a.Status != p.status || (a.Corpo == "SIGILO") != p.ve {
			t.Errorf("%s %s = %d %+v, quero ver o corpo = %v", p.quem, p.status, n, a, p.ve)
		}
	}
	var corpo string
	if err := c.pool.QueryRow(t.Context(), `SELECT corpo FROM avisos WHERE id = $1`, id).Scan(&corpo); err != nil || corpo != "SIGILO" {
		t.Fatalf("o aviso guardado mudou: %q %v", corpo, err)
	}
	if n := c.pedir(http.MethodPatch, "/v1/avisos/"+id.String(), "outro-tenant", `{"status":"resolvido"}`, nil); n != http.StatusNotFound {
		t.Fatalf("outro tenant = %d, quero 404", n)
	}
}
