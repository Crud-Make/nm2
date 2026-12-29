package conhecimento

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/microsoft"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// corpoMaximoDoEmail corta o e-mail gigante (newsletter, cadeia longa) antes de indexar.
const corpoMaximoDoEmail = 100_000

// MemoriaDoEmail guarda cada e-mail novo do Gmail como material da base de conhecimento: o acervo do chat interno
// passa a responder por ele. Não é ligado a nenhum agente de atendimento, então o cliente nunca recebe trecho de
// e-mail. O nome leva o id do Gmail: a leitura repetida bate no nome único e não duplica.
func (s *Servico) MemoriaDoEmail(arq controladoria.Arquivos, movs func(context.Context, pgtype.UUID, pgtype.UUID, pgtype.UUID, microsoft.Email)) func(context.Context, pgtype.UUID, microsoft.Email) {
	sp, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		sp = time.FixedZone("-03", -3*60*60)
	}
	return func(ctx context.Context, tenant pgtype.UUID, e microsoft.Email) {
		if strings.TrimSpace(e.Texto) == "" && strings.TrimSpace(e.Assunto) == "" {
			return
		}
		// a fonte precisa de um autor (criada_por): o admin mais antigo do escritório
		admin, err := db.New(s.pool).AdminMaisAntigo(ctx, tenant)
		if err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: sem admin para assinar a fonte", "tenant_id", tenant.String(), "erro", err)
			return
		}
		quando := e.RecebidoEm.In(sp).Format("02/01/2006 15:04")
		nome := primeirasRunas(fmt.Sprintf("E-mail %s · %s", quando, primeirasRunas(e.Assunto, 60)), 100) + " · " + primeirasRunas(strings.TrimPrefix(e.ID, "gmail:"), 16)
		texto := primeirasRunas(fmt.Sprintf("E-mail recebido em %s\nDe: %s\nAssunto: %s\n\n%s", quando, e.Remetente, e.Assunto, e.Texto), corpoMaximoDoEmail)
		quem := sessao.Identidade{TenantID: tenant, UsuarioID: admin}
		// a pasta do cliente quando o remetente é o e-mail cadastrado de uma pasta ativa
		cliente, err := db.New(s.pool).PastaDoRemetente(ctx, db.PastaDoRemetenteParams{TenantID: tenant, Email: strings.ToLower(e.Remetente)})
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			slog.WarnContext(ctx, "memoria do e-mail: não achou a pasta", "tenant_id", tenant.String(), "erro", err)
		}
		if !cliente.Valid && !serveAMemoria(e) {
			return // propaganda suja a IA (ordem do Thiago, 16/12/2026); e-mail de pasta de cliente entra sempre
		}
		if movs != nil {
			movs(ctx, tenant, admin, cliente, e)
		}
		s.guardarAnexos(ctx, arq, quem, cliente, e)
		f, err := s.Criar(ctx, quem, nome, "documento", texto)
		if _, repetido := MotivoDaRecusa(err); err != nil && !repetido {
			slog.WarnContext(ctx, "memoria do e-mail: não guardou", "tenant_id", tenant.String(), "erro", err)
		}
		if err != nil || !cliente.Valid {
			return
		}
		if err := s.ligarAoCliente(ctx, tenant, cliente, f.ID); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: não ligou à pasta", "tenant_id", tenant.String(), "erro", err)
		}
	}
}

func (s *Servico) ligarAoCliente(ctx context.Context, tenant, cliente pgtype.UUID, fonte string) error {
	var id pgtype.UUID
	if err := id.Scan(fonte); err != nil {
		return fmt.Errorf("id da fonte: %w", err)
	}
	if err := db.New(s.pool).LigarFonteAoCliente(ctx, db.LigarFonteAoClienteParams{ClienteID: cliente, TenantID: tenant, ID: id}); err != nil {
		return fmt.Errorf("ligar fonte ao cliente: %w", err)
	}
	return nil
}

// guardarAnexos põe cada anexo na memória (mesma extração de docx/pdf/xlsx do envio) e, com pasta, também na pasta
// do cliente com origem agente (spec 086); o hash na pasta e o nome com o id do Gmail na memória evitam repetir.
func (s *Servico) guardarAnexos(ctx context.Context, arq controladoria.Arquivos,
	quem sessao.Identidade, cliente pgtype.UUID, e microsoft.Email) {
	for _, a := range e.Anexos {
		nome := primeirasRunas(a.Nome, 80) + " · " + primeirasRunas(strings.TrimPrefix(e.ID, "gmail:"), 16)
		if !cliente.Valid || arq == nil {
			if _, err := s.Enviar(ctx, quem, nome, a.Nome, a.Dados); err != nil {
				if _, recusa := MotivoDaRecusa(err); !recusa {
					slog.WarnContext(ctx, "memoria do e-mail: anexo não guardado", "tenant_id", quem.TenantID.String(), "erro", err)
				}
			}
			continue
		}
		if _, err := controladoria.GuardarDocumento(ctx, s.pool, arq, quem.TenantID, cliente, pgtype.UUID{}, controladoria.Autor{Caco: true}, a.Nome, a.Dados, "agente"); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: anexo fora da pasta", "tenant_id", quem.TenantID.String(), "erro", err)
		}
		if err := s.EnviarDoCliente(ctx, quem, cliente, pgtype.UUID{}, nome, a.Dados); err != nil {
			slog.WarnContext(ctx, "memoria do e-mail: anexo fora da memória", "tenant_id", quem.TenantID.String(), "erro", err)
		}
	}
}

// serveAMemoria: do Gmail, só a aba Principal (CATEGORY_PERSONAL), sem spam, lixeira, no-reply nem lista em massa;
// sem rótulo (Outlook) guarda.
func serveAMemoria(e microsoft.Email) bool {
	de := strings.ToLower(e.Remetente)
	if deTribunal(de) || len(processo.ExtrairCNJs(e.Assunto+"\n"+e.Texto)) > 0 {
		return true // intimação chega de no-reply e cai em Atualizações: entra sempre
	}
	if e.EmMassa || strings.Contains(de, "noreply") || strings.Contains(de, "no-reply") {
		return false
	}
	if len(e.Rotulos) == 0 {
		return true
	}
	principal := false
	for _, r := range e.Rotulos {
		switch r {
		case "SPAM", "TRASH", "CATEGORY_PROMOTIONS", "CATEGORY_SOCIAL", "CATEGORY_UPDATES", "CATEGORY_FORUMS":
			return false
		case "CATEGORY_PERSONAL":
			principal = true
		}
	}
	return principal
}

// deTribunal: remetente .jus.br ou de sistema processual (PJe, e-SAJ, Projudi, eproc).
func deTribunal(de string) bool {
	if strings.HasSuffix(de, ".jus.br") {
		return true
	}
	dominio := de[strings.LastIndex(de, "@")+1:]
	for _, s := range []string{"pje", "esaj", "projudi", "eproc"} {
		if strings.Contains(dominio, s) {
			return true
		}
	}
	return false
}

// primeirasRunas limita o texto a n caracteres.
func primeirasRunas(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}
