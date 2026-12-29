package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/tarefas"
	cacoproativo "github.com/Crud-Make/nm2/api/internal/caco"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

type fazerVoz = func(context.Context) (string, error)

func argVoz(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return strings.TrimSpace(s)
}

func uuidNovo() pgtype.UUID {
	u := pgtype.UUID{Valid: true}
	_, _ = rand.Read(u.Bytes[:])
	return u
}

// acoesDaVoz são as escritas da voz ao vivo, pelas mesmas funções de domínio do Caco de texto; papel = o da rota de cada uma.
func acoesDaVoz(d dependencias) map[string]cacoproativo.AcaoDeVoz {
	return map[string]cacoproativo.AcaoDeVoz{
		"criar_prazo":     prepararPrazoVoz(d),
		"criar_tarefa":    prepararTarefaVoz(d),
		"criar_pendencia": prepararPendenciaVoz(d),
		"pedir_minuta":    prepararMinutaVoz(d),
	}
}

// registrarVoz põe a ação em Ações do Caco, na transação dela, com o nome de quem pediu e aceitou (spec 113, item 6).
func registrarVoz(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, tipo, alvo, resumo string, criado, cliente pgtype.UUID) error {
	nomes, err := usuario.NomesDeUsuarios(ctx, tx, quem.TenantID, []pgtype.UUID{quem.UsuarioID})
	if err != nil {
		return err
	}
	return tarefas.RegistrarPorVoz(ctx, tx, quem.TenantID, tipo, alvo, resumo, nomes[quem.UsuarioID], criado, cliente)
}

func prepararPrazoVoz(d dependencias) cacoproativo.AcaoDeVoz {
	pool := d.pool
	return cacoproativo.AcaoDeVoz{Papel: sessao.Atendente, Preparar: func(ctx context.Context, quem sessao.Identidade, a map[string]any) (string, fazerVoz, error) {
		cnj, texto := argVoz(a, "cnj"), argVoz(a, "texto")
		limite, err := time.Parse(time.DateOnly, argVoz(a, "data"))
		if err != nil || len(texto) < 3 {
			return "Preciso do CNJ, da data limite e do que é o prazo; pergunte o que faltou.", nil, nil
		}
		proc, err := processo.ProcessoPorCNJ(ctx, pool, quem.TenantID, cnj)
		if errors.Is(err, processo.ErrNaoEncontrada) {
			return "Não achei processo com esse CNJ; peça o número de novo.", nil, nil
		}
		if err != nil {
			return "", nil, err
		}
		resumo := fmt.Sprintf("lançar o prazo de %s no processo %s: %s", limite.Format("02/01/2006"), cnj, texto)
		return "Vou " + resumo + ".", func(ctx context.Context) (string, error) {
			err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				mov, err := processo.CriarPrazoDoCaco(ctx, tx, quem.TenantID, proc, quem.UsuarioID, texto, limite)
				if err != nil {
					return err
				}
				return registrarVoz(ctx, tx, quem, "criar_prazo", cnj, "Lancei"+strings.TrimPrefix(resumo, "lançar"), mov, pgtype.UUID{})
			})
			if errors.Is(err, processo.ErrPrazoForaDoAlcance) {
				return "Não lancei: a data tem que ser futura e no máximo 180 dias à frente.", nil
			}
			return "Feito: " + resumo + ".", err
		}, nil
	}}
}

func prepararTarefaVoz(d dependencias) cacoproativo.AcaoDeVoz {
	pool := d.pool
	return cacoproativo.AcaoDeVoz{Papel: sessao.Atendente, Preparar: func(_ context.Context, quem sessao.Identidade, a map[string]any) (string, fazerVoz, error) {
		titulo := argVoz(a, "titulo")
		if titulo == "" {
			return "Preciso do que é a tarefa; pergunte.", nil, nil
		}
		p := tarefa.Pedido{Origem: tarefa.OrigemOrquestrador, ChaveOrigem: "voz:" + uuidNovo().String(), Motivo: "Pedido por voz ao Caco",
			Descricao: titulo, Prioridade: "media", ResponsavelID: quem.UsuarioID}
		prazo := ""
		if dt, err := time.Parse(time.DateOnly, argVoz(a, "prazo")); err == nil {
			p.Prazo = tarefa.FimDoDia(dt)
			prazo = " com prazo " + dt.Format("02/01/2006")
		}
		resumo := fmt.Sprintf("criar a tarefa \"%s\" para você%s", titulo, prazo)
		return "Vou " + resumo + ".", func(ctx context.Context) (string, error) {
			err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				id, _, err := tarefa.CriarPeloAgente(ctx, tx, quem.TenantID, p)
				if err != nil {
					return err
				}
				return registrarVoz(ctx, tx, quem, "criar_tarefa", id.String(), fmt.Sprintf("Criei a tarefa \"%s\"%s", titulo, prazo), id, pgtype.UUID{})
			})
			return "Feito: " + resumo + ".", err
		}, nil
	}}
}

func prepararPendenciaVoz(d dependencias) cacoproativo.AcaoDeVoz {
	pool := d.pool
	return cacoproativo.AcaoDeVoz{Papel: sessao.Atendente, Preparar: func(ctx context.Context, quem sessao.Identidade, a map[string]any) (string, fazerVoz, error) {
		texto := argVoz(a, "texto")
		if texto == "" || argVoz(a, "cliente") == "" {
			return "Preciso do cliente (nome, CPF ou CNJ) e do que é a pendência; pergunte.", nil, nil
		}
		ps, err := controladoria.BuscarPasta(ctx, pool, quem.TenantID, argVoz(a, "cliente"))
		if err != nil {
			return "", nil, err
		}
		if len(ps) != 1 {
			return fmt.Sprintf("Achei %d pastas com isso; peça o nome completo ou o CPF.", len(ps)), nil, nil
		}
		resumo := fmt.Sprintf("registrar na pasta de %s a pendência: %s", ps[0].Nome, texto)
		return "Vou " + resumo + ".", func(ctx context.Context) (string, error) {
			err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				id, err := controladoria.RegistrarPendencia(ctx, tx, quem.TenantID, ps[0].ID, controladoria.Autor{UsuarioID: quem.UsuarioID}, "outro", texto)
				if err != nil {
					return err
				}
				return registrarVoz(ctx, tx, quem, "registrar_pendencia", ps[0].ID.String(), "Registrei"+strings.TrimPrefix(resumo, "registrar"), id, ps[0].ID)
			})
			return "Feito: " + resumo + ".", err
		}, nil
	}}
}

func prepararMinutaVoz(d dependencias) cacoproativo.AcaoDeVoz {
	pool := d.pool
	return cacoproativo.AcaoDeVoz{Papel: sessao.Atendente, Preparar: func(ctx context.Context, quem sessao.Identidade, a map[string]any) (string, fazerVoz, error) {
		titulo, instrucao := argVoz(a, "titulo"), argVoz(a, "instrucao")
		termo, err := contato.NormalizarBusca(argVoz(a, "contato"))
		if err != nil || titulo == "" {
			return "Preciso do contato (nome) e do título da minuta; pergunte.", nil, nil
		}
		cs, err := contato.Buscar(ctx, pool, quem.TenantID, termo)
		if err != nil {
			return "", nil, err
		}
		if len(cs) != 1 {
			return fmt.Sprintf("Achei %d contatos com isso; peça o nome completo.", len(cs)), nil, nil
		}
		pedido := minutas.Pedido{TenantID: quem.TenantID, ContatoID: cs[0].ID, Titulo: titulo, Instrucao: instrucao, DocumentoIDs: []pgtype.UUID{},
			Chave: uuidNovo(), CriadaPor: quem.UsuarioID, Admin: quem.Papel == sessao.Admin}
		resumo := fmt.Sprintf("pedir o rascunho da minuta \"%s\" de %s", titulo, cs[0].Nome)
		return "Vou " + resumo + ".", func(ctx context.Context) (string, error) {
			// Pedir abre a transação dele: o registro vem antes e só fica se o pedido entrou. "avisar" é o tipo sem Desfazer.
			err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
				if err := registrarVoz(ctx, tx, quem, "avisar", "minuta", fmt.Sprintf("Pedi o rascunho da minuta \"%s\"", titulo), pgtype.UUID{}, pgtype.UUID{}); err != nil {
					return err
				}
				_, err := d.m.minutas.Pedir(ctx, pedido)
				return err
			})
			return "Feito: " + resumo + "; o rascunho aparece em Minutas quando ficar pronto.", err
		}, nil
	}}
}
