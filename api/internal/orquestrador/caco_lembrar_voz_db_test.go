package orquestrador

import (
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/fala"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// porVoz grava a fala da pessoa como a ligação grava (sem pedido) e chama a ferramenta com ela.
func (s *memoriaPrivada) porVoz(t *testing.T, papel sessao.Papel, texto string, passos ...iateste.Passo) ([]equipe.MemoriaGuardada, error) {
	t.Helper()
	s.modelo = iateste.Novo(passos...)
	s.n.modelo = s.modelo
	dela := fala.FalaDaSessao{ID: s.falar(t, false, 1, texto).String(), Texto: texto}
	q := quem(s.e.tenant, s.e.usuario)
	q.Papel = papel
	return s.memoria().LembrarDaVoz(t.Context(), q, s.e.conversa.String(), []fala.FalaDaSessao{dela})
}

// Item 6a: o que se guarda por voz fica com a pessoa, também o fato de cliente e o que ela pediu para o escritório todo, e a
// resposta diz isso. A memória que já era do cliente não muda.
func TestLembrarDaVoz_FicaComAPessoa(t *testing.T) {
	const doCliente = "Maria Souza Fictícia prefere falar de manhã"
	for nome, op := range map[string]iateste.Passo{
		"dela":               leuDasFalas("lembrar", passageiro, ""),
		"de cliente":         leuDasFalas("lembrar", "Maria Souza Fictícia prefere falar de tarde", `,"cliente":true`),
		"para o escritório":  leuDasFalas("lembrar", passageiro, `,"escritorio":true`),
		"muda a do cliente":  leuDasFalas("atualizar", "Maria Souza Fictícia só atende à noite", `,"id":"CLIENTE"`),
		"muda a de todos":    leuDasFalas("atualizar", "O escritório fecha às 19h", `,"id":"ESCRITORIO"`),
		"muda a dela mesmo":  leuDasFalas("atualizar", "Prefere reunião à tarde", `,"id":"MINHA"`),
		"repete a que é sua": leuDasFalas("lembrar", "Prefere reunião de manhã", ""),
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			s.promover(t)
			cliente := s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Maria Souza Fictícia"), doCliente)
			escritorio, minha := s.guardar(t, pgtype.UUID{}, comum), s.guardar(t, s.e.usuario, "Prefere reunião de manhã")
			op.Resposta.Texto = strings.NewReplacer("CLIENTE", cliente.String(), "ESCRITORIO", escritorio.String(), "MINHA", minha.String()).Replace(op.Resposta.Texto)
			gs, err := s.porVoz(t, sessao.Admin, "Caco, lembra disso sobre a Maria Souza Fictícia", op)
			if err != nil || len(gs) != 1 || gs[0].De != "pessoa" || s.dono(t, gs[0].Texto, nil) != "pessoa" {
				t.Fatalf("guardou %+v, %v", gs, err)
			}
			if s.texto(t, cliente) != doCliente || s.texto(t, escritorio) != comum {
				t.Error("a memória do cliente ou do escritório mudou pela voz")
			}
		})
	}
}

// Item 6a: aparece na hora em conversa nova da mesma pessoa; a colega e o outro escritório nunca recebem. O gasto entra no de IA.
func TestLembrarDaVoz_ValeEmConversaNovaSoParaQuemPediu(t *testing.T) {
	s := novaMemoriaPrivada(t)
	passo := leuDasFalas("lembrar", passageiro, "")
	passo.Resposta.Uso = ia.Uso{CustoCentavos: 0.25}
	if gs, err := s.porVoz(t, sessao.Atendente, "Caco, lembra que hoje eu atendo na sala dos fundos", passo); err != nil || len(gs) != 1 {
		t.Fatalf("guardou %+v, %v", gs, err)
	}
	if s.teto.somado != 0.25 {
		t.Errorf("gasto somado = %v, quer 0.25", s.teto.somado)
	}
	outro := s.equipe(t)
	for nome, c := range map[string]struct {
		leitor sessao.Identidade
		recebe bool
	}{
		"ela":              {quem(s.e.tenant, s.e.usuario), true},
		"a colega":         {quem(s.e.tenant, s.e.outro), false},
		"a direção":        {s.leitores["admin"], false},
		"outro escritório": {quem(outro.tenant, outro.usuario), false},
		"id dela em outro": {quem(outro.tenant, s.e.usuario), false},
	} {
		ms, err := MemoriasContexto(t.Context(), s.pool, c.leitor, "sala dos fundos", memoriasNoContexto, nil)
		if err != nil {
			t.Fatal(err)
		}
		if tem := slices.ContainsFunc(ms, func(m Memoria) bool { return m.Texto == passageiro }); tem != c.recebe {
			t.Errorf("%s: recebeu = %v, quer %v", nome, tem, c.recebe)
		}
	}
}

// Item 6a: "esquece aquilo" por voz segue a regra do chat: a sua e a de cliente saem; a do escritório, só pela direção.
func TestLembrarDaVoz_EsquecerComoNoChat(t *testing.T) {
	for nome, c := range map[string]struct {
		papel sessao.Papel
		qual  string
		some  bool
	}{
		"a dela":                        {sessao.Atendente, "minha", true},
		"a de cliente":                  {sessao.Atendente, "cliente", true},
		"a do escritório, pela equipe":  {sessao.Atendente, "escritório", false},
		"a do escritório, pela direção": {sessao.Admin, "escritório", true},
		"a da colega":                   {sessao.Admin, "colega", false},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			ids := map[string]pgtype.UUID{"minha": s.guardar(t, s.e.usuario, "Prefere reunião de manhã"), "escritório": s.guardar(t, pgtype.UUID{}, comum),
				"colega":  s.guardar(t, s.e.outro, "Sai às 17h"),
				"cliente": s.guardarDoCliente(t, s.e.tenant, s.cliente(t, s.e.tenant, "Maria Souza Fictícia"), "Prefere falar de manhã")}
			gs, err := s.porVoz(t, c.papel, "Esquece aquilo da Maria Souza Fictícia", iateste.Texto(`{"operacoes":[{"acao":"esquecer","id":"`+ids[c.qual].String()+`"}]}`))
			if err != nil {
				t.Fatal(err)
			}
			quer := map[bool]int{true: 3, false: 4}[c.some]
			if s.vivas(t) != quer || c.some != (len(gs) == 1 && gs[0].De == "esquecida" && gs[0].Texto != "") {
				t.Errorf("ficaram %d, quer %d; respondeu %+v", s.vivas(t), quer, gs)
			}
		})
	}
}

// "Não guardei" tem de ser verdade: a segunda gravação que falha desfaz a primeira, e com o teto do mês o modelo nem é chamado.
func TestLembrarDaVoz_FalhaNaoDeixaNada(t *testing.T) {
	s := novaMemoriaPrivada(t)
	duas := iateste.Texto(`{"operacoes":[{"acao":"lembrar","tipo":"fato","texto":"Sai cedo"},{"acao":"lembrar","tipo":"fato","texto":"não\u0000cabe"}]}`)
	if gs, err := s.porVoz(t, sessao.Atendente, "lembra dessas duas", duas); err == nil || len(gs) != 0 || s.vivas(t) != 0 {
		t.Errorf("guardou %+v, %v; ficaram %d", gs, err, s.vivas(t))
	}
	s.teto.estourado = true
	if gs, err := s.porVoz(t, sessao.Atendente, "lembra disso", leuDasFalas("lembrar", passageiro, "")); err == nil || len(gs) != 0 || len(s.modelo.Pedidos()) != 0 {
		t.Errorf("com o teto do mês: %+v, %v, %d chamadas", gs, err, len(s.modelo.Pedidos()))
	}
}

// Item 4 da tarefa: o resumo recebe só o que a pessoa guardou ou apagou nesta ligação e não vira pendência de novo.
func TestResumoDaVoz_NaoRepeteOQueJaFoiGuardado(t *testing.T) {
	s := novaMemoriaPrivada(t)
	guardada, esquecida, antiga := "Cobrar o laudo fictício na sexta", "Ligar para o perito fictício", "Prefere reunião de manhã"
	s.scan(t, `INSERT INTO caco_memorias (tenant_id, usuario_id, tipo, texto, criada_em, atualizada_em) VALUES ($1, $2, 'fato', $3, now() - interval '1 day',
		now() - interval '1 day') RETURNING id`, new(pgtype.UUID), s.e.tenant, s.e.usuario, antiga)
	s.guardar(t, s.e.outro, "Coisa da colega")
	s.scan(t, `INSERT INTO caco_memorias (tenant_id, usuario_id, tipo, texto, esquecida_em) VALUES ($1, $2, 'pendencia', $3, now() + interval '2 seconds') RETURNING id`,
		new(pgtype.UUID), s.e.tenant, s.e.usuario, esquecida)
	for i, f := range []string{"Caco, lembra de cobrar o laudo fictício na sexta", "Guardei", "E preciso revisar a minuta"} {
		s.falar(t, i == 1, -3+i, f)
	}
	s.guardar(t, s.e.usuario, guardada)
	s.modelo = iateste.Novo(iateste.Texto(`{"resumo":"**Assuntos**\n- laudo","pendencias":["cobrar o laudo fictício na SEXTA","Revisar a minuta"]}`))
	s.n.modelo = s.modelo
	if err := s.memoria().ResumirVoz(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
		"conversaId": s.e.conversa.String(), "falas": "3"}}); err != nil {
		t.Fatal(err)
	}
	leu := s.modelo.Pedidos()[0].Mensagens[0].Texto
	if !strings.Contains(leu, "Já guardado nesta ligação") || !strings.Contains(leu, "- "+guardada) || !strings.Contains(leu, "- "+esquecida) ||
		strings.Contains(leu, antiga) || strings.Contains(leu, "colega") {
		t.Errorf("o resumo leu %q", leu)
	}
	if n := s.contar(t, `SELECT count(*) FROM caco_memorias WHERE tenant_id = $1 AND lower(texto) = lower($2)`, s.e.tenant, guardada); n != 1 {
		t.Errorf("a guardada ficou %d vezes", n)
	}
	if s.dono(t, "Revisar a minuta", nil) != "pessoa" {
		t.Error("a pendência nova não ficou com a pessoa")
	}
}
