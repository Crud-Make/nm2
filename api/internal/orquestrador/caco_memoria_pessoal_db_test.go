package orquestrador

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const pessoal = "Prefere reunião depois das 10h"

// A memória pessoal é só do dono em todo caminho: tela, edição, apagar, contexto do chat, da voz e da rodada.
func TestMemoriaPessoal_SoDoDono(t *testing.T) {
	s := novaMemoriaPrivada(t)
	dono := s.leitores["fora"]
	id := s.guardar(t, dono.UsuarioID, pessoal)
	s.guardar(t, pgtype.UUID{}, comum)
	outro := s.equipe(t)
	leitores := map[string]sessao.Identidade{"dono": dono, "admin": s.leitores["admin"], "gestor": s.leitores["gestor"],
		"colega": s.leitores["membro"], "rodada": {TenantID: s.e.tenant},
		"outro escritório": {TenantID: outro.tenant, UsuarioID: dono.UsuarioID, Papel: sessao.Admin}}
	for nome, q := range leitores {
		quer := nome == "dono"
		ms, err := MemoriasContexto(t.Context(), s.pool, q, pessoal, 40, nil) // a pergunta é a própria memória: nem a busca por palavra a mostra
		if err != nil || slices.ContainsFunc(ms, comTexto(pessoal)) != quer ||
			slices.ContainsFunc(ms, comTexto(comum)) != (q.TenantID == s.e.tenant) {
			t.Errorf("%s: contexto = %+v, %v", nome, ms, err)
		}
		if nome == "rodada" {
			continue // sem sessão, não chega às rotas
		}
		if _, corpo := s.pedir(t, s.memoria().listarMemoriasHTTP, q, id, ""); strings.Contains(corpo, pessoal) != quer {
			t.Errorf("%s: lista = %s", nome, corpo)
		}
		if quer {
			continue
		}
		if st, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, q, id, `{"texto":"trocado"}`); st != http.StatusNotFound || strings.Contains(corpo, pessoal) {
			t.Errorf("%s: editar = %d %s", nome, st, corpo)
		}
		if st, _ := s.pedir(t, s.memoria().esquecerMemoriaHTTP, q, id, ""); st != http.StatusNotFound {
			t.Errorf("%s: esquecer = %d", nome, st)
		}
	}
	if got := s.texto(t, id); got != pessoal {
		t.Errorf("a memória do dono ficou %q", got)
	}
}

func comTexto(texto string) func(Memoria) bool {
	return func(m Memoria) bool { return m.Texto == texto }
}

// Spec 116, item 9: sem trecho na base, vale o que o Caco lembra da pergunta, com a data. Sem memória dela que a pessoa possa ver,
// ou sem a data na resposta, fica o "não encontrei".
func TestMemoria_RespondeQuandoABaseNaoTrouxe(t *testing.T) {
	const doCafe, lembrou = "A compra do café fica com a Ana", "Não achei na base. Em 05/11/2026 ficou combinado que é com a Ana."
	for nome, c := range map[string]struct {
		memoria, doModelo, quer string
		deOutraPessoa           bool
		chamadas                int
	}{
		"lembra":          {memoria: doCafe, doModelo: lembrou, quer: lembrou, chamadas: 2},
		"sem a data":      {memoria: doCafe, doModelo: "Fica com o Rui.", quer: acervo.SemAcervo, chamadas: 2},
		"outro assunto":   {memoria: pessoal, quer: acervo.SemAcervo, chamadas: 1},
		"de outra pessoa": {memoria: doCafe, quer: acervo.SemAcervo, deOutraPessoa: true, chamadas: 1},
	} {
		s := novaMemoriaPrivada(t, classificou("acervo", 0.9), iateste.Texto(c.doModelo))
		s.n.agentes.Acervo = &agenteFalso{resposta: equipe.Resposta{Texto: acervo.SemAcervo, Ferramentas: []string{"consultar_acervo"}}}
		dono := s.e.usuario
		if c.deOutraPessoa {
			dono = s.leitores["admin"].UsuarioID
		}
		id := s.guardar(t, dono, c.memoria)
		s.scan(t, `UPDATE caco_memorias SET criada_em = '2026-11-05 12:00-03', atualizada_em = '2026-11-05 12:00-03' WHERE id = $1 RETURNING id`, &id, id)
		s.scan(t, `UPDATE chat_mensagens SET texto = 'quem compra o café?' WHERE id = $1 RETURNING id`, &s.e.mensagem, s.e.mensagem)
		s.perguntar(t, s.e)
		if got := s.respostas(t, s.e); len(got) != 1 || got[0] != c.quer || len(s.modelo.Pedidos()) != c.chamadas {
			t.Errorf("%s: respostas = %q com %d chamadas", nome, got, len(s.modelo.Pedidos()))
		}
		if dominio, _ := s.pedido(t, s.e); dominio.String != dominioAcervo {
			t.Errorf("%s: domínio = %v", nome, dominio)
		}
	}
}

// A conversa de uma pessoa não troca nem esquece a memória de outra, nem que o modelo devolva o id dela.
func TestMemoriaPessoal_ConversaDeOutroNaoMexe(t *testing.T) {
	s := novaMemoriaPrivada(t)
	id := s.guardar(t, s.leitores["admin"].UsuarioID, pessoal)
	s.n.modelo = iateste.Novo(iateste.Texto(fmt.Sprintf(`{"operacoes":[{"acao":"atualizar","id":%q,"tipo":"fato","texto":"x"},
		{"acao":"esquecer","id":%[1]q}]}`, id.String())))
	s.memorizar(t, []string{})
	if got := s.texto(t, id); got != pessoal {
		t.Errorf("a memória do dono ficou %q", got)
	}
	for _, acao := range []string{"atualizar", acaoRepetir, "esquecer"} { // o SQL também segura, sem a conferência de antes
		if err := s.memoria().aplicarMemoria(t.Context(), s.e.tenant, s.e.usuario, pgtype.UUID{}, operacaoDeMemoria{Acao: acao, ID: id.String(), Tipo: "fato", Texto: "x"}); err != nil {
			t.Fatal(err)
		}
	}
	if got := s.texto(t, id); got != pessoal {
		t.Errorf("sem a conferência, a memória do dono ficou %q", got)
	}
}

// O cartão gravado que mudou depois de proposto não executa e segue aberto; dois aceites ao mesmo tempo executam um.
func TestInterno_CartaoMudadoEAceiteSimultaneo(t *testing.T) {
	a := novoInterno(t, classificou("agenda", 0.9))
	e := a.equipe(t)
	ex, id := a.propostaDeAcao(t, e)
	aceitar := func() error {
		_, err := a.cartoes().AceitarProposta(t.Context(), quem(e.tenant, e.usuario), id, Complemento{})
		return err
	}
	trocar := func(inicio string) {
		a.scan(t, `UPDATE propostas_agente_interno SET rascunho = jsonb_set(rascunho, '{inicio}', to_jsonb($2::text)) WHERE id = $1 RETURNING id`,
			new(pgtype.UUID), id, inicio)
	}
	trocar("2026-12-04T10:00:00-03:00")
	if err := aceitar(); !errors.Is(err, ErrPropostaMudou) || ex.executou() != 0 || a.status(t, e, id) != internaAberta {
		t.Fatalf("mudado: %v, execuções = %d", err, ex.executou())
	}
	trocar("2026-12-03T10:00:00-03:00")
	erros := make(chan error, 2)
	for range 2 {
		go func() { erros <- aceitar() }()
	}
	if err := errors.Join(<-erros, <-erros); err != nil || ex.executou() != 1 {
		t.Fatalf("simultâneo: %v, execuções = %d", err, ex.executou())
	}
}
