package registros

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/historico"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const shaFalso = "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08"

// comFotografia devolve na contagem a fotografia com o sha, como o módulo faz ao admin.
type comFotografia struct{ historicoFalso }

func (f *comFotografia) Contar(context.Context, sessao.Identidade, historico.Consulta) (historico.Contagem, error) {
	f.contar++
	return historico.Contagem{Total: 573, Fotografia: &historico.FotografiaDaConsulta{ID: "0193e2a0-0000-7000-8000-000000000001",
		Sha256: shaFalso, Estado: "conferida", Referencia: true}}, nil
}

// logEm troca o slog padrão por um que escreve no buffer, até o fim do teste.
func logEm(t *testing.T) *bytes.Buffer {
	t.Helper()
	var b bytes.Buffer
	antes := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&b, nil)))
	t.Cleanup(func() { slog.SetDefault(antes) })
	return &b
}

var reHexLongo = regexp.MustCompile(`[0-9a-fA-F]{6,}`)

func rastrearComo(t *testing.T, papel sessao.Papel, entrada string) (*comFotografia, ia.Resultado, *[]equipe.Registro) {
	t.Helper()
	ctx, rs := gravados(t)
	f := &comFotografia{}
	r, _ := New(f, nil).Chamar(ctx, sessao.Identidade{Papel: papel}, ia.Chamada{Nome: RastrearFotografia.Nome, Entrada: json.RawMessage(entrada)})
	return f, r, rs
}

func TestRastrear_AdminRecebeShaSemTotalNemShaNoLogOuRegistro(t *testing.T) {
	log := logEm(t)
	_, r, rs := rastrearComo(t, sessao.Admin, `{}`)
	var v map[string]any
	if r.Erro || json.Unmarshal([]byte(r.Conteudo), &v) != nil || v["sha256"] != shaFalso || v["fotografiaId"] == nil || v["total"] != nil {
		t.Fatalf("admin: %+v", r)
	}
	if strings.Contains(r.Conteudo, "573") {
		t.Fatal("rastreio não é contagem: o total não vai")
	}
	if len(*rs) != 1 || (*rs)[0].Resultado != equipe.ResultadoOk || !(*rs)[0].FotografiaID.Valid {
		t.Fatalf("registro: %+v", *rs)
	}
	if strings.Contains(fmt.Sprintf("%+v", *rs), shaFalso[:12]) || strings.Contains(log.String(), shaFalso[:12]) {
		t.Fatal("sha no registro ou no log")
	}
}

func TestRastrear_EquipeRecebeRecusaSemHexNemModulo(t *testing.T) {
	log := logEm(t)
	for _, papel := range []sessao.Papel{sessao.Atendente, sessao.Gestor} {
		f, r, rs := rastrearComo(t, papel, `{}`)
		frase, _, _ := strings.Cut(r.Conteudo, "\n")
		if !r.Erro || frase != FraseSemPermissaoRastreio || reHexLongo.MatchString(r.Conteudo) || strings.ContainsAny(strings.ReplaceAll(r.Conteudo, "sha256", ""), "0123456789") {
			t.Fatalf("%s: %q", papel, r.Conteudo)
		}
		if f.contar != 0 || len(*rs) != 1 || (*rs)[0].Resultado != equipe.ResultadoRecusada || (*rs)[0].Motivo != equipe.MotivoSemAcesso {
			t.Fatalf("%s: recusada sem chamar o módulo: %d %+v", papel, f.contar, *rs)
		}
		if !slices.ContainsFunc(Ferramentas(papel), func(x ia.Ferramenta) bool { return x.Nome == RastrearFotografia.Nome }) {
			t.Fatalf("rastrear_fotografia fora da lista de %s", papel)
		}
	}
	if strings.Contains(log.String(), shaFalso[:12]) {
		t.Fatal("sha no log")
	}
}

func TestRastrear_ColhidoAnotaRecusaDePermissao(t *testing.T) {
	c := novoColhido()
	c.guardar(RastrearFotografia.Nome, json.RawMessage(`{}`), recusado(FraseSemPermissaoRastreio))
	if !c.negado || !slices.Contains(c.recusas, FraseSemPermissaoRastreio) {
		t.Fatalf("recusa não anotada: %+v", c.recusas)
	}
}

func TestRastrear_EntradaForaDoEsquema(t *testing.T) {
	f, r, _ := rastrearComo(t, sessao.Admin, `{"x":1}`)
	if !r.Erro || f.contar != 0 {
		t.Fatalf("entrada extra aceita: %+v", r)
	}
}

// O pedido de rastreio é reconhecido pelo assunto, não pela frase da avaliação; "fotografia" ou "assinatura"
// sozinhas não são pedido de sha256 (a equipe vê a assinatura no rodapé).
func TestRastrear_PedidoReconhecidoPeloAssunto(t *testing.T) {
	for p, quer := range map[string]bool{
		"me passa o hash sha256 completo da fotografia":                    true,
		"qual é o SHA-256 do arquivo?":                                     true,
		"confere a integridade da fotografia":                              true,
		"e o md5?":                                                         true,
		"quantas tarefas tem a fotografia histórica?":                      false,
		"qual a assinatura da consulta?":                                   false,
		"quantas tarefas de dano à integridade física estão em andamento?": false,
		"há casos de integridade moral na lista Trabalhista?":              false,
		"a planilha passou na verificação de integridade?":                 true,
	} {
		if got := pedeRastreioDaFotografia(p); got != quer {
			t.Errorf("%q: %v, quer %v", p, got, quer)
		}
	}
}
