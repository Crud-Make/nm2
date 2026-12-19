package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// Validacao compara o original de cada fonte com os trechos gravados (spec 091, "Correção e validação"); só leitura,
// nunca leva valor de credencial.
type Validacao struct {
	FontesConferidas int                 `json:"fontesConferidas"`
	FontesOK         int                 `json:"fontesOk"`
	FontesPuladas    int                 `json:"fontesPuladas"` // áudio, foto ou PDF digitalizado: o original pede o modelo
	Trechos          int                 `json:"trechos"`
	TrechosComTarefa int                 `json:"trechosComTarefa"`
	Problemas        map[string]int      `json:"problemas"`
	Fontes           []FonteValidada     `json:"fontes"`
	Exemplos         []ProblemaFragmento `json:"exemplos"`
	Parcial          bool                `json:"parcial"`
}

// FonteValidada é a conta de uma fonte.
type FonteValidada struct {
	Nome                string         `json:"nome"`
	Trechos             int            `json:"trechos"`
	TarefasNoOriginal   int            `json:"tarefasNoOriginal"`
	TarefasComFragmento int            `json:"tarefasComFragmento"`
	Problemas           map[string]int `json:"problemas"`
}

// ProblemaFragmento é um exemplo de problema; Parte começa em 1 (0 quando a tarefa não tem trecho).
type ProblemaFragmento struct {
	Fonte        string   `json:"fonte"`
	Parte        int      `json:"parte"`
	Tarefa       string   `json:"tarefa,omitempty"`
	Tipo         string   `json:"tipo"`
	IDsEstranhos []string `json:"idsEstranhos,omitempty"`
	UltimaLinha  string   `json:"ultimaLinha,omitempty"`
}

// fonteAValidar é a fonte com versão ativa que entra na conferência.
type fonteAValidar struct {
	id                pgtype.UUID
	nome, tipo, texto string
	arquivo           bool
	fragmentador      int16
}

// ValidarFragmentos confere as fontes do tenant (filtro: trecho do nome; vazio: as com tarefa e as do Drive). Prazo
// estourado devolve o que já conferiu com Parcial.
func (s *Servico) ValidarFragmentos(ctx context.Context, tenant pgtype.UUID, filtroNome string) (Validacao, error) {
	v := Validacao{Problemas: map[string]int{}, Fontes: []FonteValidada{}, Exemplos: []ProblemaFragmento{}}
	fontes, err := s.fontesAValidar(ctx, tenant, filtroNome)
	if err != nil {
		return v, err
	}
	for _, f := range fontes {
		if ctx.Err() != nil {
			v.Parcial = true
			break
		}
		if err := s.validarFonte(ctx, tenant, f, &v); err != nil {
			if ctx.Err() != nil {
				v.Parcial = true
				break
			}
			return v, err
		}
	}
	return v, nil
}

// fontesAValidar lista as fontes não arquivadas com versão ativa.
func (s *Servico) fontesAValidar(ctx context.Context, tenant pgtype.UUID, filtro string) ([]fonteAValidar, error) {
	rows, err := s.pool.Query(ctx, `SELECT f.id, f.nome, f.tipo, f.texto, f.nome_arquivo IS NOT NULL, v.fragmentador
		FROM fontes_conhecimento f
		JOIN versoes_conhecimento v ON v.tenant_id = f.tenant_id AND v.fonte_id = f.id AND v.id = f.versao_ativa_id
		WHERE f.tenant_id = $1 AND f.estado <> 'arquivada' AND CASE WHEN $2 <> '' THEN strpos(lower(f.nome), lower($2)) > 0
			ELSE f.nome LIKE 'Drive · %' OR EXISTS (SELECT 1 FROM trechos_conhecimento t WHERE t.tenant_id = f.tenant_id
				AND t.versao_id = f.versao_ativa_id AND t.tarefa_id IS NOT NULL) END
		ORDER BY f.nome, f.id`, tenant, filtro)
	if err != nil {
		return nil, fmt.Errorf("listar fontes a validar: %w", err)
	}
	fs, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (fonteAValidar, error) {
		var f fonteAValidar
		return f, r.Scan(&f.id, &f.nome, &f.tipo, &f.texto, &f.arquivo, &f.fragmentador)
	})
	if err != nil {
		return nil, fmt.Errorf("listar fontes a validar: %w", err)
	}
	return fs, nil
}

// trechosAtivos lê os trechos da versão ativa da fonte em ordem.
func (s *Servico) trechosAtivos(ctx context.Context, tenant, fonte pgtype.UUID) ([]trechoGravado, error) {
	rows, err := s.pool.Query(ctx, `SELECT t.posicao, t.conteudo, coalesce(t.tarefa_id, '') FROM trechos_conhecimento t
		JOIN fontes_conhecimento f ON f.tenant_id = t.tenant_id AND f.id = t.fonte_id AND f.versao_ativa_id = t.versao_id
		WHERE t.tenant_id = $1 AND t.fonte_id = $2 ORDER BY t.posicao`, tenant, fonte)
	if err != nil {
		return nil, fmt.Errorf("ler trechos: %w", err)
	}
	ts, err := pgx.CollectRows(rows, func(r pgx.CollectableRow) (trechoGravado, error) {
		var t trechoGravado
		return t, r.Scan(&t.posicao, &t.conteudo, &t.tarefa)
	})
	if err != nil {
		return nil, fmt.Errorf("ler trechos: %w", err)
	}
	return ts, nil
}

// originalDe é o texto que a indexação fragmenta (extraído e mascarado), sem chamar modelo; pular diz que o original
// só sai pelo modelo (áudio, foto, PDF digitalizado).
func (s *Servico) originalDe(ctx context.Context, tenant pgtype.UUID, f fonteAValidar) (texto string, pular bool, err error) {
	if !f.arquivo {
		return mascararCredenciais(f.texto), false, nil
	}
	dados, err := s.arquivos.ler(tenant.String(), f.id.String())
	if err != nil {
		return "", false, err
	}
	if tipo, _ := mimeDaMidia(dados); tipo != "" {
		return "", true, nil
	}
	texto, err = extrairTexto(ctx, dados, s.prazoPDF)
	if errors.Is(err, errSemTexto) {
		return "", true, nil
	}
	if err != nil {
		return "", false, err
	}
	return mascararCredenciais(texto), false, nil
}
