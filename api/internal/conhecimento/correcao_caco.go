package conhecimento

import (
	"context"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// FonteCorrecoes é a FAQ onde a direção grava a resposta certa quando o Caco erra; o trecho dela prevalece.
const FonteCorrecoes = "Correções do Caco"

// AnotarCorrecao acrescenta (ou troca, se a pergunta já está lá) o par pergunta → resposta certa na FAQ
// "Correções do Caco", criando-a como material interno se não existir; criar e editar já põem o job de indexar.
func (s *Servico) AnotarCorrecao(ctx context.Context, quem sessao.Identidade, pergunta, resposta string) error {
	pergunta = strings.Join(strings.Fields(pergunta), " ") // o marcador da FAQ é por linha
	resposta = strings.TrimSpace(resposta)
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
		atual, err := lerFonte(ctx, s.pool, quem.TenantID, id)
		if err != nil {
			return err
		}
		texto := comPar(atual.Texto, pergunta, resposta)
		_, err = s.Editar(ctx, quem.TenantID, id, nil, &texto)
		return err
	}
	_, err = s.Criar(ctx, quem, FonteCorrecoes, tipoFAQ, comPar("", pergunta, resposta))
	return err
}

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
