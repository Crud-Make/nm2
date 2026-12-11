package funil

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/funil/internal/db"
	"github.com/Crud-Make/nm2/api/internal/listas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// corpoMaxPerda é o corpo-max de marcarLeadPerdido no contrato.
const corpoMaxPerda = 2048

// MotivosPerda são os rótulos dos motivos padrão (spec 061, item 3); quem vale é a lista motivo_perda do tenant.
var MotivosPerda = map[string]string{
	"preco": "Preço", "outro_escritorio": "Escolheu outro escritório", "sem_dinheiro": "Sem dinheiro agora",
	"momento": "Momento errado", "parou_de_responder": "Parou de responder", "nao_atendemos": "Não atendemos esse caso",
	"desistiu": "Desistiu", "sem_direito": "Não tinha direito", "prazo_perdido": "Prazo já perdido", "outro": "Outro",
}

// Perda é o pedido validado: a chave do motivo e o texto, só com "outro".
type Perda struct {
	Motivo string
	Texto  string
}

// validar aplica o item 3 na forma: motivo presente; "outro" exige o texto, até 500 caracteres.
func (p *Perda) validar() error {
	p.Texto = strings.TrimSpace(p.Texto)
	if p.Motivo == "" || len(p.Motivo) > 60 || (p.Motivo == "outro" && p.Texto == "") {
		return ErrMotivoPerda
	}
	if utf8.RuneCountInString(p.Texto) > maxMotivo {
		return ErrMotivoLongo
	}
	if p.Motivo != "outro" {
		p.Texto = ""
	}
	return nil
}

// CancelarRetornos cancela, na transação da perda, os retornos vivos do contato (agente.CancelarRetornosDoContato;
// injetado porque o agente já importa o funil).
type CancelarRetornos func(ctx context.Context, tx pgx.Tx, tenant, contato, usuario pgtype.UUID) error

// MarcarPerdido grava a perda, cancela os retornos vivos do contato e publica contato.perdido.v1, tudo numa transação
// (itens 4, 6, 8 e 15). A segunda marcação perde a corrida no UPDATE condicional e vira 409 (itens 5 e 14).
func MarcarPerdido(ctx context.Context, b Transacional, cancelar CancelarRetornos, quem sessao.Identidade, contato pgtype.UUID, p Perda) error {
	if err := p.validar(); err != nil {
		return err
	}
	ok, err := listas.Ativa(ctx, b, quem.TenantID, "motivo_perda", p.Motivo)
	if err != nil {
		return fmt.Errorf("ler motivos de perda: %w", err)
	}
	if !ok {
		return ErrMotivoPerda
	}
	return eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		q := db.New(tx)
		l, err := q.MarcarPerdido(ctx, db.MarcarPerdidoParams{
			TenantID: quem.TenantID, ContatoID: contato, PerdidoPor: quem.UsuarioID, Motivo: p.Motivo,
			MotivoTexto: pgtype.Text{String: p.Texto, Valid: p.Texto != ""},
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return estadoDaPerda(ctx, q, quem.TenantID, contato, ErrJaPerdido)
		}
		if err != nil {
			return fmt.Errorf("marcar perdido: %w", err)
		}
		if err := q.RegistrarEtapa(ctx, db.RegistrarEtapaParams{
			TenantID: quem.TenantID, ContatoID: contato, De: l.EtapaID, MovidoPor: quem.UsuarioID,
			Motivo: pgtype.Text{String: "perdido: " + p.Motivo, Valid: true},
		}); err != nil {
			return fmt.Errorf("registrar histórico de etapa: %w", err)
		}
		if err := cancelar(ctx, tx, quem.TenantID, contato, quem.UsuarioID); err != nil {
			return err
		}
		dados := eventos.Dados{"contatoId": contato.String(), "motivo": p.Motivo, "deEtapaId": l.EtapaID.String()}.
			ComID("perdidoPorId", quem.UsuarioID)
		chave := contato.String() + "|" + l.PerdidoEm.Time.UTC().Format(time.RFC3339Nano)
		return eventos.Publicar(ctx, tx, quem.TenantID, eventos.Evento{Nome: EventoPerdido, Chave: chave, Dados: dados})
	})
}

// estadoDaPerda explica o UPDATE que não gravou: fora do funil é 404; senão, o estado já é o oposto (409).
func estadoDaPerda(ctx context.Context, q *db.Queries, tenant, contato pgtype.UUID, conflito error) error {
	s, err := q.SituacaoNoFunil(ctx, db.SituacaoNoFunilParams{TenantID: tenant, ID: contato})
	if errors.Is(err, pgx.ErrNoRows) || (err == nil && s.Triagem.String != "lead") {
		return ErrContatoNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("ler posição no funil: %w", err)
	}
	return conflito
}

func marcarPerdidoHTTP(b Transacional, cancelar CancelarRetornos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		contato, ok := leadDoCaminho(w, r, b)
		if !ok {
			return
		}
		var c struct {
			Motivo string `json:"motivo"`
			Texto  string `json:"texto"`
		}
		if err := lerCorpo(r, &c); err != nil {
			recusarCorpo(w, err)
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := MarcarPerdido(r.Context(), b, cancelar, quem, contato, Perda{c.Motivo, c.Texto}); err != nil {
			falhar(w, r, "marcar perdido", err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
