package conhecimento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteCorrecoes é a FAQ onde a direção grava a resposta certa quando o Caco erra; o trecho dela prevalece.
const FonteCorrecoes = "Correções do Caco"

// AnotarCorrecao acrescenta (ou troca, se a pergunta já está lá) o par pergunta → resposta certa na FAQ
// "Correções do Caco", criando-a como material interno se não existir; criar e editar já põem o job de indexar.
func (s *Servico) AnotarCorrecao(ctx context.Context, quem sessao.Identidade, pergunta, resposta string) error {
	pergunta = strings.Join(strings.Fields(neutralizar(pergunta)), " ") // o marcador da FAQ é por linha
	resposta = strings.TrimSpace(neutralizar(resposta))
	// Tudo numa transação com trava por tenant: duas correções ao mesmo tempo não apagam uma à outra nem criam duas FAQs.
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended('correcoes-caco:' || $1::uuid::text, 0))", quem.TenantID); err != nil {
			return fmt.Errorf("trava das correções: %w", err)
		}
		fontes, err := s.Listar(ctx, quem.TenantID, false, true, nil)
		if err != nil {
			return err
		}
		for _, f := range fontes {
			if f.Nome != FonteCorrecoes || f.Tipo != tipoFAQ {
				continue
			}
			var id pgtype.UUID
			if err := id.Scan(f.ID); err != nil {
				return fmt.Errorf("id da fonte de correções: %w", err)
			}
			atual, err := lerFonte(ctx, tx, quem.TenantID, id)
			if err != nil {
				return err
			}
			texto := comPar(atual.Texto, pergunta, resposta)
			if _, err := db.New(tx).EditarFonte(ctx, db.EditarFonteParams{TenantID: quem.TenantID, ID: id,
				Texto: opcional(&texto), HashConteudo: pgtype.Text{String: hashDe([]byte(texto)), Valid: true}}); err != nil {
				return fmt.Errorf("editar correções: %w", err)
			}
			return s.enfileirar(ctx, tx, quem.TenantID, id)
		}
		texto := comPar("", pergunta, resposta)
		if len(dividirFAQ(texto)) == 0 {
			return errFAQVazio
		}
		f, err := criarFonte(ctx, tx, db.CriarFonteParams{TenantID: quem.TenantID, Nome: FonteCorrecoes, Tipo: tipoFAQ,
			Texto: texto, HashConteudo: hashDe([]byte(texto)), CriadaPor: quem.UsuarioID, Interno: true})
		if err != nil {
			return err
		}
		return s.enfileirar(ctx, tx, f.TenantID, f.ID)
	})
}

// neutralizar tira o "##" de linha que pareça marcador da FAQ, para o texto da direção não injetar pares falsos.
func neutralizar(t string) string { return marcadorFAQ.ReplaceAllString(t, "$1: ") }

// comPar troca a resposta da pergunta já anotada (reavaliar não duplica) ou acrescenta o par no fim.
func comPar(texto, pergunta, resposta string) string {
	cab := "## Pergunta: " + pergunta + "\n## Resposta: "
	if i := strings.Index(texto, cab); i >= 0 {
		resto := texto[i+len(cab):]
		fim := strings.Index(resto, "\n## Pergunta:")
		if fim < 0 {
			fim = len(resto)
		}
		return texto[:i] + cab + resposta + resto[fim:]
	}
	if texto != "" {
		texto = strings.TrimRight(texto, "\n") + "\n\n"
	}
	return texto + cab + resposta + "\n"
}
