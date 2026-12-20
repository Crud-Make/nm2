package processos

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/agente/equipe"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/producao"
)

// RedigirDocumento é o x-agente de POST /v1/documentos-producao/redigir (spec 090, "Agente integrado").
var RedigirDocumento = ia.Ferramenta{
	Nivel:     2,
	Nome:      "redigir_documento",
	Descricao: "Redige petição, contrato, procuração, ofício, parecer ou outro documento jurídico pelo pedido, com os dados do cliente e do processo, e grava em rascunho na Produção Jurídica",
	Esquema: json.RawMessage(`{"type":"object","additionalProperties":false,"required":["categoria","tipoDocumento","pedido"],"properties":{
		"categoria":{"type":"string","enum":["peticao","contrato","documento","oficio","outro"],"description":"aba: peticao (peças), contrato, documento (procuração, declaração, requerimento, termo), oficio (ofício, notificação), outro (parecer, relatório)"},
		"tipoDocumento":{"type":"string","minLength":1,"maxLength":120,"description":"ex.: Procuração, Contrato de honorários, Petição inicial"},
		"area":{"type":"string","maxLength":80,"description":"área do direito, quando dita"},
		"pedido":{"type":"string","minLength":1,"maxLength":8000,"description":"o que a pessoa pediu, com os detalhes que ela deu"},
		"cliente":{"type":"string","minLength":2,"maxLength":100,"description":"nome ou CPF/CNPJ do cliente"},
		"processo":{"type":"string","minLength":2,"maxLength":100,"description":"número ou parte contrária do processo"}}}`),
}

// Redator é o Caco da Produção que redige e grava o rascunho ((*producao.IAJuridica).Redigir).
type Redator interface {
	Redigir(ctx context.Context, tenant pgtype.UUID, p producao.PedidoRedigir) (producao.Documento, error)
}

// Avisar posta uma mensagem do Caco na conversa da pessoa com o agente.
type Avisar func(ctx context.Context, quem sessao.Identidade, texto string) error

// limiteRedacao cobre os 120 s do modelo no Redigir mais a leitura da pasta e a gravação.
const limiteRedacao = 3 * time.Minute

// linkProducao abre o documento no editor da Produção Jurídica (?documento=<id>, spec 090).
const linkProducao = "/producao-juridica"

var categoriasProducao = map[string]bool{"peticao": true, "contrato": true, "documento": true, "oficio": true, "outro": true}

type redacao struct {
	redator Redator
	avisar  Avisar
	emCurso sync.Map // tenant:usuario → struct{}: uma redação por pessoa de cada vez
}

// ComRedigir liga redigir_documento: o Redigir leva até 120 s, mais que o laço da equipe, e roda em segundo plano.
func (e *Equipe) ComRedigir(r Redator, av Avisar) *Equipe {
	e.redacao = &redacao{redator: r, avisar: av}
	return e
}

type entradaRedigir struct {
	Categoria, TipoDocumento, Area, Pedido, Cliente, Processo string
}

func (en entradaRedigir) valida() bool {
	return categoriasProducao[en.Categoria] && preenchido(en.TipoDocumento, 120) && preenchido(en.Pedido, 8000) &&
		utf8.RuneCountInString(en.Area) <= 80 && utf8.RuneCountInString(en.Cliente) <= 100 && utf8.RuneCountInString(en.Processo) <= 100
}

func preenchido(s string, maximo int) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= maximo
}

// redigir confere papel e entrada, acha processo e cliente do tenant de quem pede e solta a redação em segundo plano.
func (v *vez) redigir(ctx context.Context, ch ia.Chamada) ia.Resultado {
	t := v.p.Quem.TenantID
	if !v.p.Quem.Papel.Alcanca(papelDaEscrita) {
		return equipe.Recusar(ctx, ch.Nome, t, semPermissao)
	}
	var en entradaRedigir
	if !ler(ch.Entrada, &en) || !en.valida() {
		return equipe.Recusar(ctx, ch.Nome, t, "Entrada inválida: categoria, tipoDocumento e pedido são obrigatórios.")
	}
	p := producao.PedidoRedigir{Categoria: en.Categoria, TipoDocumento: strings.TrimSpace(en.TipoDocumento),
		Area: strings.TrimSpace(en.Area), Pedido: en.Pedido, AutorID: v.p.Quem.UsuarioID}
	if recusa, err := v.ligar(ctx, en, &p); err != nil {
		return equipe.Devolver(ctx, ch.Nome, t, nil, err, "Não consegui procurar o cliente ou o processo agora.")
	} else if recusa != "" {
		return equipe.Recusar(ctx, ch.Nome, t, recusa)
	}
	r := v.e.redacao
	chave := t.String() + ":" + v.p.Quem.UsuarioID.String()
	if _, rodando := r.emCurso.LoadOrStore(chave, struct{}{}); rodando {
		return equipe.Recusar(ctx, ch.Nome, t, "Já há um documento desta pessoa sendo redigido; o próximo vem depois que ele chegar nesta conversa.")
	}
	// contexto próprio: a redação segue depois que a resposta do chat termina.
	go r.rodar(context.WithoutCancel(ctx), v.p.Quem, p, chave)
	return equipe.Devolver(ctx, ch.Nome, t, map[string]string{"situacao": "Comecei a redigir " + p.TipoDocumento +
		". Diga isso à pessoa; o rascunho chega nesta conversa em até dois minutos e nada é protocolado nem enviado ao cliente."}, nil, "")
}

// ligar põe no pedido o processo (e o cliente dele) e o cliente citados, só do tenant de quem pede.
func (v *vez) ligar(ctx context.Context, en entradaRedigir, p *producao.PedidoRedigir) (string, error) {
	if strings.TrimSpace(en.Processo) != "" {
		f, recusa, err := v.resolver(ctx, en.Processo)
		if err != nil || recusa != "" {
			return recusa, err
		}
		p.ProcessoID = f.ID
		if f.Cliente != nil {
			p.ClienteID = f.Cliente.ID
		}
	}
	if strings.TrimSpace(en.Cliente) == "" {
		return "", nil
	}
	id, recusa, err := v.cliente(ctx, en.Cliente)
	if err != nil || recusa != "" {
		return recusa, err
	}
	p.ClienteID = id
	return "", nil
}

// cliente acha a única pasta ativa do tenant por nome, CPF/CNPJ ou CNJ; recusa não vazia vai ao modelo como está.
func (v *vez) cliente(ctx context.Context, termo string) (pgtype.UUID, string, error) {
	ps, err := controladoria.BuscarPasta(ctx, v.e.pool, v.p.Quem.TenantID, termo)
	switch {
	case err != nil:
		return pgtype.UUID{}, "", err
	case len(ps) == 0:
		return pgtype.UUID{}, "Não achei cliente com esse nome ou CPF/CNPJ.", nil
	case len(ps) > 1:
		ns := make([]string, 0, 5)
		for _, p := range ps[:min(len(ps), 5)] {
			ns = append(ns, p.Nome)
		}
		return pgtype.UUID{}, "Mais de um cliente casa com isso; pergunte qual: " + strings.Join(ns, ", ") + ".", nil
	}
	return ps[0].ID, "", nil
}

func (r *redacao) rodar(ctx context.Context, quem sessao.Identidade, p producao.PedidoRedigir, chave string) {
	defer r.emCurso.Delete(chave)
	ctx, cancelar := context.WithTimeout(ctx, limiteRedacao)
	defer cancelar()
	d, err := r.redator.Redigir(ctx, quem.TenantID, p)
	if err != nil {
		slog.WarnContext(ctx, "processos.redigir_documento", "tenant_id", quem.TenantID.String(), "erro", err)
	}
	if err := r.avisar(ctx, quem, textoDaRedacao(p, d, err)); err != nil {
		slog.ErrorContext(ctx, "processos.redigir_documento: aviso", "tenant_id", quem.TenantID.String(), "erro", err)
	}
}

func textoDaRedacao(p producao.PedidoRedigir, d producao.Documento, err error) string {
	var eia *producao.ErroIA
	switch {
	case err == nil:
		return fmt.Sprintf("Rascunho pronto: %q, em %s?documento=%s. Revise antes de usar: nada foi protocolado nem enviado ao cliente.", d.Nome, linkProducao, d.ID)
	case errors.Is(err, producao.ErrTetoIA):
		return "Não redigi " + p.TipoDocumento + ": o limite de gasto com IA do mês acabou."
	case errors.Is(err, producao.ErrClienteNaoEncontrado), errors.Is(err, producao.ErrProcessoNaoEncontrado):
		return "Não redigi " + p.TipoDocumento + ": não achei o cliente ou o processo no cadastro."
	case errors.Is(err, producao.ErrPedidoInvalido), errors.Is(err, producao.ErrAnexosGrandes):
		return "Não redigi " + p.TipoDocumento + ": o pedido veio incompleto. Me diga de novo o tipo e o que deve constar."
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &eia):
		return "O Caco não conseguiu redigir " + p.TipoDocumento + " agora; nada foi gravado. Tente de novo em instantes."
	}
	return "Não consegui redigir " + p.TipoDocumento + " agora; nada foi gravado."
}
