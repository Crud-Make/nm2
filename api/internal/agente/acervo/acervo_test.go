package acervo

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// modeloFalso pede consultar_acervo enquanto não houver trecho no prompt (o comportamento antigo) e conta as rodadas.
type modeloFalso struct{ rodadas int }

func (m *modeloFalso) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	m.rodadas++
	if strings.Contains(p.Volatil, "INSS") && len(p.Ferramentas) > 0 {
		return ia.Resposta{}, context.Canceled // com prévia a ferramenta não vai: a segunda rodada atrasava a 1ª palavra
	}
	if strings.Contains(p.Volatil, "INSS") || len(p.Mensagens) > 1 {
		return ia.Resposta{Texto: "Pelo acervo: INSS (fonte a.pdf)."}, nil
	}
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "1", Nome: ConsultarAcervo.Nome, Entrada: []byte(`{"pergunta":"inss"}`)}}}, nil
}

// Antes: a busca só vinha por ferramenta (1 rodada pedindo + 1 respondendo, até 4 no log de 34 s). Agora a prévia
// vai no prompt e responde em 1 rodada, sem chamar a ferramenta.
func TestPreviaNoPromptRespondeEmUmaRodada(t *testing.T) {
	buscas := 0
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
		buscas++
		return []Trecho{{Conteudo: "INSS", Fonte: "a.pdf"}}, nil
	}
	m := &modeloFalso{}
	r, err := New(buscar, m).Antecipar(context.Background(), sessao.Identidade{}, pgtype.UUID{}, "e o inss?")(
		context.Background(), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "e o inss?"}}})
	if err != nil || m.rodadas != 1 || buscas != 1 || len(r.Ferramentas) != 0 || !strings.Contains(r.Texto, "INSS") {
		t.Fatalf("rodadas=%d buscas=%d ferramentas=%v texto=%q err=%v", m.rodadas, buscas, r.Ferramentas, r.Texto, err)
	}
}

func TestSemPreviaUmaBuscaExtraESemAcervo(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	m := &modeloFalso{}
	r, err := New(buscar, m).ResponderEquipe(context.Background(), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}})
	if err != nil || m.rodadas != 2 || r.Texto != SemAcervo {
		t.Fatalf("rodadas=%d texto=%q err=%v", m.rodadas, r.Texto, err)
	}
}

type driveFalso struct{}

func (driveFalso) VerSituacao(context.Context, pgtype.UUID) (drive.Situacao, error) {
	return drive.Situacao{Conectada: true, Arquivos: 449, Indexados: 440, Prontos: 305}, nil
}
func (driveFalso) ProcurarArquivos(_ context.Context, _ pgtype.UUID, nome string) ([]drive.ArquivoDrive, error) {
	if nome != "" {
		return []drive.ArquivoDrive{}, nil
	}
	return make([]drive.ArquivoDrive, drive.MaxArquivos), nil
}

// O modelo só ouve "indexado" do que a busca já acha, e a lista diz se cortou e onde procurou.
func TestDrive_DizOQueFaltaEOndeProcurou(t *testing.T) {
	a := New(nil, nil).ComDrive(driveFalso{})
	for _, c := range []struct{ nome, entrada, quer string }{
		{EstadoDrive.Nome, `{}`, `"faltamOuFalharam":144,"indexadosNaBase":305`},
		{BuscarArquivosDrive.Nome, `{}`, `"temMais":true`},
		{BuscarArquivosDrive.Nome, `{"nome":"x"}`, `"arquivos":[],"onde":"só arquivos já importados`},
		{BuscarArquivosDrive.Nome, `{"nome":"x"}`, `"temMais":false`},
	} {
		if r, ok := a.chamarDrive(t.Context(), ia.Chamada{Nome: c.nome, Entrada: []byte(c.entrada)}, equipe.Pedido{}); !ok || !strings.Contains(r.Conteudo, c.quer) {
			t.Errorf("%s %s = %s, quer %s", c.nome, c.entrada, r.Conteudo, c.quer)
		}
	}
}

type modeloDrive struct{}

func (modeloDrive) Conversar(_ context.Context, p ia.Pedido) (ia.Resposta, error) {
	if len(p.Mensagens) > 1 {
		return ia.Resposta{Texto: "O Drive conectado tem 449 arquivos, 305 no acervo."}, nil
	}
	return ia.Resposta{Chamadas: []ia.Chamada{{ID: "1", Nome: EstadoDrive.Nome, Entrada: []byte(`{}`)}}}, nil
}

// "utilize o drive conectado": sem trecho na base, o estado do Drive conta como material e a resposta não vira SemAcervo.
func TestDriveConectadoNaoViraSemAcervo(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	r, err := New(buscar, modeloDrive{}).ComDrive(driveFalso{}).ResponderEquipe(context.Background(),
		equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "utilize o drive conectado"}}})
	if err != nil || !strings.Contains(r.Texto, "449") {
		t.Fatalf("texto=%q err=%v", r.Texto, err)
	}
}

// Fonte restrita à direção: só a busca do admin leva a marca; a do resto da equipe, nunca.
func TestSoAdminBuscaComDirecao(t *testing.T) {
	for papel, quer := range map[sessao.Papel]bool{sessao.Admin: true, sessao.Gestor: false, sessao.Atendente: false} {
		var marcada bool
		buscar := func(ctx context.Context, _, _ pgtype.UUID, _, _ string) ([]Trecho, error) {
			marcada = conhecimento.DaDirecao(ctx)
			return nil, nil
		}
		_, _ = New(buscar, &modeloFalso{}).ResponderEquipe(context.Background(), equipe.Pedido{Quem: sessao.Identidade{Papel: papel},
			Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "manual"}}})
		if marcada != quer {
			t.Errorf("papel %s: marcada=%v, quer %v", papel, marcada, quer)
		}
	}
}

// Busca vazia depois de uma resposta com fonte: o texto fixo não desmente a anterior.
func TestSemAcervoNaoDesmenteRespostaComFonte(t *testing.T) {
	buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) { return nil, nil }
	m := respostaFalsa{}
	r, err := New(buscar, m).ResponderEquipe(context.Background(), equipe.Pedido{Mensagens: []ia.Mensagem{
		{Papel: ia.PapelUsuario, Texto: "quem cuida dos prazos?"},
		{Papel: ia.PapelAssistente, Texto: comFontes("A Fulana.", []Trecho{{Fonte: "Equipe.md"}})},
		{Papel: ia.PapelUsuario, Texto: "tem certeza?"}}})
	if err != nil || r.Texto != SemAcervo+anteriorVale {
		t.Fatalf("texto=%q err=%v", r.Texto, err)
	}
}

type respostaFalsa struct{}

func (respostaFalsa) Conversar(context.Context, ia.Pedido) (ia.Resposta, error) {
	return ia.Resposta{Texto: "Eu estava errado."}, nil
}

// Correção do 503 (27/12/2026): busca que falhou não é acervo sem a resposta; a segunda busca que dá certo vale.
func TestBuscaQueFalhouNaoViraSemAcervo(t *testing.T) {
	fora := errors.New("provedor fora")
	for nome, c := range map[string]struct {
		erros []error
		quero string
	}{
		"as duas falham":                 {[]error{fora, fora}, SemBusca},
		"a segunda roda e não acha nada": {[]error{fora, nil}, SemAcervo},
		"a segunda falha":                {[]error{nil, fora}, SemBusca},
	} {
		n := 0
		buscar := func(context.Context, pgtype.UUID, pgtype.UUID, string, string) ([]Trecho, error) {
			n++
			return nil, c.erros[n-1]
		}
		r, err := New(buscar, &modeloFalso{}).ResponderEquipe(context.Background(), equipe.Pedido{Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "x"}}})
		if err != nil || n != 2 || r.Texto != c.quero {
			t.Errorf("%s: buscas=%d texto=%q err=%v, quero %q", nome, n, r.Texto, err, c.quero)
		}
	}
}
