// Package gatilho leva ao motor de automações (spec 018) os eventos dos outros módulos, sem depender deles.
package gatilho

import (
	"context"
	"fmt"
	"slices"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/riverdriver/riverpgxv5"

	"github.com/Crud-Make/nm2/api/internal/automacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// Gatilho é o que dispara a regra; o nome é o do contrato (GatilhoAutomacao).
type Gatilho string

// Gatilhos com motor: os quatro de evento chegam por Emitir; SemResposta vem da varredura do módulo automacao.
const (
	LeadRecebido      Gatilho = "lead.recebido"
	MensagemRecebida  Gatilho = "mensagem.recebida"
	ReuniaoMarcada    Gatilho = "reuniao.marcada"
	ReuniaoDesmarcada Gatilho = "reuniao.desmarcada"
	SemResposta       Gatilho = "sem_resposta"
)

// Todos é a fonte única dos gatilhos aceitos: o contrato e o teste conferem contra ela.
var Todos = []Gatilho{LeadRecebido, MensagemRecebida, ReuniaoMarcada, ReuniaoDesmarcada, SemResposta}

// Valido diz se o gatilho tem motor.
func Valido(g string) bool { return slices.Contains(Todos, Gatilho(g)) }

// Fato é uma ocorrência do evento. Chave é estável por evento (id da mensagem, da chegada, da reunião): repetir o
// mesmo fato não executa a regra de novo. Só ids: canal, origem, etiquetas e o texto o motor lê na hora, para o job
// não guardar dado do cliente.
type Fato struct {
	Chave      string      `json:"chave"`
	ConversaID pgtype.UUID `json:"conversaId"`
	FonteID    pgtype.UUID `json:"fonteId,omitzero"`    // lead.recebido: a fonte da captação (spec 011)
	MensagemID pgtype.UUID `json:"mensagemId,omitzero"` // mensagem.recebida: a mensagem do cliente
}

// DispararArgs é o job que confere as regras ligadas do gatilho contra o fato.
type DispararArgs struct {
	TenantID pgtype.UUID `json:"tenantId"`
	Gatilho  Gatilho     `json:"gatilho"`
	Fato     Fato        `json:"fato"`
}

// Kind identifica o job no River.
func (DispararArgs) Kind() string { return "automacao.disparar" }

// PorRegra marca o contexto de quem executa ação de regra: o que acontecer ali não dispara regra (anti-laço, item 13).
// A marca é a do barramento (spec 043, cenário 4), para atravessar os jobs dos eventos.
func PorRegra(ctx context.Context) context.Context { return eventos.PorRegra(ctx) }

// fila só insere jobs (sem pool): o job nasce na transação de quem gerou o evento e some no rollback.
var fila = sync.OnceValues(func() (*river.Client[pgx.Tx], error) {
	return river.NewClient(riverpgxv5.New(nil), &river.Config{})
})

// Emitir grava, na transação de quem gerou os fatos, um job por fato se alguma regra ligada assina o gatilho.
func Emitir(ctx context.Context, tx pgx.Tx, tenantID pgtype.UUID, g Gatilho, fatos ...Fato) error {
	if len(fatos) == 0 || eventos.CausadoPorRegra(ctx) {
		return nil
	}
	existe, err := db.New(tx).ExisteRegraAtiva(ctx, db.ExisteRegraAtivaParams{TenantID: tenantID, Gatilho: string(g)})
	if err != nil {
		return fmt.Errorf("regras do gatilho %s: %w", g, err)
	}
	if !existe {
		return nil
	}
	cliente, err := fila()
	if err != nil {
		return fmt.Errorf("cliente da fila: %w", err)
	}
	params := make([]river.InsertManyParams, len(fatos))
	for i, f := range fatos {
		params[i] = river.InsertManyParams{Args: DispararArgs{TenantID: tenantID, Gatilho: g, Fato: f}}
	}
	if _, err := cliente.InsertManyTx(ctx, tx, params); err != nil {
		return fmt.Errorf("enfileirar gatilho %s: %w", g, err)
	}
	return nil
}
