package orquestrador

import (
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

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
