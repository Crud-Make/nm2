package minutas

import (
	"encoding/json"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/minutas/internal/db"
)

// motivoDescartada é a linha da Análise que o advogado descartou: o contrato só tem gerando, pronta, falhou e erro.
const motivoDescartada = "a análise foi descartada"

// motivoSigilosa é a linha da Análise sigilosa que quem pede não vê (a mesma regra do GET /v1/minutas/{id}).
const motivoSigilosa = "análise sigilosa"

// LinhaLote é o schema LinhaLote do contrato: na análise, um contato; na mala direta, uma linha da planilha.
type LinhaLote struct {
	Numero      int               `json:"numero"`
	ContatoID   string            `json:"contatoId,omitempty"`
	ContatoNome string            `json:"contatoNome,omitempty"`
	MinutaID    string            `json:"minutaId,omitempty"`
	Estado      string            `json:"estado"`
	Motivo      string            `json:"motivo,omitempty"`
	Valores     map[string]string `json:"valores"`
}

// linhasAnalise monta uma linha por Análise (na ordem do pedido): o número é a posição do contato, os valores as
// respostas gravadas (coluna sem resposta, ou ainda gerando, fica vazia); a sigilosa que q não vê sai sem valores.
func linhasAnalise(q Quem, colunas []string, contatos []pgtype.UUID, linhas []db.Minuta, minutas []Minuta) []LinhaLote {
	out := make([]LinhaLote, 0, len(linhas))
	for i, l := range linhas {
		mi := minutas[i]
		linha := LinhaLote{
			Numero: slices.Index(contatos, l.ContatoID) + 1, ContatoID: mi.ContatoID, ContatoNome: mi.ContatoNome,
			MinutaID: mi.ID, Estado: mi.Estado, Motivo: mi.MotivoFalha, Valores: valoresGravados(colunas, l.ValoresColunas),
		}
		if linha.Estado == EstadoDescartada {
			linha.Estado, linha.Motivo = EstadoFalhou, motivoDescartada
		}
		if !q.ve(l) {
			linha.Motivo, linha.Valores = motivoSigilosa, valoresGravados(colunas, nil)
		}
		out = append(out, linha)
	}
	return out
}

// valoresGravados lê valores_colunas e devolve uma chave por coluna do lote, vazia quando não há resposta.
func valoresGravados(colunas []string, gravado []byte) map[string]string {
	lidos := map[string]string{}
	if len(gravado) > 0 {
		_ = json.Unmarshal(gravado, &lidos) // o back grava o JSON; ilegível fica como sem resposta
	}
	valores := make(map[string]string, len(colunas))
	for _, c := range colunas {
		valores[c] = lidos[c]
	}
	return valores
}
