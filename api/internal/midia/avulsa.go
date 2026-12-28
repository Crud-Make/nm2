package midia

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"path"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Mídia avulsa: o arquivo que não pertence a uma mensagem, como o anexo da pasta do cliente (spec 031-D).

// prazoConferirLinha é o teto da consulta de RemoverArquivo, que roda depois do commit de quem chama.
const prazoConferirLinha = 5 * time.Second

// ErrMidiaNaoEncontrada diz que a mídia avulsa não existe neste tenant.
var ErrMidiaNaoEncontrada = errors.New("mídia não encontrada")

// MimeDe diz o tipo do arquivo pelos bytes; o nome só desempata dentro da família (Office).
func MimeDe(dados []byte, nome string) string { return detectar(dados, nome) }

// GuardarAvulsa grava o arquivo e a linha em midias, sem mensagem, na transação de quem chama.
func (m *Modulo) GuardarAvulsa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, dados []byte, mime, nome string) (pgtype.UUID, error) {
	p, err := m.GravarParcial(tenant, bytes.NewReader(dados), int64(len(dados)))
	if err != nil {
		return pgtype.UUID{}, err
	}
	defer p.Fechar()
	return m.GuardarParcial(ctx, tx, tenant, p, mime, nome)
}

// GuardarParcial é o GuardarAvulsa do arquivo que já está no disco: só muda o nome, sem copiar.
func (m *Modulo) GuardarParcial(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, p *Parcial, mime, nome string) (pgtype.UUID, error) {
	return m.Guardar(ctx, tx, tenant, pgtype.UUID{}, Pronta{Arquivo: p, Mime: mime, NomeArquivo: nome}, "", false)
}

// ApagarAvulsa tira a linha na transação de quem chama; o arquivo sai depois do commit, com RemoverArquivo. A mídia que
// outro registro ainda usa fica com ele: a tarefa e a pasta do cliente dividem o anexo (spec 100).
func (m *Modulo) ApagarAvulsa(ctx context.Context, tx pgx.Tx, tenant, id pgtype.UUID) error {
	var n int64
	// Savepoint: a recusa da chave estrangeira não derruba a transação de quem chama.
	err := pgx.BeginFunc(ctx, tx, func(tx pgx.Tx) (err error) {
		n, err = db.New(tx).ApagarMidiaAvulsa(ctx, db.ApagarMidiaAvulsaParams{TenantID: tenant, ID: id})
		return err
	})
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok && pg.Code == "23503" {
		return nil
	}
	if err != nil {
		return fmt.Errorf("apagar mídia avulsa: %w", err)
	}
	if n == 0 {
		return ErrMidiaNaoEncontrada
	}
	return nil
}

// RemoverArquivo apaga o arquivo do disco; se falhar, sobra um arquivo sem linha, que ninguém alcança. Com a linha ainda
// em midias (ApagarAvulsa a deixou para outro registro), o arquivo fica.
func (m *Modulo) RemoverArquivo(tenant, id pgtype.UUID) error {
	ctx, cancel := context.WithTimeout(context.Background(), prazoConferirLinha)
	defer cancel()
	switch _, err := db.New(m.pool).MidiaAvulsa(ctx, db.MidiaAvulsaParams{TenantID: tenant, ID: id}); {
	case err == nil:
		return nil
	case !errors.Is(err, pgx.ErrNoRows):
		return fmt.Errorf("conferir a mídia antes de remover o arquivo: %w", err)
	}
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
