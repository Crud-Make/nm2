package calculo

import (
	"context"
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Limites do corpo de calcular (contrato: observacoes até 4.000, ajustesDoCaco até 50, trecho até 500).
const (
	maxObservacoes = 4000
	maxAjustes     = 50
	maxTrecho      = 500
)

// Calcular roda o motor do tipo e grava o cálculo, imutável (spec 094, regras gerais 1 a 7, cenários 4, 5, 9 e 41).
// Os números saem só do motor; processo, cliente ou cálculo refeito de outro escritório é ErrNaoEncontrado.
func (s *Servico) Calcular(ctx context.Context, quem sessao.Identidade, p motor.Pedido) (motor.Calculo, error) {
	m, ok := s.motorDo(p.Tipo)
	if !ok {
		return motor.Calculo{}, motor.ErrTipoDesconhecido
	}
	if err := validarPedido(&p); err != nil {
		return motor.Calculo{}, err
	}
	form, err := limparFormulario(m.Tipo(), p.Formulario)
	if err != nil {
		return motor.Calculo{}, err
	}
	if p.ClienteID, err = s.conferirVinculo(ctx, quem.TenantID, p); err != nil {
		return motor.Calculo{}, err
	}
	res, err := m.Calcular(ctx, motor.Entrada{Formulario: form, Hoje: s.agora().In(fusoDoEscritorio)}, leitorDoBanco{q: s.q()})
	if err != nil {
		return motor.Calculo{}, err
	}
	if res.VersaoRegras == "" {
		res.VersaoRegras = m.Tipo().VersaoRegras
	}
	p.Formulario = form
	return s.gravar(ctx, quem, p, res)
}

// validarPedido confere o que o contrato limita e põe os padrões (origem tela, ajustes vazios).
func validarPedido(p *motor.Pedido) error {
	if p.Origem == "" {
		p.Origem = "tela"
	}
	if p.Origem != "tela" && p.Origem != "caco" {
		return &motor.ErroDeCampo{Campo: "origem", Motivo: "tela ou caco"}
	}
	if p.Observacoes != nil && utf8.RuneCountInString(*p.Observacoes) > maxObservacoes {
		return &motor.ErroDeCampo{Campo: "observacoes", Motivo: "no máximo 4000 caracteres"}
	}
	if len(p.AjustesDoCaco) > maxAjustes {
		return &motor.ErroDeCampo{Campo: "ajustesDoCaco", Motivo: "no máximo 50 ajustes"}
	}
	for i, a := range p.AjustesDoCaco {
		if a.Campo == "" || a.Trecho == "" || utf8.RuneCountInString(a.Trecho) > maxTrecho {
			return &motor.ErroDeCampo{Campo: fmt.Sprintf("ajustesDoCaco[%d]", i), Motivo: "campo e trecho (até 500 caracteres)"}
		}
	}
	if p.AjustesDoCaco == nil {
		p.AjustesDoCaco = []motor.Ajuste{}
	}
	return nil
}

// conferirVinculo prova que processo, cliente e refeito são do tenant e devolve o cliente: o dado, ou o do processo.
func (s *Servico) conferirVinculo(ctx context.Context, tenant pgtype.UUID, p motor.Pedido) (pgtype.UUID, error) {
	if !p.ProcessoID.Valid && !p.ClienteID.Valid && !p.RefazID.Valid {
		return p.ClienteID, nil
	}
	v, err := s.q().ConferirVinculoDoCalculo(ctx, db.ConferirVinculoDoCalculoParams{TenantID: tenant,
		ProcessoID: p.ProcessoID, ClienteID: p.ClienteID, RefazID: p.RefazID})
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("conferir vínculo do cálculo: %w", err)
	}
	if !v.ProcessoOk || !v.ClienteOk || !v.RefazOk {
		return pgtype.UUID{}, motor.ErrNaoEncontrado
	}
	if p.ClienteID.Valid {
		return p.ClienteID, nil
	}
	return v.ClienteDoProcesso, nil
}

func (s *Servico) gravar(ctx context.Context, quem sessao.Identidade, p motor.Pedido, res motor.Resultado) (motor.Calculo, error) {
	ajustes, err := json.Marshal(p.AjustesDoCaco)
	if err != nil {
		return motor.Calculo{}, fmt.Errorf("ajustes do Caco: %w", err)
	}
	resultado, err := json.Marshal(res)
	if err != nil {
		return motor.Calculo{}, fmt.Errorf("resultado: %w", err)
	}
	var obs pgtype.Text
	if p.Observacoes != nil {
		obs = pgtype.Text{String: *p.Observacoes, Valid: true}
	}
	linha, err := s.q().InserirCalculo(ctx, db.InserirCalculoParams{TenantID: quem.TenantID, Tipo: p.Tipo,
		VersaoRegras: res.VersaoRegras, ProcessoID: p.ProcessoID, ClienteID: p.ClienteID, Formulario: p.Formulario,
		Observacoes: obs, AjustesDoCaco: ajustes, Resultado: resultado, CriadoPor: quem.UsuarioID, Origem: p.Origem,
		RefazID: p.RefazID})
	if err != nil {
		return motor.Calculo{}, fmt.Errorf("gravar cálculo: %w", err)
	}
	return motor.Calculo{ID: linha.ID, Tipo: p.Tipo, VersaoRegras: res.VersaoRegras, ProcessoID: p.ProcessoID,
		ClienteID: p.ClienteID, Formulario: p.Formulario, Observacoes: p.Observacoes, AjustesDoCaco: p.AjustesDoCaco,
		Resultado: res, Origem: p.Origem, CriadoEm: linha.CriadoEm.Time, RefazID: p.RefazID, Arquivos: []motor.Arquivo{}}, nil
}
