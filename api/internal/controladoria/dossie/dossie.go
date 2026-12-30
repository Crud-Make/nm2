// Package dossie junta o que o NM tem de um cliente para o Caco contar o histórico da demanda (spec 115, item 14b).
package dossie

import (
	"context"
	"encoding/json"
	"log/slog"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	prazoDaLeitura = 10 * time.Second
	tetoDeFatos    = 30
	tetoDaLista    = 20
	tetoNaVoz      = 3
	runasNaVoz     = 2800 // a voz corta em 3000 (caco.VozAoVivo.Executar), já com o delimitador <conteudo>
)

// Historico é o que se sabe de um cliente. Com mais de uma pasta para o termo, só Candidatos vem preenchido. Aviso diz que ninguém
// tem o nome como foi escrito e qual parecido foi usado. A parte que
// não foi lida não aparece e é dita em NaoLido; o "feito" incompleto diz ali o que faltou. A ordem é a do JSON: a voz
// corta a resposta em 3.000 caracteres, então o Feito, o mais longo, fica por último.
type Historico struct {
	Aviso              string                 `json:"aviso,omitempty"`
	Candidatos         []Candidato            `json:"candidatos,omitempty"`
	MaisCandidatos     bool                   `json:"maisCandidatos,omitempty"`
	Pasta              *Pasta                 `json:"pasta,omitempty"`
	NaoLido            []string               `json:"naoLido,omitempty"`
	UltimaProvidencia  *Fato                  `json:"ultimaProvidencia,omitempty"`
	TarefasAbertas     *Lista[Tarefa]         `json:"tarefasAbertas,omitempty"`
	Pendencias         *Lista[Pendencia]      `json:"pendencias,omitempty"`
	DocumentosFaltando *Lista[Documento]      `json:"documentosFaltando,omitempty"`
	ItensDeChecklist   *Lista[ItemAberto]     `json:"itensDeChecklistAbertos,omitempty"`
	Prazos             *Lista[Prazo]          `json:"prazos,omitempty"`
	ProximasAudiencias *Lista[Audiencia]      `json:"proximasAudiencias,omitempty"`
	Processos          *Lista[Processo]       `json:"processos,omitempty"`
	TarefasSemPasta    *Lista[TarefaSemPasta] `json:"tarefasSemPasta,omitempty"`
	Feito              *Lista[Fato]           `json:"feito,omitempty"`
	cliente            pgtype.UUID            // de quem é, para o registro da consulta; não vai ao modelo
}

// Lista é uma parte com teto: Total conta tudo e ForaDaLista, o que não coube.
type Lista[T any] struct {
	Total       int `json:"total"`
	ForaDaLista int `json:"foraDaLista,omitempty"`
	Itens       []T `json:"itens,omitempty"`
}

func lista[T any](itens []T, total int) *Lista[T] {
	return &Lista[T]{Total: total, ForaDaLista: total - len(itens), Itens: itens}
}

// ParaVoz deixa só os primeiros itens de cada parte, para todas caberem no corte da voz; o total continua o de tudo. As tarefas
// sem pasta e os itens de checklist só vão se couberem sem empurrar outra parte para fora do corte; senão, só o total deles.
func (h Historico) ParaVoz() Historico {
	h.TarefasAbertas, h.Pendencias, h.DocumentosFaltando = primeiros(h.TarefasAbertas), primeiros(h.Pendencias), primeiros(h.DocumentosFaltando)
	h.Prazos, h.ProximasAudiencias = primeiros(h.Prazos), primeiros(h.ProximasAudiencias)
	h.Processos, h.Feito = primeiros(h.Processos), primeiros(h.Feito)
	h.ItensDeChecklist, h.TarefasSemPasta = primeiros(h.ItensDeChecklist), primeiros(h.TarefasSemPasta)
	if h.TarefasSemPasta != nil && !h.cabeNaVoz() {
		h.TarefasSemPasta = lista[TarefaSemPasta](nil, h.TarefasSemPasta.Total)
	}
	if h.ItensDeChecklist != nil && !h.cabeNaVoz() {
		h.ItensDeChecklist = lista[ItemAberto](nil, h.ItensDeChecklist.Total)
	}
	return h
}

func (h Historico) cabeNaVoz() bool {
	b, err := json.Marshal(h)
	return err == nil && utf8.RuneCount(b) <= runasNaVoz
}

func primeiros[T any](l *Lista[T]) *Lista[T] {
	if l == nil || len(l.Itens) <= tetoNaVoz {
		return l
	}
	return lista(l.Itens[:tetoNaVoz], l.Total)
}

// Ler junta o histórico do cliente achado por nome, CPF, CNJ ou pelo link de um candidato. A leitura que falha vai em
// NaoLido e não derruba as outras; nenhuma pasta é acervo.ErrClienteNaoEncontrado. Do cliente com processamento travado,
// quem não é admin recebe só o nome e o aviso, sem mais nenhuma leitura.
func Ler(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, termo string) (Historico, error) {
	ctx, cancelar := context.WithTimeout(ctx, prazoDaLeitura)
	defer cancelar()
	achadas, aviso, err := achar(ctx, pool, quem.TenantID, termo)
	if err != nil {
		return Historico{}, err
	}
	if len(achadas) > 1 {
		h, err := soCandidatos(ctx, pool, quem, achadas)
		h.Aviso = aviso
		return h, err
	}
	l := leitor{pool: pool, quem: quem, cliente: achadas[0].ID, agora: time.Now(), h: Historico{Aviso: aviso, cliente: achadas[0].ID}}
	if err := l.pasta(ctx); err != nil {
		return Historico{}, err
	}
	if l.h.Pasta.Restrito != "" {
		return l.h, nil
	}
	l.rodar(ctx, []parte{
		{"tarefasAbertas", "", l.tarefasAbertas},
		{"pendencias", "", l.pendencias},
		{"documentosFaltando", "", l.documentosFaltando},
		{"itensDeChecklistAbertos", "", l.itensDeChecklist},
		{"prazos", "", l.prazos},
		{"processos", "", l.processos},
		{"tarefasSemPasta", "", l.tarefasSemPasta},
		{"proximasAudiencias", "audiências", l.audiencias},
		{"", "mudanças na pasta, pendências resolvidas e documentos", l.fatosDaPasta},
		{"", "tarefas concluídas, comentários, mudanças de status, itens marcados e anexos", l.fatosDasTarefas},
		{"", "andamentos", l.fatosDosProcessos},
	})
	return l.h, nil
}

// leitor guarda o que as partes leem; cada uma escreve só no seu campo de h e na sua fonte de fatos.
type leitor struct {
	pool    *pgxpool.Pool
	quem    sessao.Identidade
	cliente pgtype.UUID
	agora   time.Time
	h       Historico
	fontes  [4]fonte
}

// parte é uma leitura: campo é o do JSON e feito, o que ela põe no "feito"; vazio é o que ela não preenche.
type parte struct {
	campo, feito string
	ler          func(context.Context) error
}

// rodar lê as partes ao mesmo tempo, espera todas e diz as que falharam.
func (l *leitor) rodar(ctx context.Context, partes []parte) {
	erros := make([]error, len(partes))
	var wg sync.WaitGroup
	for i, p := range partes {
		wg.Go(func() { erros[i] = p.ler(ctx) })
	}
	wg.Wait()
	completo := true
	for i, p := range partes {
		if erros[i] == nil {
			continue
		}
		slog.WarnContext(ctx, "dossie: parte não lida", "tenant_id", l.quem.TenantID.String(), "parte", p.campo+p.feito, "erro", erros[i])
		if p.campo != "" {
			l.h.NaoLido = append(l.h.NaoLido, p.campo)
		}
		if p.feito != "" {
			completo = false
			l.h.NaoLido = append(l.h.NaoLido, "feito ("+p.feito+")")
		}
	}
	l.juntarFatos(completo)
}
