package acervo

import (
	"context"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

func TestSemCredencial(t *testing.T) {
	casos := map[string]string{
		"Senha: Abc@123 do INSS":       "Senha: [CREDENCIAL_REMOVIDA] do INSS",
		"senha do gov - xyz987":        "senha do gov: [CREDENCIAL_REMOVIDA]",
		"token=ghp_aaa":                "token: [CREDENCIAL_REMOVIDA]",
		"processo 0001234-56 sem nada": "processo 0001234-56 sem nada",
	}
	for in, want := range casos {
		if got := semCredencial(in); got != want {
			t.Errorf("semCredencial(%q) = %q, quer %q", in, got, want)
		}
	}
}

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
	r, err := New(buscar, m).Antecipar(context.Background(), pgtype.UUID{}, pgtype.UUID{}, "e o inss?")(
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
	return drive.Situacao{Conectada: true, Arquivos: 449, Indexados: 305}, nil
}
func (driveFalso) ProcurarArquivos(context.Context, pgtype.UUID, string) ([]drive.ArquivoDrive, error) {
	return nil, nil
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
