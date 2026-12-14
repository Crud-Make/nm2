package midia

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/midia/internal/db"
)

// validadeMediaID é quanto a Meta guarda a mídia recebida (doc "media": 7 dias); depois, indisponível.
const validadeMediaID = 7 * 24 * time.Hour

// Baixador é o worker do job midia.baixar.
type Baixador struct {
	river.WorkerDefaults[BaixarArgs]
	m     *Modulo
	busca buscador
}

// NewBaixador recebe quem dá o token do WhatsApp; o Instagram baixa pela payload.url sem token.
func NewBaixador(m *Modulo, token TokenWhatsApp, evolution BaixarEvolution) *Baixador {
	return &Baixador{m: m, busca: buscador{cliente: &http.Client{}, graph: graphPadrao, token: token, evolution: evolution}}
}

// Timeout cobre o download de 100 MB; o padrão do River (1 min) não basta.
func (*Baixador) Timeout(*river.Job[BaixarArgs]) time.Duration { return 5 * time.Minute }

// Work tenta de novo com o backoff do River enquanto o media id vale; depois marca indisponível.
func (b *Baixador) Work(ctx context.Context, job *river.Job[BaixarArgs]) error {
	var tenant, mensagem pgtype.UUID
	if tenant.Scan(job.Args.TenantID) != nil || mensagem.Scan(job.Args.MensagemID) != nil {
		return river.JobCancel(errors.New("ids do job inválidos"))
	}
	err := b.baixar(ctx, tenant, mensagem, job.Args.Canal)
	if err == nil {
		return nil
	}
	vencido := time.Since(job.Args.RecebidaEm) > validadeMediaID || job.Attempt >= job.MaxAttempts
	if !errors.Is(err, errDefinitivo) && !vencido {
		return err
	}
	slog.WarnContext(ctx, "midia indisponivel", "tenant_id", job.Args.TenantID, "mensagem_id", job.Args.MensagemID, "erro", err)
	q := db.New(b.m.pool)
	md, errLer := q.MidiaDaMensagem(ctx, db.MidiaDaMensagemParams{TenantID: tenant, MensagemID: mensagem})
	if errLer != nil {
		return fmt.Errorf("buscar mídia: %w", errLer)
	}
	if _, err := q.MarcarIndisponivel(ctx, db.MarcarIndisponivelParams{TenantID: tenant, ID: md.ID}); err != nil {
		return fmt.Errorf("marcar indisponível: %w", err)
	}
	return nil
}

// baixar não segura transação: o download é chamada externa.
func (b *Baixador) baixar(ctx context.Context, tenant, mensagem pgtype.UUID, canal string) error {
	q := db.New(b.m.pool)
	md, err := q.MidiaDaMensagem(ctx, db.MidiaDaMensagemParams{TenantID: tenant, MensagemID: mensagem})
	if err != nil {
		return fmt.Errorf("buscar mídia: %w", err)
	}
	if md.Estado != estadoBaixando {
		return nil // outra tentativa já resolveu
	}
	corpo, err := b.busca.abrir(ctx, tenant, canal, md.IDMeta.String)
	if err != nil {
		return err
	}
	defer corpo.Close() //nolint:errcheck // só leitura
	leitor := bufio.NewReaderSize(io.LimitReader(corpo, MaximoUpload+1), 512)
	cabeca, _ := leitor.Peek(512) // arquivo menor que 512 bytes volta inteiro, com io.EOF
	g, err := b.m.arquivos.Gravar(tenant.String(), leitor)
	if err != nil {
		return err
	}
	if g.Tamanho > MaximoUpload {
		b.m.arquivos.Descartar(tenant.String(), g)
		return fmt.Errorf("%w: acima de %d MB", errDefinitivo, MaximoUpload/mb)
	}
	if err := b.m.arquivos.Fixar(tenant.String(), g, md.ID.String()); err != nil {
		return err
	}
	_, err = q.MarcarDisponivel(ctx, db.MarcarDisponivelParams{
		Mime: mimeRecebido(cabeca, md.NomeArquivo.String, md.Mime), Tamanho: g.Tamanho, Sha256: g.Soma, TenantID: tenant, ID: md.ID,
	})
	if err != nil {
		return fmt.Errorf("marcar disponível: %w", err)
	}
	return nil
}

// mimeRecebido prefere o que os bytes provam; quando os bytes não dizem, fica o que a Meta informou.
func mimeRecebido(cabeca []byte, nome, daMeta string) string {
	if m := detectar(cabeca, nome); m != "application/octet-stream" && m != "application/zip" {
		return m
	}
	return daMeta
}
