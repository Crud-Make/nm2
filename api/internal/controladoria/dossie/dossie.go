// Package dossie junta o que o NM tem de um cliente para o Caco contar o histórico da demanda (spec 115, item 14b).
package dossie

import (
	"context"
	"encoding/json"
	"log/slog"
	"slices"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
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
// tem o nome como foi escrito e qual parecido foi usado, ou que a pasta está arquivada. A parte que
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
	pagina             pagina
}

// ParaVoz deixa só os primeiros itens de cada parte, para todas caberem no corte da voz; o total continua o de tudo. As tarefas
// sem pasta e os itens de checklist só vão se couberem sem empurrar outra parte para fora do corte; senão, só o total deles. As outras
// encurtam juntas até um item e, com texto comprido, as últimas ficam só com o total: o que o corte da voz come, quem continua não ouve mais.
func (h Historico) ParaVoz() Historico {
	h = h.cortar(tetoNaVoz)
	if h.pagina.parte == "" && h.TarefasSemPasta != nil && !h.cabeNaVoz() {
		h.TarefasSemPasta = h.TarefasSemPasta.cortar(0)
	}
	if h.pagina.parte == "" && h.ItensDeChecklist != nil && !h.cabeNaVoz() {
		h.ItensDeChecklist = h.ItensDeChecklist.cortar(0)
	}
	for n := tetoNaVoz - 1; n > 0 && !h.cabeNaVoz(); n-- {
		h = h.cortar(n)
	}
	if h.pagina.parte != "" { // sozinha, a parte anda sempre um item
		return h
	}
	for _, tirar := range []func(){func() { h.Feito = primeiros(h.Feito, 0) }, func() { h.Processos = primeiros(h.Processos, 0) },
		func() { h.ProximasAudiencias = primeiros(h.ProximasAudiencias, 0) }, func() { h.Prazos = primeiros(h.Prazos, 0) },
		func() { h.DocumentosFaltando = primeiros(h.DocumentosFaltando, 0) }} {
		if !h.cabeNaVoz() {
			tirar()
		}
	}
	return h
}

func (h Historico) cortar(n int) Historico {
	h.TarefasAbertas, h.Pendencias, h.DocumentosFaltando = primeiros(h.TarefasAbertas, n), primeiros(h.Pendencias, n), primeiros(h.DocumentosFaltando, n)
	h.Prazos, h.ProximasAudiencias = primeiros(h.Prazos, n), primeiros(h.ProximasAudiencias, n)
	h.Processos, h.Feito = primeiros(h.Processos, n), primeiros(h.Feito, n)
	h.ItensDeChecklist, h.TarefasSemPasta = primeiros(h.ItensDeChecklist, n), primeiros(h.TarefasSemPasta, n)
	return h
}

func (h Historico) cabeNaVoz() bool {
	b, err := json.Marshal(h)
	return err == nil && utf8.RuneCount(b) <= runasNaVoz
}

func primeiros[T any](l *Lista[T], n int) *Lista[T] {
	if l == nil {
		return nil
	}
	return l.cortar(n)
}

// Ler junta o histórico do cliente achado por nome, CPF, CNJ ou pelo link de um candidato. A leitura que falha vai em
// NaoLido e não derruba as outras; nenhuma pasta é acervo.ErrClienteNaoEncontrado. Do cliente com processamento travado,
// quem não é admin recebe só o nome e o aviso, sem mais nenhuma leitura. Com p.Parte, lê e devolve só ela e a ficha da pasta.
func Ler(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, p acervo.PedidoDoHistorico) (Historico, error) {
	pg, err := lerPagina(p)
	if err != nil {
		return Historico{}, err
	}
	ctx, cancelar := context.WithTimeout(ctx, prazoDaLeitura)
	defer cancelar()
	achadas, aviso, err := achar(ctx, pool, quem.TenantID, p.Cliente)
	if err != nil {
		return Historico{}, err
	}
	if len(achadas) > 1 {
		h, err := soCandidatos(ctx, pool, quem, achadas)
		h.Aviso = aviso
		return h, err
	}
	l := leitor{pool: pool, quem: quem, cliente: achadas[0].ID, agora: time.Now(), h: Historico{Aviso: aviso, cliente: achadas[0].ID, pagina: pg}}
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

// rodar lê ao mesmo tempo as partes de que o pedido precisa, espera todas e diz as que falharam.
func (l *leitor) rodar(ctx context.Context, partes []parte) {
	pg := l.h.pagina
	partes = slices.DeleteFunc(partes, func(p parte) bool {
		return !(p.campo != "" && pg.quer(p.campo)) && !(p.feito != "" && pg.quer(parteFeito))
	})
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
		if p.campo != "" && pg.quer(p.campo) {
			l.h.NaoLido = append(l.h.NaoLido, p.campo)
		}
		if p.feito != "" && pg.quer(parteFeito) {
			completo = false
			l.h.NaoLido = append(l.h.NaoLido, "feito ("+p.feito+")")
		}
	}
	if pg.quer(parteFeito) {
		l.juntarFatos(completo)
	}
}
