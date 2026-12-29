package formulario

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Conferência no banco ao salvar (spec 055-F): o campo do destino é da lista e de tipo compatível, e os ids da config
// são do escritório (pessoa e tipo) e da lista (status). O 422 traz o caminho.

// camposCompativeis é, por tipo de pergunta, os tipos de campo personalizado que recebem a resposta. Só entra o campo
// cuja regra quem responde consegue cumprir: o texto curto não vai para E-mail nem URL (a página não confere o formato);
// o telefone vai para o campo Telefone normalizado em E.164 (telefoneE164).
var camposCompativeis = map[string][]string{
	perguntaTextoCurto:     {tarefa.TipoCampoTexto, tarefa.TipoCampoTelefone},
	perguntaTextoLongo:     {tarefa.TipoCampoTextoLongo, tarefa.TipoCampoTexto},
	perguntaNumero:         {tarefa.TipoCampoNumero},
	perguntaData:           {tarefa.TipoCampoData},
	perguntaEscolhaUnica:   {tarefa.TipoCampoListaSuspensa},
	perguntaVariasEscolhas: {tarefa.TipoCampoEtiquetas},
	perguntaEmail:          {tarefa.TipoCampoEmail, tarefa.TipoCampoTexto},
	perguntaTelefone:       {tarefa.TipoCampoTelefone, tarefa.TipoCampoTexto},
	perguntaArquivo:        {tarefa.TipoCampoArquivos},
	perguntaAssinatura:     {tarefa.TipoCampoArquivos},
	perguntaPessoas:        {tarefa.TipoCampoPessoas},
}

// conferirNoBanco confere destinos de campo e a config contra o escritório e a lista do formulário.
func conferirNoBanco(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista pgtype.UUID, ps []PerguntaFormulario, ids idsDaConfig) error {
	if err := conferirCamposDestino(ctx, q, quem, lista, ps); err != nil {
		return err
	}
	if len(ids.responsaveis) > 0 {
		fora, err := q.ForaDaEquipe(ctx, db.ForaDaEquipeParams{Ids: ids.responsaveis, TenantID: quem.TenantID})
		if err != nil {
			return fmt.Errorf("conferir responsáveis do formulário: %w", err)
		}
		if len(fora) > 0 {
			i := slices.Index(ids.responsaveis, fora[0])
			return tarefa.ErroConfig(fmt.Sprintf("config.responsavelIds[%d]", i), tituloConfigFormulario)
		}
	}
	if ids.statusID.Valid {
		_, err := tarefa.ConferirDestino(ctx, q, quem, lista, ids.statusID)
		if _, regra := errors.AsType[*tarefa.ErrRegraClickNM](err); regra {
			return tarefa.ErroConfig("config.statusId", tituloConfigFormulario)
		}
		if err != nil {
			return err
		}
	}
	return conferirTipoDaConfig(ctx, q, quem.TenantID, ids.tipoID)
}

func conferirTipoDaConfig(ctx context.Context, q *db.Queries, tenant, tipo pgtype.UUID) error {
	if !tipo.Valid {
		return nil
	}
	ts, err := q.ListarTiposTarefa(ctx, tenant)
	if err != nil {
		return fmt.Errorf("tipos do formulário: %w", err)
	}
	if !slices.ContainsFunc(ts, func(t db.ListarTiposTarefaRow) bool { return t.ID == tipo }) {
		return tarefa.ErroConfig("config.tipoId", tituloConfigFormulario)
	}
	return nil
}

// conferirCamposDestino: o campo:<id> é um campo em vigor na lista, de tipo compatível; na escolha, cada opção da
// pergunta existe com o mesmo nome no campo.
func conferirCamposDestino(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista pgtype.UUID, ps []PerguntaFormulario) error {
	if !slices.ContainsFunc(ps, func(p PerguntaFormulario) bool { return strings.HasPrefix(p.Destino, tarefa.PrefixoCampo) }) {
		return nil
	}
	porID, err := camposDaListaPorID(ctx, q, quem, lista)
	if err != nil {
		return err
	}
	for i, p := range ps {
		id, ehCampo := strings.CutPrefix(p.Destino, tarefa.PrefixoCampo)
		if !ehCampo {
			continue
		}
		c, ok := porID[id]
		// a pergunta de várias pessoas não cabe no campo de uma pessoa só
		cabe := !p.Varias || (c.Config.Varias != nil && *c.Config.Varias)
		if !ok || tarefa.Calculado(c) || !slices.Contains(camposCompativeis[p.Tipo], c.Tipo) || !opcoesNoCampo(p, c) || !cabe {
			return tarefa.ErroConfig(caminhoPergunta(i, "destino"), tituloDestinoInvalido)
		}
	}
	return nil
}

func camposDaListaPorID(ctx context.Context, q *db.Queries, quem sessao.Identidade, lista pgtype.UUID) (map[string]tarefa.CampoPersonalizado, error) {
	cs, err := tarefa.CamposEmVigor(ctx, q, quem, lista)
	if err != nil {
		return nil, err
	}
	porID := make(map[string]tarefa.CampoPersonalizado, len(cs))
	for _, c := range cs {
		porID[c.ID] = c.CampoPersonalizado
	}
	return porID, nil
}

func opcoesNoCampo(p PerguntaFormulario, c tarefa.CampoPersonalizado) bool {
	for _, o := range p.Opcoes {
		if opcaoPorNome(c.Config, o) == "" {
			return false
		}
	}
	return true
}

// opcaoPorNome é o id da opção do campo com aquele nome; vazio quando não há.
func opcaoPorNome(cfg tarefa.ConfigCampo, nome string) string {
	for _, o := range cfg.Opcoes {
		if o.Nome == nome {
			return o.ID
		}
	}
	return ""
}
