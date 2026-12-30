package analise

import (
	"context"
	"encoding/json"
	"slices"
	"time"
	"unicode/utf8"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/painel"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FerramentasDeLeitura são as da Análise que a voz ao vivo usa (spec 113, item 7).
var FerramentasDeLeitura = []ia.Ferramenta{VerOperacao}

const (
	runasNaVoz = 2800 // a voz corta em 3000 (caco.VozAoVivo.Executar), já com o delimitador <conteudo>
	itensNaVoz = 10
)

// ExecutarLeitura roda ver_operacao fora do laço do modelo; tratada=false se não for ela ou se a operação não estiver ligada.
func (a *Agente) ExecutarLeitura(ctx context.Context, quem sessao.Identidade, nome string, entrada json.RawMessage) (ia.Resultado, bool) {
	if nome != VerOperacao.Nome || a.op == nil {
		return ia.Resultado{}, false
	}
	return a.verOperacao(ctx, ia.Chamada{Nome: nome, Entrada: entrada}, equipe.Pedido{Quem: quem, Agora: time.Now()}, enxugar), true
}

// enxugar tira itens de todas as partes por igual até caber na voz e soma os tirados em ForaDaLista. Se nem um item por
// parte cabe, sai a contagem por pessoa e a lista volta; se ainda não cabe, sai a por motivo. O total fica sempre.
func enxugar(o painel.Operacao) painel.Operacao {
	inteiras := slices.Clone(o.Partes)
	cortar := func(n int) bool {
		for i, p := range inteiras {
			p.Itens = p.Itens[:min(len(p.Itens), n)]
			p.ForaDaLista = p.Total - len(p.Itens)
			o.Partes[i] = p
		}
		b, err := json.Marshal(o)
		return err == nil && utf8.RuneCount(b) <= runasNaVoz
	}
	for n := itensNaVoz; n > 0; n-- {
		if cortar(n) {
			return o
		}
	}
	for i := range inteiras {
		inteiras[i].PorPessoa = nil
	}
	for n := itensNaVoz; n >= 0; n-- {
		if cortar(n) {
			return o
		}
	}
	for i := range inteiras {
		inteiras[i].PorMotivo = nil
	}
	cortar(0)
	return o
}
