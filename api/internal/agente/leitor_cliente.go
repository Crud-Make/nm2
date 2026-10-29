package agente

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/processo"
)

// procurarCliente acha o contato do processo sem cliente (spec 026, cenário 29a): o CPF do texto vem primeiro; sem
// CPF que bata, o nome completo igual a um único contato. Mais de um candidato não liga e pede a escolha na Central.
// Devolve o contato ligado, ou inválido quando o processo segue sem cliente.
func (l *Leitor) procurarCliente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, m processo.ParaLer, partes []string) (pgtype.UUID, error) {
	candidatos, err := l.pelosCPFs(ctx, tx, tenant, cpfsDoTexto(m.Texto))
	if err != nil {
		return pgtype.UUID{}, err
	}
	por := processo.LigadoPorCPF
	if len(candidatos) == 0 {
		por = processo.LigadoPorNome
		if candidatos, err = pelosNomes(ctx, tx, tenant, partes); err != nil {
			return pgtype.UUID{}, err
		}
	}
	switch len(candidatos) {
	case 0:
		return pgtype.UUID{}, avisarSemCliente(ctx, tx, tenant, m)
	case 1:
		ligou, err := processo.LigarPeloAgente(ctx, tx, tenant, m.ProcessoID, candidatos[0], por)
		if err != nil || !ligou {
			return pgtype.UUID{}, err
		}
		slog.InfoContext(ctx, "agente.leitura.cliente_ligado", "tenant_id", tenant.String(), "processo_id", m.ProcessoID.String(), "por", por)
		return candidatos[0], nil
	}
	return pgtype.UUID{}, pedirEscolha(ctx, tx, tenant, m, candidatos)
}

// avisarSemCliente pede à equipe que ligue o cliente pela ficha quando nada bate (spec 027, cenário 6); sem nome nem
// CPF no aviso. Um por processo enquanto aberto.
func avisarSemCliente(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, m processo.ParaLer) error {
	return aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenant, Tipo: aviso.LigarProcesso, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: m.ProcessoID,
		Titulo: "Processo final " + processo.NumeroFinal(m.NumeroCNJ) + " sem cliente",
		Corpo:  "A movimentação não bate com nenhum contato. Ligue o cliente na ficha do processo.",
	})
}

// pedirEscolha abre o aviso "Ligar a quem?" com os nomes dos candidatos, sem CPF nem telefone; a equipe liga pela ficha.
func pedirEscolha(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, m processo.ParaLer, candidatos []pgtype.UUID) error {
	nomes, err := contato.Nomes(ctx, tx, tenant, candidatos)
	if err != nil {
		return fmt.Errorf("nomes dos candidatos: %w", err)
	}
	lista := make([]string, 0, len(candidatos))
	for _, id := range candidatos {
		lista = append(lista, nomes[id])
	}
	return aviso.Abrir(ctx, tx, aviso.Novo{
		TenantID: tenant, Tipo: aviso.LigarProcesso, Gravidade: aviso.Atencao, RefTipo: "processo", RefID: m.ProcessoID,
		Titulo: "Ligar o processo final " + processo.NumeroFinal(m.NumeroCNJ) + " a quem?",
		Corpo:  "Candidatos: " + strings.Join(lista, ", ") + ". Ligue o cliente certo na ficha do processo.",
	})
}

// pelosCPFs devolve os contatos distintos que têm um dos CPFs; sem a chave do CPF no servidor, nenhum.
func (l *Leitor) pelosCPFs(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, cpfs []string) ([]pgtype.UUID, error) {
	var achados []pgtype.UUID
	for _, cpf := range cpfs {
		id, err := contato.PeloCPF(ctx, tx, l.cpf, tenant, cpf)
		switch {
		case errors.Is(err, contato.ErrSemChaveCPF):
			return nil, nil
		case errors.Is(err, contato.ErrNaoEncontrado) || errors.Is(err, contato.ErrCPFInvalido):
			continue
		case err != nil:
			return nil, fmt.Errorf("contato pelo cpf: %w", err)
		}
		if !slices.Contains(achados, id) {
			achados = append(achados, id)
		}
	}
	return achados, nil
}

// pelosNomes devolve os contatos distintos com o nome completo igual ao de uma parte (sem acento e sem caixa).
func pelosNomes(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID, partes []string) ([]pgtype.UUID, error) {
	var achados []pgtype.UUID
	for _, parte := range partes {
		if len(strings.Fields(parte)) < 2 { // um nome só não é nome completo
			continue
		}
		ids, err := contato.PeloNomeCompleto(ctx, tx, tenant, parte)
		if err != nil {
			return nil, err
		}
		for _, id := range ids {
			if !slices.Contains(achados, id) {
				achados = append(achados, id)
			}
		}
	}
	return achados, nil
}
