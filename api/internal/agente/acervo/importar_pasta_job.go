package acervo

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/riverqueue/river"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// limiteImportacao é o teto de uma importação de pasta em segundo plano.
const limiteImportacao = 10 * time.Minute

// A importação retomada espera a sincronização do Drive, que o processo novo roda ao subir, de minuto em minuto.
const (
	esperaOcupado   = time.Minute
	rodadasRetomada = 30
)

// ImportadorDePasta é o módulo do Drive: a importação da pasta e a conta conectada, dita quando falta acesso.
type ImportadorDePasta interface {
	ImportarPasta(ctx context.Context, tenant pgtype.UUID, pastaID string) (drive.ResultadoPasta, error)
	VerSituacao(ctx context.Context, tenant pgtype.UUID) (drive.Situacao, error)
}

// ImportarPastaArgs é o job da pasta pedida ao Caco, um por pasta do escritório de cada vez.
type ImportarPastaArgs struct {
	TenantID  pgtype.UUID `json:"tenant_id" river:"unique"`
	PastaID   string      `json:"pasta_id" river:"unique"`
	UsuarioID pgtype.UUID `json:"usuario_id"`
}

// Kind identifica o job no River; mudar o nome órfã os jobs já na fila.
func (ImportarPastaArgs) Kind() string { return "acervo.importar_pasta" }

// Importacao é o worker do job acervo.importar_pasta.
type Importacao struct {
	river.WorkerDefaults[ImportarPastaArgs]
	pool   *pgxpool.Pool
	imp    ImportadorDePasta
	avisar equipe.Avisar
}

// NovaImportacao liga o worker ao Drive e à conversa da pessoa com o agente.
func NovaImportacao(pool *pgxpool.Pool, i ImportadorDePasta, av equipe.Avisar) *Importacao {
	return &Importacao{pool: pool, imp: i, avisar: av}
}

// Timeout dá ao job o prazo da importação; o padrão da fila é outro.
func (*Importacao) Timeout(*river.Job[ImportarPastaArgs]) time.Duration { return limiteImportacao }

// Work importa e avisa a pessoa; repetir é seguro, o que já está no acervo é pulado.
func (i *Importacao) Work(ctx context.Context, job *river.Job[ImportarPastaArgs]) error {
	a := job.Args
	quem := sessao.Identidade{TenantID: a.TenantID, UsuarioID: a.UsuarioID}
	return equipe.Demorada(ctx, i.pool, job, quem, i.avisar, func() (string, bool, error) {
		r, err := i.imp.ImportarPasta(ctx, a.TenantID, a.PastaID)
		if err != nil {
			slog.WarnContext(ctx, "acervo.importar_pasta", "tenant_id", a.TenantID.String(), "erro", err)
		}
		if n := len(job.AttemptedBy); errors.Is(err, drive.ErrOcupado) && n > 1 && n < rodadasRetomada {
			return "", true, river.JobSnooze(esperaOcupado)
		}
		texto, repete := i.texto(ctx, a.TenantID, a.PastaID, r, err)
		return texto, repete, err
	})
}

// texto diz o desfecho à pessoa; repete é a falha sem nome aqui, a do banco ou do Google no meio.
func (i *Importacao) texto(ctx context.Context, t pgtype.UUID, id string, r drive.ResultadoPasta, err error) (texto string, repete bool) {
	switch {
	case errors.Is(err, drive.ErrSemAcesso):
		conta := "a conta do Drive conectada"
		if s, err := i.imp.VerSituacao(ctx, t); err == nil && s.Endereco != "" {
			conta += " (" + s.Endereco + ")"
		}
		return fmt.Sprintf("Não consegui abrir a pasta %s: ela precisa ser compartilhada com %s. Compartilhe e me mande o link de novo.", id, conta), false
	case errors.Is(err, drive.ErrForaDasPermitidas):
		return "Não importei a pasta " + id + ": ela não está entre as pastas que o Caco lê. O administrador acrescenta em Conexões, no cartão do Google Drive.", false
	case errors.Is(err, drive.ErrDesconectado):
		return "Não consegui importar a pasta " + id + ": o Google Drive não está conectado.", false
	case errors.Is(err, drive.ErrOcupado):
		return "Não importei a pasta " + id + " agora: a sincronização do Drive está rodando. Me mande o link de novo em alguns minutos.", false
	case err != nil:
		return "Não consegui terminar a importação da pasta " + id + ". Tente de novo mais tarde.", !errors.Is(err, context.DeadlineExceeded)
	}
	fim, falta := "concluída", ""
	if r.NaoVieram > 0 {
		fim, falta = "feita em parte", fmt.Sprintf(" O Google não entregou %d agora; me mande o link de novo mais tarde.", r.NaoVieram)
	}
	if r.Resta {
		fim, falta = "feita em parte", falta+" Ainda há arquivos por importar: me mande o link de novo para continuar."
	}
	return fmt.Sprintf("Importação da pasta %s %s: %d arquivos encontrados, %d importados, %d já estavam no acervo, %d pulados.%s Ficam na base interna; o Pedro acha e vincula pela Controladoria.",
		r.Nome, fim, r.Encontrados, r.Importados, r.JaTinha, r.Pulados, falta), false
}
