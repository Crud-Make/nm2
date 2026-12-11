package conversa

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conversa/internal/db"
)

// JanelaParada é a janela única do silêncio (spec 015, item 7): em risco depois dela, crítica depois de três.
const JanelaParada = 24 * time.Hour

// Faixas, vez e motivos da conversa parada, como no contrato.
const (
	FaixaEmRisco            = "em_risco"
	FaixaCritica            = "critica"
	VezEscritorio           = "escritorio"
	VezCliente              = "cliente"
	MotivoSilencio          = "silencio"
	MotivoReuniaoSemRetorno = "reuniao_sem_retorno"
)

// Tipos do contato: cliente tem processo vinculado, lead não (spec 015, itens 1 e 2).
const (
	TipoLead    = "lead"
	TipoCliente = "cliente"
)

// Parada é a conversa que esfriou; nil no Resumo quer dizer em dia.
type Parada struct {
	Faixa  string    // FaixaEmRisco ou FaixaCritica
	Desde  time.Time // última mensagem real, ou fim da reunião sem retorno
	Vez    string    // de quem é a vez de responder
	Motivo string    // MotivoSilencio ou MotivoReuniaoSemRetorno
}

// janelaSQL é a JanelaParada no tipo interval do Postgres.
func janelaSQL() pgtype.Interval {
	return pgtype.Interval{Microseconds: JanelaParada.Microseconds(), Valid: true}
}

// paradaDe monta a parada das colunas calculadas pela consulta; faixa vazia é conversa em dia.
func paradaDe(faixa, motivo, direcao string, desde pgtype.Timestamptz) *Parada {
	if faixa == "" {
		return nil
	}
	p := &Parada{Faixa: faixa, Desde: desde.Time, Motivo: motivo, Vez: VezEscritorio}
	if p.Motivo != MotivoReuniaoSemRetorno && direcao == "saida" { // o escritório falou por último
		p.Vez = VezCliente
	}
	return p
}

// tipoValido aceita vazio (todos), lead ou cliente.
func tipoValido(tipo string) bool {
	return tipo == "" || tipo == TipoLead || tipo == TipoCliente
}

// buscarParadas lê só as em risco ou críticas: crítica primeiro, a mais fria primeiro; vale em qualquer aba.
func buscarParadas(ctx context.Context, q *db.Queries, tenantID pgtype.UUID, f Filtro, t termos, n int32) ([]db.ListarConversasRow, error) {
	critica, em, id, err := f.Cursor.posicaoParada()
	if err != nil {
		return nil, err
	}
	p := db.ListarParadasParams{SoFavoritas: f.SoFavoritas, SoEsperando: f.SoEsperando, Arquivadas: f.Arquivadas,
		TenantID: tenantID, Canal: textoOuNulo(f.Canal), SoNaoLidas: f.SoNaoLidas, Busca: t.texto, Digitos: t.digitos,
		Tipo: textoOuNulo(f.Tipo), Numero: f.Numero, Etiquetas: etiquetasOuNulo(f.Etiquetas), ModoOu: f.ModoOu,
		ComConsulta: f.ComConsulta, Agente: f.Agente, Janela: janelaSQL(), CursorCritica: critica, CursorEm: em, CursorID: id, Limite: n,
	}
	p.Atendimento, p.AssumidaPor = corteDaAba(f)
	linhas, err := q.ListarParadas(ctx, p)
	if err != nil {
		return nil, fmt.Errorf("listar paradas: %w", err)
	}
	convertidas := make([]db.ListarConversasRow, len(linhas))
	for i, l := range linhas {
		convertidas[i] = db.ListarConversasRow(l) // mesmas colunas da ListarConversas
	}
	return convertidas, nil
}
