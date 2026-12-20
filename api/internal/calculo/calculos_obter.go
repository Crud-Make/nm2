package calculo

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Itens de listarCalculos (contrato: padrão 50, até 100).
const (
	limitePadrao = 50
	limiteMaximo = 100
)

// Obter devolve o cálculo do tenant da sessão; de outro escritório ou inexistente é ErrNaoEncontrado (decisão 001).
func (s *Servico) Obter(ctx context.Context, quem sessao.Identidade, id pgtype.UUID) (motor.Calculo, error) {
	c, _, err := s.carregar(ctx, quem.TenantID, id)
	return c, err
}

// Listar devolve os cálculos do tenant, do mais novo ao mais velho, por processo ou cliente quando o filtro vem.
func (s *Servico) Listar(ctx context.Context, quem sessao.Identidade, f motor.Filtro) ([]motor.Calculo, error) {
	limite := f.Limite
	if limite <= 0 {
		limite = limitePadrao
	}
	linhas, err := s.q().ListarCalculos(ctx, db.ListarCalculosParams{TenantID: quem.TenantID, ProcessoID: f.ProcessoID,
		ClienteID: f.ClienteID, Limite: int32(min(limite, limiteMaximo))})
	if err != nil {
		return nil, fmt.Errorf("listar cálculos: %w", err)
	}
	calculos := make([]motor.Calculo, 0, len(linhas))
	for _, l := range linhas {
		c, err := calculoDaLinha(l)
		if err != nil {
			return nil, err
		}
		calculos = append(calculos, c)
	}
	return calculos, nil
}

// carregar lê o cálculo e o número do processo (vazio sem processo), para o nome do arquivo.
func (s *Servico) carregar(ctx context.Context, tenant, id pgtype.UUID) (motor.Calculo, string, error) {
	if !id.Valid {
		return motor.Calculo{}, "", motor.ErrNaoEncontrado
	}
	linhas, err := s.q().ListarCalculos(ctx, db.ListarCalculosParams{TenantID: tenant, ID: id, Limite: 1})
	if err != nil {
		return motor.Calculo{}, "", fmt.Errorf("ler cálculo: %w", err)
	}
	if len(linhas) == 0 {
		return motor.Calculo{}, "", motor.ErrNaoEncontrado
	}
	c, err := calculoDaLinha(linhas[0])
	return c, linhas[0].NumeroCnj, err
}

func calculoDaLinha(l db.ListarCalculosRow) (motor.Calculo, error) {
	c := motor.Calculo{ID: l.ID, Tipo: l.Tipo, VersaoRegras: l.VersaoRegras, ProcessoID: l.ProcessoID, ClienteID: l.ClienteID,
		Formulario: l.Formulario, Origem: l.Origem, CriadoEm: l.CriadoEm.Time, RefazID: l.RefazID}
	if l.Observacoes.Valid {
		c.Observacoes = &l.Observacoes.String
	}
	for _, parte := range []struct {
		bruto   []byte
		destino any
	}{{l.AjustesDoCaco, &c.AjustesDoCaco}, {l.Resultado, &c.Resultado}, {l.Arquivos, &c.Arquivos}} {
		if err := json.Unmarshal(parte.bruto, parte.destino); err != nil {
			return motor.Calculo{}, fmt.Errorf("ler cálculo %s: %w", l.ID.String(), err)
		}
	}
	return c, nil
}
