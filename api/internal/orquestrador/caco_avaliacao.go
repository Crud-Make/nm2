package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// motivoMaxAvaliacao é o teto do "o que errou?" (o CHECK do banco é o mesmo).
const motivoMaxAvaliacao = 300

// CacoAvaliacao é o schema CacoAvaliacao do contrato.
type CacoAvaliacao struct {
	MensagemID string `json:"mensagemId"`
	Nota       int16  `json:"nota"`
	Motivo     string `json:"motivo,omitempty"`
}

// AvaliarResposta grava o 👍/👎 da pessoa numa resposta do Caco e o aprendizado que entra no prompt dele:
// 👎 com motivo vira memória "correcao"; 👍 vira "acerto" só se a resposta usou ferramenta. Reavaliar troca a anterior.
func (n *Interno) AvaliarResposta(ctx context.Context, quem sessao.Identidade, mensagem pgtype.UUID, nota int16, motivo string) (CacoAvaliacao, error) {
	err := pgx.BeginFunc(ctx, n.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.MensagemDoCacoParaAvaliar(ctx, db.MensagemDoCacoParaAvaliarParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, ID: mensagem})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("resposta do Caco para avaliar: %w", err)
		}
		if _, err := q.GravarCacoAvaliacao(ctx, db.GravarCacoAvaliacaoParams{TenantID: quem.TenantID, MensagemID: mensagem,
			UsuarioID: quem.UsuarioID, Nota: nota, Motivo: pgtype.Text{String: motivo, Valid: motivo != ""}}); err != nil {
			return fmt.Errorf("gravar avaliação do Caco: %w", err)
		}
		if err := q.EsquecerMemoriasDaAvaliacao(ctx, db.EsquecerMemoriasDaAvaliacaoParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, MensagemID: mensagem}); err != nil {
			return fmt.Errorf("trocar aprendizado da avaliação: %w", err)
		}
		tipo, texto := aprendizado(nota, motivo, m.Pergunta, m.Texto, m.UsouFerramenta)
		if tipo == "" {
			return nil
		}
		if _, err := q.InserirCacoMemoria(ctx, db.InserirCacoMemoriaParams{TenantID: quem.TenantID, UsuarioID: quem.UsuarioID,
			Tipo: tipo, Texto: texto, OrigemMensagemID: mensagem}); err != nil {
			return fmt.Errorf("gravar aprendizado da avaliação: %w", err)
		}
		return nil
	})
	if err != nil {
		return CacoAvaliacao{}, err
	}
	slog.InfoContext(ctx, "caco.avaliado", "tenant_id", quem.TenantID.String(), "nota", nota, "com_motivo", motivo != "")
	return CacoAvaliacao{MensagemID: mensagem.String(), Nota: nota, Motivo: motivo}, nil
}

// aprendizado monta a memória da avaliação; tipo vazio = nada a lembrar. Cabe nos 500 caracteres da memória.
func aprendizado(nota int16, motivo, pergunta, resposta string, usouFerramenta bool) (tipo, texto string) {
	switch {
	case nota < 0 && motivo != "":
		return "correcao", cortar(fmt.Sprintf("Errei ao responder %q (eu disse: %q). O que errou: %s. Não repetir.",
			cortar(pergunta, 80), cortar(resposta, 80), motivo), textoMaxMemoria-1)
	case nota > 0 && usouFerramenta:
		return "acerto", fmt.Sprintf("Acertei ao responder %q consultando o sistema; repetir o caminho.", cortar(pergunta, 300))
	}
	return "", ""
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}
