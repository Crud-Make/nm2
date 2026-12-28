package ligacao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/ligacao/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
)

// falha é o fim sem parecer: codigo vai no evento (enum, sem dado pessoal), texto no motivo que a tela mostra.
type falha struct {
	codigo, texto string
	naoGravada    bool // nao_gravada em vez de falhou
	temporaria    bool // o River tenta de novo antes de encerrar
}

func (f *falha) Error() string { return "ligacao: " + f.codigo }

var (
	falhaCurta           = &falha{codigo: "audio_curto", texto: "áudio curto demais", naoGravada: true}
	falhaTeto            = &falha{codigo: "teto", texto: "teto de gasto da IA do mês atingido"}
	falhaCredencial      = &falha{codigo: "credencial", texto: "o serviço de IA está indisponível agora"}
	falhaTranscricaoFora = &falha{codigo: "transcricao_fora", texto: "o serviço de transcrição não respondeu", temporaria: true}
	falhaIAFora          = &falha{codigo: "ia_fora", texto: "o serviço de IA não respondeu", temporaria: true}
	falhaFormato         = &falha{codigo: "formato", texto: "não ficou pronto"}
	falhaSemAudio        = &falha{codigo: "sem_audio", texto: "a gravação não foi encontrada"}
	falhaInterna         = &falha{codigo: "interna", texto: "não ficou pronto"}
)

// prazoGravarFalha: a falha grava num contexto próprio, porque o do job pode já ter vencido e a ligação ficaria ouvindo.
const prazoGravarFalha = 5 * time.Second

// encerrar grava nao_gravada ou falhou só se ainda ouvindo; o job repetido não muda nada.
func (s *Servico) encerrar(ctx context.Context, tenant, id pgtype.UUID, f *falha) error {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoGravarFalha)
	defer cancelar()
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		qt := s.q.WithTx(tx)
		motivo := pgtype.Text{String: f.texto, Valid: true}
		if f.naoGravada {
			_, err := qt.MarcarNaoGravada(ctx, db.MarcarNaoGravadaParams{Motivo: motivo, ID: id, TenantID: tenant})
			return err
		}
		l, err := qt.MarcarFalhou(ctx, db.MarcarFalhouParams{Motivo: motivo, ID: id, TenantID: tenant})
		if err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoFalhou, Chave: chaveEvento(l),
			Dados: eventos.Dados{"ligacaoId": id.String(), "motivo": f.codigo}})
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("encerrar ligação: %w", err)
	}
	return nil
}

// concluir grava o parecer e o estado pronto (item 4).
func (s *Servico) concluir(ctx context.Context, tenant, id pgtype.UUID, p Parecer, modelo string) error {
	bruto, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("codificar parecer: %w", err)
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		l, err := s.q.WithTx(tx).MarcarPronto(ctx, db.MarcarProntoParams{
			Parecer: bruto, Modelo: pgtype.Text{String: modelo, Valid: true}, ID: id, TenantID: tenant,
		})
		if err != nil {
			return err
		}
		return eventos.Publicar(ctx, tx, tenant, eventos.Evento{Nome: eventoPronta, Chave: chaveEvento(l),
			Dados: eventos.Dados{"ligacaoId": id.String()}})
	})
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("concluir ligação: %w", err)
	}
	return nil
}

// chaveEvento muda a cada rodada: o mesmo fato da mesma rodada sai uma vez só.
func chaveEvento(l db.Ligacao) string { return l.ID.String() + ":" + strconv.Itoa(int(l.Tentativas)) }
