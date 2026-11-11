package midia

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/midia/internal/db"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
)

// Mídia avulsa: o arquivo que não pertence a uma mensagem, como o anexo da pasta do cliente (spec 031-D).

// ErrMidiaNaoEncontrada diz que a mídia avulsa não existe neste tenant.
var ErrMidiaNaoEncontrada = errors.New("mídia não encontrada")

// MimeDe diz o tipo do arquivo pelos bytes; o nome só desempata dentro da família (Office).
func MimeDe(dados []byte, nome string) string { return detectar(dados, nome) }

// GuardarAvulsa grava o arquivo e a linha em midias, sem mensagem, na transação de quem chama.
func (m *Modulo) GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error) {
	return m.Guardar(ctx, tx, tenant, pgtype.UUID{}, Pronta{Dados: dados, Mime: mime, NomeArquivo: nome}, "", false)
}

// ApagarAvulsa tira a linha na transação de quem chama; o arquivo sai depois do commit, com RemoverArquivo.
func (m *Modulo) ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error {
	n, err := db.New(tx).ApagarMidiaAvulsa(ctx, db.ApagarMidiaAvulsaParams{TenantID: tenant, ID: id})
	if err != nil {
		return fmt.Errorf("apagar mídia avulsa: %w", err)
	}
	if n == 0 {
		return ErrMidiaNaoEncontrada
	}
	return nil
}

// RemoverArquivo apaga o arquivo do disco; se falhar, sobra um arquivo sem linha, que ninguém alcança.
func (m *Modulo) RemoverArquivo(tenant, id pgtype.UUID) error {
	return m.arquivos.Remover(tenant.String(), id.String())
}

// ServirAvulsa responde com o arquivo da mídia avulsa do tenant; quem chama já conferiu que ela é do recurso pedido.
func (m *Modulo) ServirAvulsa(w http.ResponseWriter, r *http.Request, tenant, id pgtype.UUID, baixar bool) {
	md, err := db.New(m.pool).MidiaAvulsa(r.Context(), db.MidiaAvulsaParams{TenantID: tenant, ID: id})
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		sessao.Problema(w, http.StatusNotFound, "midia nao encontrada")
		return
	case err != nil:
		falhar(w, r, "buscar midia avulsa", err)
		return
	}
	f, err := m.arquivos.Abrir(tenant.String(), md.ID.String())
	if err != nil {
		falhar(w, r, "abrir midia avulsa", err)
		return
	}
	defer f.Close() //nolint:errcheck // só leitura
	cabecalhos(w.Header(), db.MidiaDaMensagemRow(md), baixar)
	http.ServeContent(w, r, "", time.Time{}, f)
}

// Remover apaga o arquivo final do id.
func (d *disco) Remover(tenant, id string) error {
	if err := d.raiz.Remove(path.Join(tenant, id)); err != nil {
		return fmt.Errorf("remover arquivo: %w", err)
	}
	return nil
}
