package calculo

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// Arquivo gera o arquivo do resultado gravado, sem recalcular (cenário 35), e registra o download em calculo_arquivos.
// O cálculo é lido antes do formato: de outro escritório é 404 mesmo com formato errado.
func (s *Servico) Arquivo(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, formato string) ([]byte, string, string, error) {
	c, numero, err := s.carregar(ctx, quem.TenantID, id)
	if err != nil {
		return nil, "", "", err
	}
	conteudo, nome, mime, err := s.gerar(ctx, quem.TenantID, formato, c, numero)
	if err != nil {
		return nil, "", "", err
	}
	if err := s.registrarArquivo(ctx, quem.TenantID, c.ID, formato, pgtype.UUID{}); err != nil {
		return nil, "", "", err
	}
	return conteudo, nome, mime, nil
}

// Anexar guarda o arquivo na pasta do cliente do cálculo, ligado ao processo (cenário 37); sem processo nem cliente é
// ErrSemVinculo. Com só o processo, o cliente é o dele hoje; a mesma chave não duplica o anexo.
func (s *Servico) Anexar(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, formato string, chave pgtype.UUID) (motor.Anexo, error) {
	c, numero, err := s.carregar(ctx, quem.TenantID, id)
	if err != nil {
		return motor.Anexo{}, err
	}
	if !formatos[formato] {
		return motor.Anexo{}, errFormatoInvalido
	}
	cliente, err := s.clienteDoCalculo(ctx, quem.TenantID, c)
	if err != nil {
		return motor.Anexo{}, err
	}
	conteudo, nome, mime, err := s.gerar(ctx, quem.TenantID, formato, c, numero)
	if err != nil {
		return motor.Anexo{}, err
	}
	anexo, err := s.anexos.Anexar(ctx, quem, cliente, c.ProcessoID, nome, mime, conteudo, chave)
	if err != nil {
		return motor.Anexo{}, fmt.Errorf("anexar cálculo: %w", err)
	}
	if err := s.registrarArquivo(ctx, quem.TenantID, c.ID, formato, anexo); err != nil {
		return motor.Anexo{}, err
	}
	return motor.Anexo{AnexoClienteID: anexo, Nome: nome}, nil
}

func (s *Servico) clienteDoCalculo(ctx context.Context, tenant pgtype.UUID, c motor.Calculo) (pgtype.UUID, error) {
	if c.ClienteID.Valid {
		return c.ClienteID, nil
	}
	if !c.ProcessoID.Valid {
		return pgtype.UUID{}, motor.ErrSemVinculo
	}
	cliente, err := s.q().ClienteDoProcesso(ctx, db.ClienteDoProcessoParams{TenantID: tenant, ProcessoID: c.ProcessoID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("cliente do processo: %w", err)
	}
	if !cliente.Valid {
		return pgtype.UUID{}, motor.ErrSemVinculo
	}
	return cliente, nil
}

// gerar valida o formato, chama o gerador e monta o nome do arquivo.
func (s *Servico) gerar(ctx context.Context, tenant pgtype.UUID, formato string, c motor.Calculo, numero string) ([]byte, string, string, error) {
	if !formatos[formato] {
		return nil, "", "", errFormatoInvalido
	}
	conteudo, mime, err := s.gerador.Gerar(ctx, tenant, formato, c)
	if err != nil {
		return nil, "", "", fmt.Errorf("gerar %s: %w", formato, err)
	}
	return conteudo, s.nomeDoArquivo(c, numero, formato), mime, nil
}

// nomeDoArquivo é "Cálculo <tipo> — <processo> — <AAAA-MM-DD>.<ext>", com a data do cálculo no fuso do escritório.
func (s *Servico) nomeDoArquivo(c motor.Calculo, numero, formato string) string {
	tipo := c.Tipo
	if m, ok := s.motorDo(c.Tipo); ok {
		tipo = m.Tipo().Nome
	}
	processoDoNome := "sem processo"
	if numero != "" {
		processoDoNome = processo.FormatarCNJ(numero)
	}
	return "Cálculo " + tipo + " — " + processoDoNome + " — " + c.CriadoEm.In(fusoDoEscritorio).Format("2006-01-02") + "." + formato
}

func (s *Servico) registrarArquivo(ctx context.Context, tenant, calculo pgtype.UUID, formato string, anexo pgtype.UUID) error {
	err := s.q().RegistrarArquivoDoCalculo(ctx, db.RegistrarArquivoDoCalculoParams{TenantID: tenant, CalculoID: calculo,
		Formato: formato, AnexoClienteID: anexo})
	if err != nil {
		return fmt.Errorf("registrar arquivo do cálculo: %w", err)
	}
	return nil
}
