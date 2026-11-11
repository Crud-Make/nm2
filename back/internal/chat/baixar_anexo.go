package chat

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/chat/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Anexo é o schema AnexoChat: o arquivo ou o áudio da mensagem, sem o caminho no disco.
type Anexo struct {
	ID              string `json:"id"`
	NomeArquivo     string `json:"nomeArquivo"`
	Mime            string `json:"mime"`
	Tamanho         int64  `json:"tamanho"`
	DuracaoSegundos *int32 `json:"duracaoSegundos,omitempty"`
}

const tituloAnexoNaoEncontrado = "Anexo não encontrado"

// anexosDe lê numa consulta só os anexos das mensagens, por mensagem.
func anexosDe(ctx context.Context, b Banco, tenant pgtype.UUID, mensagens []pgtype.UUID) (map[pgtype.UUID][]Anexo, error) {
	linhas, err := db.New(b).AnexosDasMensagens(ctx, db.AnexosDasMensagensParams{TenantID: tenant, Mensagens: mensagens})
	if err != nil {
		return nil, fmt.Errorf("anexos das mensagens: %w", err)
	}
	por := make(map[pgtype.UUID][]Anexo, len(linhas))
	for _, l := range linhas {
		a := Anexo{ID: l.ID.String(), NomeArquivo: l.NomeArquivo, Mime: l.Mime, Tamanho: l.Tamanho}
		if l.DuracaoSegundos.Valid {
			d := l.DuracaoSegundos.Int32
			a.DuracaoSegundos = &d
		}
		por[l.MensagemID] = append(por[l.MensagemID], a)
	}
	return por, nil
}

// midiaDoAnexo devolve a mídia de um anexo que quem pediu pode ver; de fora ou de outro tenant, ErrNaoEncontrada.
func midiaDoAnexo(ctx context.Context, b Banco, quem sessao.Identidade, anexo pgtype.UUID) (pgtype.UUID, error) {
	caminho, err := db.New(b).AnexoDoParticipante(ctx, db.AnexoDoParticipanteParams{UsuarioID: quem.UsuarioID, TenantID: quem.TenantID, ID: anexo})
	if errors.Is(err, pgx.ErrNoRows) {
		return pgtype.UUID{}, ErrNaoEncontrada
	}
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("anexo do participante: %w", err)
	}
	var id pgtype.UUID
	if err := id.Scan(caminho); err != nil {
		return pgtype.UUID{}, fmt.Errorf("caminho do anexo: %w", err)
	}
	return id, nil
}

// baixarAnexoHTTP serve o arquivo com o tipo gravado e nosniff (decisão 008); documento sai como download.
func baixarAnexoHTTP(b Banco, arq Arquivos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		quem, _ := sessao.Ler(r.Context())
		var id pgtype.UUID
		if id.Scan(r.PathValue("id")) != nil {
			sessao.Problema(w, http.StatusNotFound, tituloAnexoNaoEncontrado)
			return
		}
		midiaID, err := midiaDoAnexo(r.Context(), b, quem, id)
		if errors.Is(err, ErrNaoEncontrada) {
			sessao.Problema(w, http.StatusNotFound, tituloAnexoNaoEncontrado)
			return
		}
		if err != nil {
			falhar(w, r, "baixar anexo", err)
			return
		}
		arq.ServirAvulsa(w, r, quem.TenantID, midiaID, false)
	}
}
