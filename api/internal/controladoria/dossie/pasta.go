package dossie

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/agente/acervo"
	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/controladoria/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/nome"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

const (
	linkDaPasta      = "/controladoria/"
	avisoRestrito    = "cliente com processamento travado: o histórico dele é só da direção"
	avisoArquivada   = " A pasta deste cliente está arquivada."
	ateArquivar      = " (até a pasta ser arquivada)"
	saiuDoEscritorio = " (saiu do escritório)" // a marca de PastaDoDossie
)

// Candidato é uma das pastas que o termo achou, com o que separa dois nomes iguais; o link volta como termo para abrir a escolhida.
type Candidato struct {
	Nome         string `json:"nome"`
	CPFFinal     string `json:"cpfFinal,omitempty"`
	Advogado     string `json:"advogado,omitempty"`
	ClienteDesde string `json:"clienteDesde,omitempty"`
	Link         string `json:"link"`
}

// Pasta é a ficha curta do cliente. Com Restrito, só o Nome vem junto; ProcessamentoTravado só o admin recebe.
type Pasta struct {
	Nome                 string `json:"nome"`
	Restrito             string `json:"restrito,omitempty"`
	ProcessamentoTravado bool   `json:"processamentoTravado,omitempty"`
	Situacao             string `json:"situacao,omitempty"`
	Arquivada            bool   `json:"arquivada,omitempty"`
	Advogado             string `json:"advogado,omitempty"`
	Estagiario           string `json:"estagiario,omitempty"`
	ClienteDesde         string `json:"clienteDesde,omitempty"`
	Link                 string `json:"link,omitempty"`
}

// achar procura entre as ativas e, sem nenhuma, entre as arquivadas. Só quando nada bate vem a de nome parecido, com o aviso
// do nome usado (spec 115, item 13b). O link de um candidato já é a escolha.
func achar(ctx context.Context, pool *pgxpool.Pool, tenant pgtype.UUID, termo string) (ps []controladoria.PastaAchada, aviso string, err error) {
	var id pgtype.UUID
	if id.Scan(strings.TrimPrefix(strings.TrimSpace(termo), linkDaPasta)) == nil {
		return []controladoria.PastaAchada{{ID: id}}, "", nil
	}
	ps, err = controladoria.BuscarPasta(ctx, pool, tenant, termo)
	if err == nil && len(ps) == 0 {
		ps, err = controladoria.BuscarPastaArquivada(ctx, pool, tenant, termo)
	}
	if err != nil || len(ps) > 0 {
		return ps, "", err
	}
	parecidas, err := controladoria.PastasParecidas(ctx, pool, tenant, termo)
	if err != nil {
		return nil, "", err
	}
	if len(parecidas) == 0 {
		return nil, "", acervo.ErrClienteNaoEncontrado
	}
	var nomes []string
	for _, p := range parecidas {
		ps, nomes = append(ps, controladoria.PastaAchada{ID: p.ID, Nome: p.Nome}), append(nomes, p.Nome)
	}
	return ps, nome.Aviso(termo, nomes), nil
}

// soCandidatos lista os homônimos com o que separa um do outro; do travado, quem não é da direção recebe só o nome e o link.
func soCandidatos(ctx context.Context, pool *pgxpool.Pool, quem sessao.Identidade, ps []controladoria.PastaAchada) (Historico, error) {
	h := Historico{MaisCandidatos: len(ps) > controladoria.MaxPastas}
	ps = ps[:min(len(ps), controladoria.MaxPastas)]
	ids := make([]pgtype.UUID, len(ps))
	for i, p := range ps {
		ids[i] = p.ID
		h.Candidatos = append(h.Candidatos, Candidato{Nome: p.Nome, Link: linkDaPasta + p.ID.String()})
	}
	dados, err := db.New(pool).DadosDosCandidatos(ctx, db.DadosDosCandidatosParams{TenantID: quem.TenantID, Ids: ids, Direcao: quem.Papel == sessao.Admin})
	if err != nil {
		return Historico{}, fmt.Errorf("dados dos homônimos: %w", err)
	}
	for _, d := range dados {
		c := &h.Candidatos[slices.Index(ids, d.ID)]
		c.CPFFinal, c.Advogado, c.ClienteDesde = finalDoCPF(d.Cpf), d.Advogado, dia(d.CriadoEm.Time)
	}
	return h, nil
}

// finalDoCPF são os 4 últimos dígitos: separam os homônimos sem levar o documento inteiro ao modelo.
func finalDoCPF(cpf string) string {
	digitos := strings.Map(func(r rune) rune {
		if r < '0' || r > '9' {
			return -1
		}
		return r
	}, cpf)
	return digitos[max(0, len(digitos)-4):]
}

func (l *leitor) pasta(ctx context.Context) error {
	p, err := db.New(l.pool).PastaDoDossie(ctx, db.PastaDoDossieParams{TenantID: l.quem.TenantID, ClienteID: l.cliente})
	if errors.Is(err, pgx.ErrNoRows) {
		return acervo.ErrClienteNaoEncontrado
	}
	if err != nil {
		return fmt.Errorf("pasta do cliente: %w", err)
	}
	// decisão do Thiago (spec 094, 20/12/2026, item 1): o histórico do cliente travado é só do admin, nem do gestor
	if !p.ProcessamentoAutorizado && l.quem.Papel != sessao.Admin {
		l.h.Pasta = &Pasta{Nome: p.Nome, Restrito: avisoRestrito}
		return nil
	}
	l.h.Pasta = &Pasta{Nome: p.Nome, ProcessamentoTravado: !p.ProcessamentoAutorizado, Situacao: legivel(p.Status),
		Arquivada: p.ArquivadoEm.Valid, Advogado: p.AdvogadoNome, Estagiario: p.EstagiarioNome,
		ClienteDesde: dia(p.CriadoEm.Time), Link: linkDaPasta + l.cliente.String()}
	if l.h.Pasta.Arquivada {
		marcarArquivada(l.h.Pasta)
		l.h.Aviso = strings.TrimSpace(l.h.Aviso + avisoArquivada)
	}
	return nil
}

// marcarArquivada põe o arquivamento na situação e em quem cuidava: só no campo à parte, a resposta dava o advogado como o de hoje (spec 117).
func marcarArquivada(p *Pasta) {
	p.Situacao = strings.TrimSuffix("arquivada; antes, "+p.Situacao, "; antes, ")
	for _, quem := range []*string{&p.Advogado, &p.Estagiario} {
		if *quem != "" && !strings.HasSuffix(*quem, saiuDoEscritorio) { // de quem saiu já se sabe que não é o de hoje
			*quem += ateArquivar
		}
	}
}
