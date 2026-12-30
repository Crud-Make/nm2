package orquestrador

import (
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/segredo"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia/iateste"
)

// Spec 116, item 18: senha não fica na memória do Caco. A do teste é inventada.
const (
	senhaDoTeste   = "abacate-123"
	fraseComSenha  = "A senha do portal é " + senhaDoTeste
	devolveuASenha = "senha não fica na sua memória"
)

func TestMemoriaSemSenha_NaoEntraPorPortaNenhuma(t *testing.T) {
	op := func(texto string) string { return `{"acao":"lembrar","tipo":"fato","texto":"` + texto + `"}` }
	for nome, gravar := range map[string]func(*testing.T, *memoriaPrivada){
		"ferramenta": func(t *testing.T, s *memoriaPrivada) {
			if r := s.pedirParaLembrar(t, dominioNenhum, lembrando(fraseComSenha, "")...); r.Erro || !strings.Contains(r.Conteudo, devolveuASenha) {
				t.Errorf("a ferramenta devolveu %+v", r)
			}
		},
		"voz": func(t *testing.T, s *memoriaPrivada) {
			gs, err := s.porVoz(t, "", "lembra disso", leuDasFalas("lembrar", fraseComSenha, ""))
			if err != nil || len(gs) != 1 || strings.Contains(gs[0].Texto, senhaDoTeste) || !strings.Contains(gs[0].De, devolveuASenha) {
				t.Errorf("a voz devolveu %+v, %v", gs, err)
			}
		},
		"job": func(t *testing.T, s *memoriaPrivada) { s.memorizarCom(t, pgtype.UUID{}, []string{}, op(fraseComSenha)) },
		"texto no limite": func(t *testing.T, s *memoriaPrivada) { // a marca é maior que a senha e não pode passar do CHECK
			s.memorizarCom(t, pgtype.UUID{}, []string{}, op(fraseComSenha+". "+longo(textoMaxMemoria-len([]rune(fraseComSenha))-2)))
		},
		"resumo da ligação": func(t *testing.T, s *memoriaPrivada) {
			for i, f := range []string{"anota a senha do portal", "Anotei", "e troca ela na sexta"} {
				s.falar(t, i == 1, -3+i, f)
			}
			s.n.modelo = iateste.Novo(iateste.Texto(`{"resumo":"**Assuntos**\n- ` + fraseComSenha + `","pendencias":["Trocar na sexta. ` + fraseComSenha + `"]}`))
			if err := s.memoria().ResumirVoz(t.Context(), eventos.Recebido{TenantID: s.e.tenant, Dados: eventos.Dados{"usuarioId": s.e.usuario.String(),
				"conversaId": s.e.conversa.String(), "falas": "3"}}); err != nil {
				t.Fatal(err)
			}
		},
		"resposta certa": func(t *testing.T, s *memoriaPrivada) { s.corrigir(t, "qual a senha do portal?", "", senhaDoTeste) },
		"o que errou":    func(t *testing.T, s *memoriaPrivada) { s.corrigir(t, "como entro no portal?", fraseComSenha, "") },
		"pergunta":       func(t *testing.T, s *memoriaPrivada) { s.corrigir(t, fraseComSenha+", confere?", "", "Confere") },
		"tela": func(t *testing.T, s *memoriaPrivada) {
			s.pedir(t, s.memoria().editarMemoriaHTTP, quem(s.e.tenant, s.e.usuario), s.guardar(t, s.e.usuario, "x"), `{"texto":"`+fraseComSenha+`"}`)
		},
	} {
		t.Run(nome, func(t *testing.T) {
			s := novaMemoriaPrivada(t)
			gravar(t, &s)
			var ficou string
			s.scan(t, `SELECT COALESCE(string_agg(texto, ' | '), '') FROM caco_memorias WHERE tenant_id = $1`, &ficou, s.e.tenant)
			if strings.Contains(ficou, senhaDoTeste) || !strings.Contains(ficou, segredo.Marca) {
				t.Errorf("ficou gravado %q", ficou)
			}
			if n := s.contar(t, `SELECT count(*) FROM chat_mensagens WHERE tenant_id = $1 AND do_agente AND strpos(texto, $2) > 0`, s.e.tenant, senhaDoTeste); n != 0 {
				t.Error("a mensagem do Caco trouxe a senha")
			}
		})
	}
}

// corrigir avalia a resposta do Caco à pergunta com 👎.
func (s *memoriaPrivada) corrigir(t *testing.T, pergunta, motivo, certa string) {
	t.Helper()
	s.trocarPergunta(t, s.e, pergunta)
	msg := s.respostaDoCaco(t, s.e, []string{})
	base, err := conhecimento.New(s.pool, nil, t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	base.LigarNomes(chat.Nomes(pessoasDoTeste(s.pool).Donos.Nomes))
	av, err := NovaAvaliacao(s.pool, base.EnsinarNa).AvaliarResposta(t.Context(), quem(s.e.tenant, s.e.usuario), msg, -1, motivo, certa)
	if err != nil || strings.Contains(av.Motivo+av.RespostaCerta, senhaDoTeste) {
		t.Fatalf("a tela recebeu %+v, %v", av, err)
	}
	if n := s.contar(t, `SELECT (SELECT count(*) FROM caco_avaliacoes WHERE tenant_id = $1 AND strpos(motivo, $2) > 0)
		+ (SELECT count(*) FROM conhecimentos_propostos WHERE tenant_id = $1 AND strpos(concat(pergunta, resposta_dada, resposta_sugerida), $2) > 0)`,
		s.e.tenant, senhaDoTeste); n != 0 {
		t.Error("a senha ficou na nota ou no que foi à base")
	}
}

func TestMemoriaSemSenha_AJaGravadaSaiComAMarca(t *testing.T) {
	s := novaMemoriaPrivada(t)
	id, eu := s.guardar(t, s.e.usuario, fraseComSenha), quem(s.e.tenant, s.e.usuario)
	_, tela := s.pedir(t, s.memoria().listarMemoriasHTTP, eu, id, "")
	voz, err := MemoriasContexto(t.Context(), s.pool, eu, "portal", memoriasNoContexto, nil)
	if err != nil || len(voz) != 1 {
		t.Fatalf("voz = %+v, %v", voz, err)
	}
	for onde, leu := range map[string]string{"tela": tela, "voz": voz[0].Linha, "pauta": voz[0].Texto,
		"chat": s.dizer(t, dominioTarefas, "e o portal?", "", pgtype.UUID{}), "modelo da memória": s.memorizarCom(t, pgtype.UUID{}, []string{}, "")} {
		if strings.Contains(leu, senhaDoTeste) || !strings.Contains(leu, segredo.Marca) {
			t.Errorf("%s: %s", onde, leu)
		}
	}
	if _, corpo := s.pedir(t, s.memoria().editarMemoriaHTTP, eu, id, `{"tipo":"combinado"}`); strings.Contains(corpo+s.texto(t, id), senhaDoTeste) {
		t.Errorf("trocar o tipo deixou a senha: %s", corpo)
	}
}
