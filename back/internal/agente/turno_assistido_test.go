package agente

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/back/internal/usuario"
)

// Spec 053: o modo assistido contra o Postgres, com o falso da IA e da Meta.

// assistido liga o modo no Atendimento e devolve o módulo da tela, com o mesmo turno, e alguém da equipe.
func (c *cenario) assistido(t *testing.T) (*Modulo, pgtype.UUID) {
	t.Helper()
	c.exec(t, `UPDATE agentes SET modo_assistido = true WHERE tenant_id = $1 AND papel = 'atendimento'`, c.tenant)
	m := New(Montagem{Pool: c.pool, Nicho: nichoDeTeste, Turno: c.turno, Nomes: usuario.New(c.pool).Nomes,
		CanalConectado: func(context.Context, pgtype.UUID) (bool, error) { return true, nil }})
	return m, novoUsuario(t, c.pool, c.tenant, "Atendente")
}

func (c *cenario) pendente(t *testing.T, conv pgtype.UUID) RespostaPendente {
	t.Helper()
	p, err := VerRespostaPendente(t.Context(), c.pool, c.tenant, conv)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func (c *cenario) estados(t *testing.T, conv pgtype.UUID) []string {
	t.Helper()
	var es []string
	err := c.pool.QueryRow(t.Context(), `SELECT coalesce(array_agg(estado ORDER BY criado_em), '{}') FROM respostas_pendentes
		WHERE tenant_id = $1 AND conversa_id = $2`, c.tenant, conv).Scan(&es)
	if err != nil {
		t.Fatal(err)
	}
	return es
}

// Cenários 1 e 7: nada sai; as mensagens do turno viram um rascunho, uma por linha, e o turno fica aguardando.
func TestAssistido_RascunhoNaoEnvia(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "Bom dia!"), enviarTexto("2", "Como\nposso ajudar?")), iateste.Texto(""))
	c.assistido(t)
	conv := c.receber(t, "5511900005301", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); len(got) != 0 {
		t.Fatalf("enviou %q no modo assistido", got)
	}
	if p := c.pendente(t, conv); p.TextoOriginal != "Bom dia!\nComo posso ajudar?" || p.Estado != EstadoPendente {
		t.Errorf("rascunho = %+v", p)
	}
	if r := c.turnos(t, conv); len(r) != 1 || r[0].resultado != resultadoAguardando {
		t.Errorf("turno = %+v", r)
	}
	if n := c.jobs(t, "agente.fechamento", conv); n != 0 {
		t.Errorf("fechamento enfileirado antes da aprovação: %d", n)
	}
}

// Cenário 2: Enviar manda o texto do agente pelo envio da conversa, uma vez só, e o turno vira respondido.
func TestAssistido_EnviarMandaOTextoDoAgente(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "um"), enviarTexto("2", "dois")), iateste.Texto(""))
	m, quem := c.assistido(t)
	conv := c.receber(t, "5511900005302", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	p, err := m.EnviarRespostaPendente(t.Context(), c.fila, c.tenant, conv, quem)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"um", "dois"}) {
		t.Errorf("enviados = %q", got)
	}
	if p.Estado != EstadoEnviada || p.DecididoPor != quem {
		t.Errorf("decisão = %+v", p)
	}
	if r := c.turnos(t, conv); r[0].resultado != resultadoRespondeu {
		t.Errorf("turno = %+v", r)
	}
	if n := c.jobs(t, "agente.fechamento", conv); n != 1 {
		t.Errorf("fechamento enfileirado %d vezes, quero 1", n)
	}
	if _, err := m.EnviarRespostaPendente(t.Context(), c.fila, c.tenant, conv, quem); !errors.Is(err, ErrSemRespostaPendente) {
		t.Errorf("segundo envio = %v", err)
	}
	if got := c.meta.enviados(); len(got) != 2 {
		t.Errorf("o segundo clique reenviou: %q", got)
	}
}

// Cenário 3: o enviado é o editado; os dois textos ficam registrados.
func TestAssistido_EditarEnviaOEditado(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "original")), iateste.Texto(""))
	m, quem := c.assistido(t)
	conv := c.receber(t, "5511900005303", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := EditarRespostaPendente(t.Context(), c.pool, c.tenant, conv, "a\nb\nc\nd"); !errors.Is(err, ErrTextoDoRascunho) {
		t.Errorf("4 mensagens = %v, quero ErrTextoDoRascunho", err)
	}
	if _, err := EditarRespostaPendente(t.Context(), c.pool, c.tenant, conv, "editado"); err != nil {
		t.Fatal(err)
	}
	p, err := m.EnviarRespostaPendente(t.Context(), c.fila, c.tenant, conv, quem)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.meta.enviados(); !slices.Equal(got, []string{"editado"}) {
		t.Errorf("enviados = %q", got)
	}
	if p.Estado != EstadoEditadaEEnviada || p.TextoOriginal != "original" || p.TextoEditado != "editado" {
		t.Errorf("registro = %+v", p)
	}
}

// Cenário 4: Descartar não envia nada e o turno segue sem resposta.
func TestAssistido_DescartarNaoEnvia(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "texto")), iateste.Texto(""))
	_, quem := c.assistido(t)
	conv := c.receber(t, "5511900005304", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	p, err := DescartarRespostaPendente(t.Context(), c.pool, c.tenant, conv, quem)
	if err != nil {
		t.Fatal(err)
	}
	if p.Estado != EstadoDescartada || len(c.meta.enviados()) != 0 {
		t.Errorf("descarte = %+v, enviados %q", p, c.meta.enviados())
	}
	if r := c.turnos(t, conv); r[0].resultado != resultadoAguardando {
		t.Errorf("turno = %+v", r)
	}
}

// Cenário 6: o cliente escreve de novo; o turno novo descarta o rascunho antigo e deixa um só pendente.
func TestAssistido_TurnoNovoDescartaOAntigo(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "primeiro")), iateste.Texto(""),
		iateste.Chamadas(enviarTexto("2", "segundo")), iateste.Texto(""))
	c.assistido(t)
	conv := c.receber(t, "5511900005306", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	c.receber(t, "5511900005306", "alô?")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	if got := c.estados(t, conv); !slices.Equal(got, []string{EstadoDescartada, EstadoPendente}) {
		t.Errorf("estados = %q", got)
	}
	if p := c.pendente(t, conv); p.TextoOriginal != "segundo" {
		t.Errorf("pendente = %q", p.TextoOriginal)
	}
}

// Cenário 5: pendente há mais de 2 h abre um aviso na Central, uma vez por rascunho.
func TestAssistido_AvisoDoRascunhoEsquecido(t *testing.T) {
	c := novoCenario(t, iateste.Chamadas(enviarTexto("1", "texto")), iateste.Texto(""))
	c.assistido(t)
	conv := c.receber(t, "5511900005305", "oi")
	if err := c.rodar(t, conv, 1); err != nil {
		t.Fatal(err)
	}
	contar := func() int {
		var n int
		err := c.pool.QueryRow(t.Context(), `SELECT count(*) FROM avisos WHERE tenant_id = $1 AND ref_id = $2 AND titulo = $3`,
			c.tenant, conv, tituloRespostaPendente).Scan(&n)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if err := AvisarRascunhos(t.Context(), c.pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := contar(); n != 0 {
		t.Fatalf("aviso antes das 2 h: %d", n)
	}
	c.exec(t, `UPDATE respostas_pendentes SET criado_em = now() - interval '3 hours' WHERE tenant_id = $1`, c.tenant)
	for range 2 {
		if err := AvisarRascunhos(t.Context(), c.pool, time.Now()); err != nil {
			t.Fatal(err)
		}
	}
	c.exec(t, `UPDATE avisos SET status = 'resolvido', resolvido_em = now() WHERE tenant_id = $1`, c.tenant)
	if err := AvisarRascunhos(t.Context(), c.pool, time.Now()); err != nil {
		t.Fatal(err)
	}
	if n := contar(); n != 1 {
		t.Errorf("avisos = %d, quero 1 por rascunho", n)
	}
}
