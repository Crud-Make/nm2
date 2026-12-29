package analise

import (
	"context"
	"encoding/json"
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

// enxugar tira itens de todas as partes por igual até caber na voz e soma os tirados em ForaDaLista; se nem sem item
// cabe, saem as contagens por pessoa e por motivo. O total de cada parte fica sempre.
func enxugar(o painel.Operacao) painel.Operacao {
	for n := itensNaVoz; n >= -1; n-- {
		for i := range o.Partes {
			p := &o.Partes[i]
			p.Itens = p.Itens[:min(len(p.Itens), max(n, 0))]
			p.ForaDaLista = p.Total - len(p.Itens)
			if n < 0 {
				p.PorPessoa, p.PorMotivo = nil, nil
			}
		}
		if b, err := json.Marshal(o); err == nil && utf8.RuneCount(b) <= runasNaVoz {
			break
		}
	}
	return o
}
