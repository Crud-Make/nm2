package formulario

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/eventos"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// Envio da página pública (spec 055-F): confere as respostas, cria a tarefa na lista com origem formulario e grava o
// envio na mesma transação; o tarefa.criada.v1 sai com fonte formulario e dispara as automações (E1).

// Limite por formulário: 10 envios do mesmo IP a cada 10 minutos.
const (
	maxEnviosPorIP  = 10
	janelaEnviosPor = 10 * time.Minute
)

// ErrMuitosEnvios vira 429: o IP passou do limite de envios no formulário.
var ErrMuitosEnvios = errors.New("muitos envios do mesmo IP")

const tituloConfigDoFormulario = "O formulário precisa ser revisto por quem o criou"

// Os envios ficam 24 h: o ip_hash só serve ao limite, e sai no próprio envio do formulário.
const guardaEnvios = 24 * time.Hour

// PortasFormulario é o que os formulários usam fora do banco: a chave do ip_hash, a mídia (arquivo, assinatura e capa)
// e o Turnstile do captcha.
type PortasFormulario struct {
	Chave    ChaveIP
	Arquivos tarefa.Arquivos
	Captcha  Turnstile
}

// EnvioPublico é o envio lido da requisição: as respostas, os arquivos do multipart e o IP de quem enviou.
type EnvioPublico struct {
	Envio    EnvioFormulario
	Arquivos []ArquivoEnviado
	IP       string
}

// EnviarFormulario recebe o envio; a isca (nm_hp_x) preenchida devolve a mesma resposta sem criar nada. A ordem é isca,
// limite por IP, captcha e respostas: o 429 não gasta a verificação no Turnstile.
func EnviarFormulario(ctx context.Context, b tarefa.Transacional, p PortasFormulario, token string, e EnvioPublico) (RespostaEnvio, error) {
	f, err := formularioPorToken(ctx, b, token)
	if err != nil {
		return RespostaEnvio{}, err
	}
	if strings.TrimSpace(e.Envio.Isca) != "" {
		return respostaDoEnvio(f.config), nil
	}
	ipHash := p.Chave.hashDoIP(f.tenant, e.IP)
	if err := conferirLimite(ctx, db.New(b), f, ipHash); err != nil {
		return RespostaEnvio{}, err
	}
	if f.config.CaptchaLigado {
		if err := p.Captcha.conferir(ctx, e.Envio.TurnstileToken, e.IP); err != nil {
			return RespostaEnvio{}, err
		}
	}
	equipe, err := equipeDoFormulario(ctx, b, f)
	if err != nil {
		return RespostaEnvio{}, err
	}
	x := extrasDoEnvio{equipe: porID(equipe), arquivos: e.Arquivos}
	rs, err := conferirRespostas(f.perguntas, e.Envio.Respostas, x)
	if err != nil {
		return RespostaEnvio{}, err
	}
	if err := gravarEnvio(ctx, b, p.Arquivos, f, rs, x.equipe, ipHash); err != nil {
		return RespostaEnvio{}, recusaDoEnvio(f, err)
	}
	return respostaDoEnvio(f.config), nil
}

// gravarEnvio cria a tarefa, os anexos e o envio numa transação; o limite é conferido de novo nela (dois envios ao mesmo
// tempo). Desfeita a transação, os arquivos guardados saem do disco.
func gravarEnvio(ctx context.Context, b tarefa.Transacional, arq tarefa.Arquivos, f formularioPublicado, rs map[string]resposta, equipe map[string]string, ipHash []byte) error {
	var midias []pgtype.UUID
	err := eventos.EmTransacao(ctx, b, func(tx pgx.Tx) error {
		if err := conferirLimite(ctx, db.New(tx), f, ipHash); err != nil {
			return err
		}
		id, err := criarDoFormulario(ctx, tx, f, rs, equipe)
		if err != nil {
			return err
		}
		if midias, err = anexarDoEnvio(ctx, tx, arq, f, id, rs); err != nil {
			return err
		}
		_, err = db.New(tx).CriarEnvioFormulario(ctx, db.CriarEnvioFormularioParams{TenantID: f.tenant, FormularioID: f.id,
			TarefaID: id, IpHash: ipHash})
		if err != nil {
			return fmt.Errorf("gravar envio do formulário: %w", err)
		}
		return nil
	})
	if err != nil {
		tarefa.RemoverArquivos(ctx, arq, f.tenant, midias)
	}
	return err
}

// conferirLimite apaga os envios vencidos do formulário e conta os do IP na janela.
func conferirLimite(ctx context.Context, q *db.Queries, f formularioPublicado, ipHash []byte) error {
	agora := time.Now()
	if err := q.ExpurgarEnviosFormulario(ctx, db.ExpurgarEnviosFormularioParams{TenantID: f.tenant, FormularioID: f.id,
		Antes: pgtype.Timestamptz{Time: agora.Add(-guardaEnvios), Valid: true}}); err != nil {
		return fmt.Errorf("expurgar envios do formulário: %w", err)
	}
	n, err := q.ContarEnviosRecentes(ctx, db.ContarEnviosRecentesParams{TenantID: f.tenant, FormularioID: f.id, IpHash: ipHash,
		Desde: pgtype.Timestamptz{Time: agora.Add(-janelaEnviosPor), Valid: true}})
	if err != nil {
		return fmt.Errorf("contar envios do formulário: %w", err)
	}
	if n >= maxEnviosPorIP {
		return ErrMuitosEnvios
	}
	return nil
}

// criarDoFormulario é o criarNova sem cobrar os campos obrigatórios da lista (quem responde não os vê), com o status,
// o tipo e os responsáveis da config; os valores dos campos saem das respostas com os campos em vigor da lista.
func criarDoFormulario(ctx context.Context, tx pgx.Tx, f formularioPublicado, rs map[string]resposta, equipe map[string]string) (pgtype.UUID, error) {
	quem := tarefa.IdentidadeDoAgente(f.tenant)
	ls, err := responsaveisDaConfig(ctx, db.New(tx), f)
	if err != nil {
		return pgtype.UUID{}, err
	}
	p := paramsDoEnvio(f, rs)
	if len(ls.ResponsavelIDs) > 0 {
		p.ResponsavelID = ls.ResponsavelIDs[0]
	}
	c := tarefa.NovaClickNM{ListaID: f.lista, DescricaoRica: p.DescricaoRica, PrazoComHora: p.PrazoComHora, Listas: ls,
		SemObrigatorios: true, PrioridadeEscolhida: respondeuPrioridade(f, rs), ValoresDe: func(campos map[string]tarefa.CampoPersonalizado) ([]tarefa.ValorNovo, error) {
			return valoresDoEnvio(f, rs, campos)
		}}
	_ = c.StatusID.Scan(f.config.StatusID) // conferidos ao salvar; vazio fica inválido
	_ = c.TipoID.Scan(f.config.TipoID)
	// o campo tipo pessoas confere contra a equipe ativa lida no envio (pergunta pessoas)
	return tarefa.CriarNova(ctx, tx, tarefa.Donos{Nomes: nomesDaEquipe(equipe)}, quem, p, c)
}

// respondeuPrioridade: a pergunta de destino prioridade foi respondida (a média dela é escolha, spec 055-L1).
func respondeuPrioridade(f formularioPublicado, rs map[string]resposta) bool {
	return slices.ContainsFunc(f.perguntas, func(p PerguntaFormulario) bool {
		_, ok := rs[p.ID]
		return ok && p.Destino == destinoPrioridade
	})
}

// responsaveisDaConfig tira quem saiu da equipe depois de salvo o formulário.
func responsaveisDaConfig(ctx context.Context, q *db.Queries, f formularioPublicado) (tarefa.Listas, error) {
	var ids []pgtype.UUID
	for _, s := range f.config.ResponsavelIDs {
		var id pgtype.UUID
		if id.Scan(s) == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		return tarefa.Listas{}, nil
	}
	fora, err := q.ForaDaEquipe(ctx, db.ForaDaEquipeParams{Ids: ids, TenantID: f.tenant})
	if err != nil {
		return tarefa.Listas{}, fmt.Errorf("conferir responsáveis do envio: %w", err)
	}
	var ficam []pgtype.UUID
	for _, id := range ids {
		if !slices.Contains(fora, id) {
			ficam = append(ficam, id)
		}
	}
	return tarefa.Listas{ResponsavelIDs: ficam}, nil
}

// recusaDoEnvio: o valor recusado pelo campo vira 422 com o id da pergunta; outra regra (status ou campo que mudou
// depois de salvo) vira 422 sem detalhe interno.
func recusaDoEnvio(f formularioPublicado, err error) error {
	r, ok := errors.AsType[*tarefa.ErrRegraClickNM](err)
	if !ok {
		if _, vinculo := errors.AsType[*tarefa.ErrVinculo](err); vinculo {
			return &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloConfigDoFormulario}
		}
		return err
	}
	if r.Titulo == tituloTelefoneInvalido {
		return r // já vem com o id da pergunta (valoresDoEnvio)
	}
	for _, p := range f.perguntas {
		if r.CampoID != "" && p.Destino == tarefa.PrefixoCampo+r.CampoID {
			return recusaResposta(p.ID, tituloRespostaInvalida)
		}
	}
	return &tarefa.ErrRegraClickNM{Status: http.StatusUnprocessableEntity, Titulo: tituloConfigDoFormulario}
}
