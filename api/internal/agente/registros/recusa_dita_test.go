package registros

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const textoNaoConsegui = "Não consegui consultar os registros; tente de novo."

// finalComRegistros é o final() que também devolve o que a conferência gravou.
func finalComRegistros(t *testing.T, papel sessao.Papel, texto string, c *colhido) (string, []equipe.Registro) {
	t.Helper()
	ctx, rs := gravados(t)
	p := equipe.Pedido{Quem: sessao.Identidade{Papel: papel}, Mensagens: []ia.Mensagem{{Papel: ia.PapelUsuario, Texto: "quantas?"}}}
	return comFontes(conferida(ctx, texto, p, c), papel, c), *rs
}

// #21, #22: com a base atual recusada, "Não consegui...; tente de novo" do modelo não fica: sai a frase de permissão.
func TestRecusaDita_NaoConseguiViraPermissao(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, nil, errBaseAtual)
	got, rs := finalComRegistros(t, sessao.Atendente, textoNaoConsegui, colhidoCom(t, recusou(ContarRegistros.Nome, r.Conteudo)))
	if got != FraseSemPermissaoBaseAtual || !strings.Contains(string(rs[len(rs)-1].Parametros), FalhaTecnicaDoModelo) {
		t.Fatalf("got %q %+v", got, rs)
	}
}

// #29: depois de um "Sem informação", a contagem da base atual que o modelo citou não fica.
func TestRecusaDita_SemInformacaoNaoGanhaContagem(t *testing.T) {
	ctx, _ := gravados(t)
	r := recusa(ctx, sessao.Identidade{}, ContarRegistros.Nome, json.RawMessage(`{"filtros":{"listas":["Tributário"]}}`), errSemLista)
	c := colhidoCom(t, recusou(ContarRegistros.Nome, r.Conteudo), contou(1, ""))
	dita := `Sem informação: não há a lista "Tributário" nos registros que você pode ver.`
	want := `Sem informação: não há a lista "Tributário" nos registros que você pode ver (base histórica).`
	got, rs := finalComRegistros(t, sessao.Atendente, dita+" Na base atual há 1 tarefa.", c)
	if got != want || strings.Contains(got, "base atual há") || // recusa sem rodapé (o total 1 não vai junto)
		!strings.Contains(string(rs[len(rs)-1].Parametros), FalhaRecusaPerdida) {
		t.Fatalf("got %q", got)
	}
}

// #31: houve consulta válida (total 5) e o modelo escreveu "tente de novo": sai a montada com o total.
func TestRecusaDita_TenteDeNovoComFonteViraMontada(t *testing.T) {
	got, _ := finalComRegistros(t, sessao.Atendente, textoNaoConsegui, colhidoCom(t, contou(5, "")))
	if !strings.HasPrefix(got, FraseMontada+"\n[1] Total: 5 registros (base histórica).") || strings.Contains(got, "tente de novo") {
		t.Fatalf("got %q", got)
	}
}

// Falha técnica de uma chamada não vence a consulta que deu certo depois; P0.1 regra 2: vira uma linha com a base,
// depois do fato e antes do rodapé.
func TestRecusaDita_FalhaTecnicaComFonteNaoTroca(t *testing.T) {
	c := colhidoCom(t, recusou(ContarRegistros.Nome, FraseFalhaConsulta+instrucaoRecusa), contou(5, ""))
	quis := "São 5 registros.\n\n" + naBase(FraseFalhaConsulta, "base histórica") + "\n\nFontes:"
	if got, _ := finalComRegistros(t, sessao.Atendente, "São 5 registros.", c); !strings.HasPrefix(got, quis) {
		t.Fatalf("got %q", got)
	}
}

// #36, #45 (equipe): a linha de rastreio do modelo sai sempre e só anota a falha; o aviso do acervo fica.
func TestRecusaDita_LinhaDeRastreioSaiSemTrocar(t *testing.T) {
	texto := "São 3 registros.\nO resto, pergunte ao acervo.\n- Fotografia: sha256 `aab4f742dba5`\nAssinatura: 9688f3ff6ed2"
	got, rs := finalComRegistros(t, sessao.Atendente, texto, colhidoCom(t, contou(3, "")))
	corpo, _, _ := strings.Cut(got, "\n\nFontes:")
	if corpo != "São 3 registros.\nO resto, pergunte ao acervo." || strings.Contains(got, "fotografia") {
		t.Fatalf("got %q", got)
	}
	if ult := rs[len(rs)-1]; ult.Motivo != MotivoRastreioRemovido || !strings.Contains(string(ult.Parametros), FalhaHashInventado) {
		t.Fatalf("auditoria %+v %s", ult, ult.Parametros)
	}
	got, rs = finalComRegistros(t, sessao.Atendente, "São 8 registros.\nFotografia (sha256 curto): fa066680cd3f", colhidoCom(t, contou(8, "")))
	if c, _, _ := strings.Cut(got, "\n\nFontes:"); c != "São 8 registros." || len(rs) != 0 {
		t.Fatalf("assinatura com rótulo errado: %q %+v", got, rs)
	}
	_, rs = finalComRegistros(t, sessao.Atendente, "São 8 registros.\nFotografia: aab4f742dba5", colhidoCom(t, contou(8, shaFotografia)))
	if len(rs) != 1 || !strings.Contains(string(rs[0].Parametros), FalhaFotografiaEquipe) {
		t.Fatalf("sha256 dito à equipe sem falha: %+v", rs)
	}
}
