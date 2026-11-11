package tarefa

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/back/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/back/internal/tarefa/internal/db"
)

// corpoEditarCampo é o corpo do PATCH: o tipo e o dono não mudam; descricao null limpa.
type corpoEditarCampo struct {
	Nome        *string      `json:"nome"`
	Config      *ConfigCampo `json:"config"`
	Descricao   opcional     `json:"descricao"`
	Obrigatorio *bool        `json:"obrigatorio"`
}

func (c corpoEditarCampo) vazio() bool {
	return c.Nome == nil && c.Config == nil && !c.Descricao.presente && c.Obrigatorio == nil
}

// EditarCampo edita o campo fora da lixeira; a opção que sai limpa os valores, com histórico e evento, na mesma transação.
func EditarCampo(ctx context.Context, b Transacional, quem sessao.Identidade, id pgtype.UUID, c corpoEditarCampo) (CampoPersonalizado, error) {
	var linha db.Campo
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		var err error
		linha, err = gravarEdicaoCampo(ctx, tx, quem, id, c)
		return err
	})
	if err != nil {
		return CampoPersonalizado{}, err
	}
	return campoDe(linha)
}

func gravarEdicaoCampo(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, c corpoEditarCampo) (db.Campo, error) {
	q := db.New(tx)
	antes, err := q.TravarCampo(ctx, db.TravarCampoParams{TenantID: quem.TenantID, ID: id})
	if errors.Is(err, pgx.ErrNoRows) {
		return antes, ErrNoNaoEncontrado
	}
	if err != nil {
		return antes, fmt.Errorf("travar campo: %w", err)
	}
	p := db.EditarCampoParams{TenantID: quem.TenantID, ID: id, Nome: textoDe(c.Nome), MudarDescricao: c.Descricao.presente,
		Descricao: textoDe(c.Descricao.valor)}
	if c.Obrigatorio != nil {
		p.Obrigatorio = pgtype.Bool{Bool: *c.Obrigatorio, Valid: true}
	}
	var saiu []string
	if c.Config != nil {
		if p.Config, saiu, err = configNova(ctx, q, quem, antes, *c.Config); err != nil {
			return antes, err
		}
	}
	depois, err := q.EditarCampo(ctx, p)
	if err != nil {
		return depois, erroDoNome(err, "editar campo")
	}
	return depois, limparOpcoes(ctx, tx, quem, id, saiu)
}

// configNova confere a config do tipo do campo e devolve o JSON e as opções que saíram.
func configNova(ctx context.Context, q *db.Queries, quem sessao.Identidade, antes db.Campo, c ConfigCampo) ([]byte, []string, error) {
	var velha ConfigCampo
	if err := json.Unmarshal(antes.Config, &velha); err != nil {
		return nil, nil, fmt.Errorf("ler config do campo: %w", err)
	}
	nova, err := conferirConfig(ctx, q, quem, antes.Tipo, c, velha.Opcoes)
	if err != nil {
		return nil, nil, err
	}
	bruta, err := json.Marshal(nova)
	if err != nil {
		return nil, nil, fmt.Errorf("config do campo: %w", err)
	}
	return bruta, removidas(velha.Opcoes, nova.Opcoes), nil
}

// limparOpcoes limpa os valores que usavam as opções que saíram (a query grava o histórico) e avisa as tarefas num lote.
func limparOpcoes(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, campo pgtype.UUID, saiu []string) error {
	if len(saiu) == 0 {
		return nil
	}
	linhas, err := db.New(tx).LimparOpcoesRemovidas(ctx, db.LimparOpcoesRemovidasParams{
		Opcoes: saiu, TenantID: quem.TenantID, CampoID: campo, AutorID: quem.UsuarioID, Fonte: string(fonteDe(ctx, quem)),
	})
	if err != nil {
		return fmt.Errorf("limpar opções removidas: %w", err)
	}
	nome := prefixoCampo + campo.String()
	agora := time.Now().UTC().Format(time.RFC3339Nano)
	lote := make([]eventos.Lancamento, 0, len(linhas))
	for _, l := range linhas {
		id := l.TarefaID.String()
		lote = append(lote, eventos.Lancamento{TenantID: quem.TenantID, Evento: eventos.Evento{Nome: EventoAtualizada,
			Chave: id + "|atualizada|" + agora, Dados: dadosDoFato(l.TarefaID, fonteDe(ctx, quem)), Extra: []string{nome}}})
	}
	if err := eventos.PublicarLote(ctx, tx, lote); err != nil {
		return fmt.Errorf("publicar tarefas atualizadas: %w", err)
	}
	return nil
}

func editarCampoHTTP(b Transacional) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := noDoCaminho(w, r)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if _, err := buscarCampo(r.Context(), db.New(b), quem.TenantID, id, false); err != nil {
			falharClickNM(w, r, "achar campo", err)
			return
		}
		var c corpoEditarCampo
		if err := lerCorpo(r, &c); err != nil || c.vazio() {
			recusarCorpo(w, err)
			return
		}
		if t := conferirNomeDescricao(c.Nome, c.Descricao.valor); t != "" {
			sessao.Problema(w, http.StatusUnprocessableEntity, t)
			return
		}
		campo, err := EditarCampo(r.Context(), b, quem, id, c)
		if err != nil {
			falharClickNM(w, r, "editar campo", err)
			return
		}
		responder(w, http.StatusOK, campo)
	}
}
