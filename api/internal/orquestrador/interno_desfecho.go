package orquestrador

import (
	"context"
	"encoding/json"
	"strings"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// naoFeita é o aceite que não fez a ação agora: falta dado, o dono recusou ou ela já tinha começado. A proposta segue
// aberta e a pessoa lê o motivo no cartão ou na conversa.
type naoFeita struct{ motivo string }

func (*naoFeita) Error() string { return "a ação do cartão não foi feita" }

// textoPecaDeNovo vale quando a ferramenta não disse nada que sirva à pessoa.
const textoPecaDeNovo = "Não fiz ainda: o pedido está incompleto ou algo mudou desde a proposta. Peça de novo ao Caco."

// repetidor é o Roteirizado que guarda o que a última chamada, a ferramenta do cartão, devolveu.
type repetidor struct {
	equipe.Roteirizado
	devolvido *ia.Resultado
}

// Conversar atende ia.Modelo.
func (m *repetidor) Conversar(ctx context.Context, p ia.Pedido) (ia.Resposta, error) {
	if n := len(p.Mensagens); n > 0 && len(p.Mensagens[n-1].Resultados) > 0 {
		rs := p.Mensagens[n-1].Resultados
		m.devolvido = &rs[len(rs)-1]
	}
	return m.Roteirizado.Conversar(ctx, p)
}

// desfechoDoCartao diz à pessoa o que a ferramenta fez de fato: resposta sem erro não basta, ela pode só ter dito o que
// falta ("faltando") ou ter deixado o valor como estava ("resultado").
func desfechoDoCartao(resumo string, r *ia.Resultado) (string, error) {
	if r == nil {
		return "", errNaoExecutou
	}
	if r.Erro {
		return "", &naoFeita{motivo: motivoDaRecusa(r.Conteudo)}
	}
	if !json.Valid([]byte(r.Conteudo)) { // conta em texto o que fez: a importação do Drive só começa no aceite
		return strings.Replace(r.Conteudo, "Diga isso à pessoa; o", "O", 1), nil
	}
	var d struct {
		Faltando  []string `json:"faltando"`
		Resultado string   `json:"resultado"`
	}
	_ = json.Unmarshal([]byte(r.Conteudo), &d) // sem os campos, a ferramenta fez
	switch {
	case len(d.Faltando) > 0:
		return "", &naoFeita{motivo: "Não fiz ainda: falta " + nomesDosCampos(d.Faltando) + ". Peça de novo ao Caco com o que falta."}
	case d.Resultado == "divergencia":
		return "Não troquei o valor: a fonte não é certa, então abri uma pendência de divergência na pasta.", nil
	case d.Resultado == "igual":
		return "Já estava com esse valor; não mudei nada.", nil
	}
	return "Feito: " + resumo, nil
}

// motivoDaRecusa aproveita a frase da ferramenta: o que vem depois do ";" é instrução para o modelo, e a frase que cita
// ferramenta não serve à pessoa.
func motivoDaRecusa(frase string) string {
	frase, _, _ = strings.Cut(frase, ";")
	if frase = strings.TrimRight(strings.TrimSpace(frase), "."); frase == "" || strings.Contains(frase, "_") ||
		strings.Contains(strings.ToLower(frase), "ferramenta") {
		return textoPecaDeNovo
	}
	return "Não fiz ainda. " + frase + "."
}

func nomesDosCampos(campos []string) string {
	nomes := map[string]string{equipe.FaltaDescricao: "a descrição", equipe.FaltaResponsavel: "o responsável", equipe.FaltaPrazo: "o prazo"}
	out := make([]string, len(campos))
	for i, c := range campos {
		if out[i] = nomes[c]; out[i] == "" {
			out[i] = c
		}
	}
	return strings.Join(out, " e ")
}
