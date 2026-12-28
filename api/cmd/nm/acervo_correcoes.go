package main

import (
	"context"
	"fmt"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/drive"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// A FAQ "Correções do Caco" é texto do Caco que a equipe toda consulta: a correção já gravada que cita tarefa de espaço
// privado não chega a quem não vê a tarefa (055-A1). A nova nem entra (orquestrador.AvaliarResposta).

type chaveLeitor struct{}

// leitorDe é quem comVisao marcou; sem marca, ninguém: nenhum espaço privado.
func leitorDe(ctx context.Context, tenant pgtype.UUID) sessao.Identidade {
	if q, ok := ctx.Value(chaveLeitor{}).(sessao.Identidade); ok && q.TenantID == tenant {
		return q
	}
	return sessao.Identidade{TenantID: tenant}
}

// semCorrecaoPrivada tira da busca o par da FAQ que cita tarefa que quem pergunta não vê.
func semCorrecaoPrivada(pool *pgxpool.Pool, buscar buscarNaBase) buscarNaBase {
	return func(ctx context.Context, tenant, cliente pgtype.UUID, pergunta string, limite int) (conhecimento.Resultado, error) {
		r, err := buscar(ctx, tenant, cliente, pergunta, limite)
		daFAQ := func(t conhecimento.Trecho) bool { return t.Fonte == conhecimento.FonteCorrecoes }
		if err != nil || !slices.ContainsFunc(r.Itens, daFAQ) {
			return r, err
		}
		ocultos, err := tarefa.TitulosOcultosDe(ctx, pool, leitorDe(ctx, tenant))
		if err != nil {
			return conhecimento.Resultado{}, fmt.Errorf("conferir correções do Caco: %w", err)
		}
		r.Itens = slices.DeleteFunc(r.Itens, func(t conhecimento.Trecho) bool { return daFAQ(t) && ocultos.Citado(t.Conteudo) })
		return r, nil
	}
}

// leitorSemCorrecaoPrivada é o ler_documento com a mesma regra: a parte da FAQ que cita a tarefa volta sem acesso.
type leitorSemCorrecaoPrivada struct {
	acervo.LeitorDrive
	pool *pgxpool.Pool
}

// LerDocumento é o do Drive; só a FAQ das correções é conferida.
func (l leitorSemCorrecaoPrivada) LerDocumento(ctx context.Context, quem sessao.Identidade, ref string, parte int) (drive.Documento, error) {
	d, err := l.LeitorDrive.LerDocumento(ctx, quem, ref, parte)
	if err != nil || d.Nome != conhecimento.FonteCorrecoes {
		return d, err
	}
	ocultos, err := tarefa.TitulosOcultosDe(ctx, l.pool, quem)
	if err != nil {
		return drive.Documento{}, fmt.Errorf("conferir correções do Caco: %w", err)
	}
	if ocultos.Citado(d.Texto) {
		return drive.Documento{}, drive.ErrDocumentoSemAcesso
	}
	return d, nil
}
