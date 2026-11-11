package producao

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/controladoria"
	"github.com/Crud-Make/nm2/back/internal/processo"
)

// qualificacao são os marcadores do aviso de qualificação: com o interruptor desligado ficam [marcador]
// mesmo que a pasta tenha o dado (spec 034, cenário 26).
var qualificacao = []string{"cliente_cpf_cnpj", "cliente_rg", "cliente_endereco", "cliente_cep", "cliente_estado_civil", "cliente_profissao"}

// valoresDaPasta lê cliente e processo com o tenant da sessão e monta o valor de cada marcador (spec 034, cenário 5).
// processo_vara e testemunhas_lista vêm da audiência (valoresDaAudiencia); sem ela ficam [marcador].
func valoresDaPasta(ctx context.Context, b Banco, nomes Nomes, tenantID pgtype.UUID, p Pedido, agora time.Time) (map[string]string, error) {
	v := map[string]string{"data_hoje": DataPorExtenso(processo.HojeSP(agora))}
	advogado := p.AutorID
	if p.ClienteID.Valid {
		c, err := controladoria.LerQualificacao(ctx, b, tenantID, p.ClienteID)
		if errors.Is(err, controladoria.ErrNaoEncontrado) {
			return nil, ErrClienteNaoEncontrado
		}
		if err != nil {
			return nil, fmt.Errorf("ler cliente: %w", err)
		}
		v["cliente_nome"], v["cliente_cpf_cnpj"], v["cliente_rg"] = c.Nome, c.CpfCnpj, c.Rg
		v["cliente_estado_civil"], v["cliente_profissao"], v["cliente_endereco"] = c.EstadoCivil, c.Profissao, c.Endereco
		v["cliente_cep"], v["cliente_telefone"], v["cliente_email"] = c.Cep, c.Telefone, c.Email
		if !p.PreencherQualificacao {
			for _, chave := range qualificacao {
				delete(v, chave)
			}
		}
		if c.AdvogadoID.Valid {
			advogado = c.AdvogadoID
		}
	}
	if p.ProcessoID.Valid {
		pr, err := processo.VerProcesso(ctx, b, tenantID, p.ProcessoID)
		if errors.Is(err, processo.ErrNaoEncontrada) {
			return nil, ErrProcessoNaoEncontrado
		}
		if err != nil {
			return nil, fmt.Errorf("ler processo: %w", err)
		}
		v["processo_numero"] = processo.FormatarCNJ(pr.NumeroCNJ)
		v["processo_tribunal"], v["parte_contraria"] = processo.Tribunal(pr.NumeroCNJ), pr.ParteContraria
	}
	quem, err := nomes(ctx, tenantID, []pgtype.UUID{advogado})
	if err != nil {
		return nil, fmt.Errorf("nome do advogado: %w", err)
	}
	v["advogado_nome"] = quem[advogado]
	return v, nil
}
