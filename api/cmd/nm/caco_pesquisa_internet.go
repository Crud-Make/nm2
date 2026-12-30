package main

import (
	"context"
	"errors"
	"log/slog"
	"slices"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/agente/jurisprudencia"
	"github.com/Crud-Make/nm2/api/internal/agente/leis"
	"github.com/Crud-Make/nm2/api/internal/contato"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/minutas"
	"github.com/Crud-Make/nm2/api/internal/orquestrador"
	"github.com/Crud-Make/nm2/api/internal/processo"
	"github.com/Crud-Make/nm2/api/internal/producao"
	"github.com/Crud-Make/nm2/api/internal/recrutamento"
	"github.com/Crud-Make/nm2/api/internal/usuario"
)

// nomesDoEscritorio acha os clientes, contatos, leads, partes contrárias, candidatos e pessoas da equipe que o tema da pesquisa pode citar (spec 107).
// Falhou um, falhou tudo: sem a lista inteira, o tema não sai.
func nomesDoEscritorio(pool *pgxpool.Pool) orquestrador.NomesComPalavra {
	return func(ctx context.Context, tenant pgtype.UUID, palavras []string) ([]string, error) {
		clientes, err := controladoria.NomesDeClientesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		contatos, err := contato.NomesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		partes, err := processo.NomesDePartesComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		candidatos, err := recrutamento.NomesDeCandidatosComPalavra(ctx, pool, tenant, palavras)
		if err != nil {
			return nil, err
		}
		equipe, err := usuario.NomesDeUsuariosComPalavra(ctx, pool, tenant, palavras)
		return slices.Concat(clientes, contatos, partes, candidatos, equipe), err
	}
}

// tarjaDaPergunta liga a tarja do que se digita na Produção Jurídica aos nomes cadastrados do escritório (spec 115, item 12b).
func tarjaDaPergunta(pool *pgxpool.Pool) producao.TarjaDaPergunta {
	nomes := minutas.NomesComPalavra(nomesDoEscritorio(pool))
	return func(ctx context.Context, tenant pgtype.UUID, textos ...string) producao.Tarjador {
		return minutas.TarjaDaPergunta(ctx, nomes, tenant, textos...)
	}
}

// semDadoNoRegistro é o que o modelo escreveu na consulta à lei como a direção o lê, com "[nome]" onde havia alguém do escritório (spec
// 116, item 14). Sem conseguir ler os nomes, o texto não fica.
func semDadoNoRegistro(pool *pgxpool.Pool) leis.Tarjar {
	nomes := nomesDoEscritorio(pool)
	return func(ctx context.Context, tenant pgtype.UUID, texto string) string {
		achados, err := nomes(ctx, tenant, minutas.PalavrasDoTema(texto))
		if err != nil {
			slog.WarnContext(ctx, "consulta à lei: texto fora do registro, nomes do escritório não lidos", "tenant_id", tenant.String(), "erro", err)
			return minutas.TermoComDado
		}
		return minutas.TermoDoRegistro(texto, achados)
	}
}

const (
	avisoSemTema = "Não consultei a jurisprudência dos tribunais: só o tema jurídico pode sair do escritório, em até 200 caracteres e sem " +
		"dado de cliente ou de caso. Pergunte só pelo tema que eu busco."
	avisoSemJurisprudencia = "Não consegui consultar a jurisprudência direto nos tribunais agora."
	avisoJulgadoNaoAchado  = "Busquei direto no tribunal e não achei julgado com esses termos. Isso não prova que não existe; no STJ, a " +
		"busca só lê o último mês publicado."
)

// trechosDeJurisprudencia são os julgados para a pergunta; não consultou, vai no lugar deles o aviso que diz isso (spec 113, item 1).
func trechosDeJurisprudencia(ctx context.Context, c *jurisprudencia.Consulta, tenant pgtype.UUID, pergunta, conversa string) []acervo.Trecho {
	julgados, err := c.Trechos(ctx, tenant, pergunta, conversa)
	if err != nil {
		slog.WarnContext(ctx, "acervo: jurisprudencia", "tenant_id", tenant.String(), "erro", err)
		aviso := avisoSemJurisprudencia
		switch {
		case errors.Is(err, jurisprudencia.ErrTemaRecusado):
			aviso = avisoSemTema
		case errors.Is(err, jurisprudencia.ErrVoltouVazia):
			aviso = avisoJulgadoNaoAchado
		}
		return []acervo.Trecho{{Conteudo: aviso, Aviso: true}}
	}
	ts := make([]acervo.Trecho, len(julgados))
	for i, j := range julgados {
		ts[i] = acervo.Trecho{Conteudo: j, Nota: 1, Fonte: jurisprudencia.Fonte}
	}
	return ts
}
