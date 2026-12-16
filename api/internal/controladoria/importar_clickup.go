package controladoria

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/limite"
	"github.com/Crud-Make/nm2/api/internal/plataforma/rota"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// ResumoImportacao é o que entrou na pasta (spec 077, item 3).
type ResumoImportacao struct {
	Tarefas     int      `json:"tarefas"`
	Comentarios int      `json:"comentarios"`
	Documentos  int      `json:"documentos"`
	Pendencias  int      `json:"pendencias"`
	Avisos      []string `json:"avisos,omitempty"`
}

// Memoria guarda o documento como fonte de conhecimento do cliente, para o Caco ler (porta do módulo conhecimento).
type Memoria interface {
	EnviarDoCliente(ctx context.Context, quem sessao.Identidade, cliente, processo pgtype.UUID, nome string, dados []byte) error
}

// ArquivoImportado é um arquivo do pacote exportado do ClickUp.
type ArquivoImportado struct {
	Nome  string
	Dados []byte
}

// ImportarClickUp leva o pacote para a pasta: md com registro-clickup vira tarefa (origem importacao, chave clickup:<id>,
// sem aviso de prazo) e comentários; o resto vira anexo origem importacao; CNJ citado sem processo vira pendência.
// Repetir não duplica: a tarefa pela chave, o anexo pelo hash.
func ImportarClickUp(ctx context.Context, b Transacional, arq Arquivos, mem Memoria, tenant, cliente pgtype.UUID, a Autor, arquivos []ArquivoImportado) (ResumoImportacao, error) {
	var res ResumoImportacao
	var cnjs []string
	for _, f := range arquivos {
		regs := []RegistroClickUp(nil)
		if strings.EqualFold(filepath.Ext(f.Nome), ".md") {
			regs = LerClickUp(string(f.Dados))
		}
		if len(regs) == 0 {
			if _, err := GuardarDocumento(ctx, b, arq, tenant, cliente, pgtype.UUID{}, a, f.Nome, f.Dados, "importacao"); err != nil {
				if errors.Is(err, ErrAnexoTipo) || errors.Is(err, ErrAnexoGrande) {
					res.Avisos = append(res.Avisos, f.Nome)
					continue
				}
				return res, err
			}
			res.Documentos++
			quem := sessao.Identidade{TenantID: tenant, UsuarioID: a.UsuarioID}
			if err := mem.EnviarDoCliente(ctx, quem, cliente, pgtype.UUID{}, f.Nome, f.Dados); err != nil {
				return res, fmt.Errorf("memoria do cliente: %w", err)
			}
			continue
		}
		for _, r := range regs {
			novos, err := importarRegistro(ctx, b, tenant, cliente, a, r)
			if err != nil {
				return res, err
			}
			if novos >= 0 {
				res.Tarefas++
				res.Comentarios += novos
			}
			cnjs = append(cnjs, CNJsDoTexto(r.Titulo+"\n"+r.Descricao+"\n"+strings.Join(r.Comentarios, "\n"))...)
		}
	}
	n, err := pendenciasDeCNJ(ctx, b, tenant, cliente, a, cnjs)
	res.Pendencias = n
	return res, err
}

// importarRegistro cria a tarefa e os comentários numa transação; já importada devolve -1 e não mexe.
func importarRegistro(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor, r RegistroClickUp) (int, error) {
	tx, err := b.Begin(ctx)
	if err != nil {
		return 0, fmt.Errorf("importar tarefa: %w", err)
	}
	defer tx.Rollback(ctx) //nolint:errcheck // depois do commit não faz nada
	var id pgtype.UUID
	err = tx.QueryRow(ctx, `INSERT INTO tarefas (tenant_id, descricao, origem, chave_origem, motivo, status, prioridade, prazo, cliente_id, descricao_rica,
			concluida_em)
		VALUES ($1, $2, 'importacao', 'clickup:' || $3, 'Importada do ClickUp', $4, $5, $6, $7, $8, CASE WHEN $4 = 'concluida' THEN now() END)
		ON CONFLICT (tenant_id, origem, chave_origem) DO NOTHING RETURNING id`,
		tenant, cortar(r.Titulo, 500), r.ID, r.Status, r.Prioridade, r.Prazo, cliente, r.Descricao).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return -1, nil
	}
	if err != nil {
		return 0, fmt.Errorf("importar tarefa: %w", err)
	}
	for _, c := range r.Comentarios {
		if _, err := tx.Exec(ctx, `INSERT INTO tarefas_comentarios (tenant_id, tarefa_id, autor_id, texto) VALUES ($1, $2, $3, $4)`,
			tenant, id, a.UsuarioID, c); err != nil {
			return 0, fmt.Errorf("importar comentario: %w", err)
		}
	}
	if err := registrarHistorico(ctx, tx, tenant, cliente, a, "tarefa_importada", nil, map[string]string{"clickup": r.ID}); err != nil {
		return 0, err
	}
	return len(r.Comentarios), tx.Commit(ctx)
}

// pendenciasDeCNJ abre sem_processo para cada CNJ citado que não é processo deste escritório.
func pendenciasDeCNJ(ctx context.Context, b Transacional, tenant, cliente pgtype.UUID, a Autor, cnjs []string) (int, error) {
	if len(cnjs) == 0 {
		return 0, nil
	}
	rows, err := b.Query(ctx, `SELECT c FROM unnest($2::text[]) c
		WHERE NOT EXISTS (SELECT 1 FROM processos p WHERE p.tenant_id = $1 AND p.numero_cnj = c) GROUP BY c`, tenant, cnjs)
	if err != nil {
		return 0, fmt.Errorf("cnj sem processo: %w", err)
	}
	faltam, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return 0, fmt.Errorf("cnj sem processo: %w", err)
	}
	for _, c := range faltam {
		if _, err := RegistrarPendencia(ctx, b, tenant, cliente, a, "sem_processo", "Processo "+c+" citado no ClickUp e não cadastrado"); err != nil {
			return 0, err
		}
	}
	return len(faltam), nil
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func importarClickUpHTTP(b Transacional, arq Arquivos, mem Memoria) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cliente, ok := idDoCaminho(w, r, tituloNaoEncontrado)
		if !ok {
			return
		}
		quem, _ := sessao.Ler(r.Context())
		if err := pastaDoTenant(r.Context(), b, quem.TenantID, cliente); err != nil {
			falharAnexo(w, r, err)
			return
		}
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			recusarCorpo(w, err, "pacote invalido")
			return
		}
		cabs := r.MultipartForm.File["arquivos"]
		if len(cabs) == 0 || len(cabs) > 200 {
			sessao.Problema(w, http.StatusBadRequest, "envie de 1 a 200 arquivos")
			return
		}
		arquivos := make([]ArquivoImportado, 0, len(cabs))
		for _, c := range cabs {
			f, err := c.Open()
			if err != nil {
				recusarCorpo(w, err, "arquivo invalido")
				return
			}
			dados, err := io.ReadAll(io.LimitReader(f, anexoMaximo+1))
			f.Close() //nolint:errcheck,gosec // só leitura
			if err != nil {
				recusarCorpo(w, err, "arquivo invalido")
				return
			}
			arquivos = append(arquivos, ArquivoImportado{Nome: c.Filename, Dados: dados})
		}
		res, err := ImportarClickUp(r.Context(), b, arq, mem, quem.TenantID, cliente, Autor{UsuarioID: quem.UsuarioID}, arquivos)
		if err != nil {
			falhar(w, r, "importar clickup", err)
			return
		}
		responder(w, http.StatusAccepted, res)
	}
}

// RotasPasta077 entrega importação do ClickUp, pendências, histórico e documento por processo (spec 077).
func RotasPasta077(v sessao.Validador, b Transacional, arq Arquivos, mem Memoria) []rota.Rota {
	atendente := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Atendente, limite.Novo(n, time.Minute), h)
	}
	admin := func(n int, h http.HandlerFunc) http.HandlerFunc {
		return sessao.Proteger(v, sessao.Admin, limite.Novo(n, time.Minute), h)
	}
	return []rota.Rota{
		{Metodo: http.MethodPost, Caminho: "/v1/clientes/{id}/importacao-clickup", Handler: limitarCorpo(524288000, admin(6, importarClickUpHTTP(b, arq, mem)))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/pendencias", Handler: atendente(120, listarPendenciasHTTP(b))},
		{Metodo: http.MethodPost, Caminho: "/v1/clientes/{id}/pendencias/{pid}/resolver", Handler: admin(60, resolverPendenciaHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/historico", Handler: atendente(120, historicoHTTP(b))},
		{Metodo: http.MethodGet, Caminho: "/v1/clientes/{id}/historico-importado", Handler: atendente(120, historicoImportadoHTTP(b))},
		{Metodo: http.MethodPatch, Caminho: "/v1/clientes/{id}/anexos/{aid}", Handler: limitarCorpo(1024, atendente(60, moverAnexoHTTP(b)))},
	}
}
