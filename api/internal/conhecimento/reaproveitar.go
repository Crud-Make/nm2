package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// EnviarOuReaproveitar é o Enviar do chat: nome repetido com o mesmo conteúdo reaproveita a fonte em silêncio,
// para o fluxo seguir (pasta, lançamento, resposta) sem pedir para renomear.
func (s *Servico) EnviarOuReaproveitar(ctx context.Context, quem sessao.Identidade, nome, nomeArquivo string, dados []byte) error {
	_, err := s.Enviar(ctx, quem, nome, nomeArquivo, dados)
	if !errors.Is(err, errNomeRepetido) {
		return err
	}
	var igual bool
	if e := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM fontes_conhecimento WHERE tenant_id = $1
		AND lower(nome) = lower($2) AND estado <> 'arquivada' AND hash_conteudo = $3)`,
		quem.TenantID, nome, hashDe(dados)).Scan(&igual); e != nil {
		return fmt.Errorf("conferir fonte repetida: %w", e)
	}
	if igual {
		return nil
	}
	return err
}
