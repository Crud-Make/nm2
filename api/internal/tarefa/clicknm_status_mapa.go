package tarefa

import (
	"strings"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrRegraStatus é a regra do PUT .../status que vira 422; Faltam leva os status com tarefa sem destino.
type ErrRegraStatus struct {
	Titulo string
	Faltam []string
}

func (e *ErrRegraStatus) Error() string { return e.Titulo }

// Títulos de 422 do ajuste além dos da validação do conjunto.
const (
	tituloEspacoHerda   = "O espaço não herda status"
	tituloStatusAlheio  = "Status de outro nó"
	tituloDestinoMapa   = "Destino do mapa inválido"
	tituloStatusNaLista = "O status não vale nessa lista"
)

// ItemMapa diz para onde vão as tarefas de um status que deixa de valer (paraStatusId ou paraNome).
type ItemMapa struct {
	DeStatusID   string `json:"deStatusId"`
	ParaStatusID string `json:"paraStatusId"`
	ParaNome     string `json:"paraNome"`
}

// PedidoStatus é o corpo do PUT .../status.
type PedidoStatus struct {
	Proprios *bool           `json:"proprios"`
	Status   []EntradaStatus `json:"status"`
	Mapa     []ItemMapa      `json:"mapa"`
}

// saindo devolve, na ordem dos antigos, os ids que não ficam entre os pedidos.
func saindo(antigos []StatusLista, ficam map[string]bool) []string {
	saem := []string{}
	for _, s := range antigos {
		if !ficam[s.ID] {
			saem = append(saem, s.ID)
		}
	}
	return saem
}

// mapaPorOrigem indexa o mapa pelo status de origem (o destino é resolvido depois de gravar).
func mapaPorOrigem(mapa []ItemMapa) map[string]string {
	m := map[string]string{}
	for _, i := range mapa {
		destino := i.ParaStatusID
		if destino == "" {
			destino = "nome:" + strings.ToLower(strings.TrimSpace(i.ParaNome))
		}
		if destino != "nome:" {
			m[i.DeStatusID] = destino
		}
	}
	return m
}

// resolverMapa troca o destino de cada status que sai pelo id que vale depois da gravação; destino fora = 422.
func resolverMapa(saem []string, mapa map[string]string, destinos []StatusLista) (de, para []pgtype.UUID, err error) {
	porID, porNome := map[string]bool{}, map[string]string{}
	for _, s := range destinos {
		porID[s.ID] = true
		porNome["nome:"+strings.ToLower(s.Nome)] = s.ID
	}
	for _, id := range saem {
		alvo, ok := mapa[id]
		if !ok {
			continue
		}
		if nome, eNome := porNome[alvo]; eNome {
			alvo = nome
		}
		var d, p pgtype.UUID
		if !porID[alvo] || d.Scan(id) != nil || p.Scan(alvo) != nil {
			return nil, nil, &ErrRegraStatus{Titulo: tituloDestinoMapa}
		}
		de, para = append(de, d), append(para, p)
	}
	return de, para, nil
}
