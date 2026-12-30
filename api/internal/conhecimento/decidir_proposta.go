package conhecimento

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/chat"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

var (
	errJaDecidida     = errors.New("conhecimento: proposta já decidida")
	errSubstituidoFoi = errors.New("conhecimento: o ensinamento a substituir não vale mais")
	errCitaCaso       = errors.New("conhecimento: o texto cita cliente, processo ou tarefa restrita")
)

// Decisao é a aprovação da direção: texto vazio fica o da proposta; Substitui é a pergunta já ensinada sobre o mesmo
// assunto, que quem aprova confirmou; com seValer, a que já saiu do ar não impede a nova.
type Decisao struct {
	Pergunta, Resposta, Substitui string
	ValeAte                       pgtype.Date
	seValer                       bool
}

// AprovarProposta põe o ensinamento no ar, como oficial, no lugar do que já havia para a mesma pergunta e do que a direção
// disse que é o mesmo assunto; renova também o vencido. Quem sugeriu recebe o recado do Caco.
func (s *Servico) AprovarProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, d Decisao) error {
	antes, err := lerProposta(ctx, s.pool, quem.TenantID, id)
	if err != nil {
		return err
	}
	d.Pergunta, d.Resposta = limparPar(cmp.Or(strings.TrimSpace(d.Pergunta), antes.Pergunta), cmp.Or(strings.TrimSpace(d.Resposta), respostaAtual(antes)))
	if cita, err := s.CitaCaso(ctx, quem.TenantID, d.Pergunta, d.Resposta); err != nil {
		return err
	} else if cita {
		return errCitaCaso
	}
	err = mudarCorrecoes(ctx, s, quem.TenantID, quem.UsuarioID, func(tx pgx.Tx) ([]string, error) { return aprovarNa(ctx, tx, quem, id, d) })
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "conhecimento.proposta_aprovada", "tenant_id", quem.TenantID.String(), "proposta_id", id.String())
	if antes.Estado == propostaAberta {
		texto := fraseDeAprovada(d.Pergunta)
		if d.Resposta != antes.RespostaSugerida {
			texto += " Ficou assim: " + cortarRunas(d.Resposta, 2000)
		}
		contarAQuemSugeriu(ctx, s, quem, antes, texto)
	}
	return nil
}

func fraseDeAprovada(pergunta string) string {
	return fmt.Sprintf("A direção aprovou o que você ensinou sobre %q. Agora vale para todo o escritório.", cortarRunas(pergunta, 200))
}

// aprovarNa troca o que valia e aprova; devolve as perguntas que saem do ar.
func aprovarNa(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, id pgtype.UUID, d Decisao) ([]string, error) {
	q, chaves := db.New(tx), []string{chaveDoTexto(d.Pergunta)}
	if d.Substitui != "" {
		chaves = append(chaves, chaveDoTexto(d.Substitui))
	}
	trocadas, err := q.SubstituirEnsinamentos(ctx, db.SubstituirEnsinamentosParams{TenantID: quem.TenantID, Chaves: chaves, Por: id})
	if err != nil {
		return nil, fmt.Errorf("substituir ensinamento: %w", err)
	}
	if d.Substitui != "" && !d.seValer && !slices.ContainsFunc(trocadas, func(t db.SubstituirEnsinamentosRow) bool { return t.PerguntaChave == chaves[1] }) {
		return nil, errSubstituidoFoi
	}
	n, err := q.AprovarProposta(ctx, db.AprovarPropostaParams{TenantID: quem.TenantID, ID: id, Pergunta: d.Pergunta,
		PerguntaChave: chaves[0], Resposta: d.Resposta, ValeAte: d.ValeAte, Por: quem.UsuarioID})
	if err != nil {
		return nil, fmt.Errorf("aprovar proposta: %w", err)
	}
	if n == 0 {
		return nil, errJaDecidida
	}
	tiradas := make([]string, 0, len(trocadas))
	for _, t := range trocadas { // no máximo duas: a mesma pergunta e a do mesmo assunto
		tiradas = append(tiradas, t.Pergunta)
		if err := aviso.Resolver(ctx, tx, quem.TenantID, aviso.ConhecimentoVencido, t.ID); err != nil {
			return nil, err
		}
	}
	return tiradas, aviso.Resolver(ctx, tx, quem.TenantID, aviso.ConhecimentoVencido, id)
}

// RecusarProposta tira da fila com o motivo, que quem sugeriu recebe; no vencido, a direção diz que não renova.
func (s *Servico) RecusarProposta(ctx context.Context, quem sessao.Identidade, id pgtype.UUID, motivo string) error {
	antes, err := lerProposta(ctx, s.pool, quem.TenantID, id)
	if err != nil {
		return err
	}
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		n, err := db.New(tx).RecusarProposta(ctx, db.RecusarPropostaParams{TenantID: quem.TenantID, ID: id, Motivo: motivo, Por: quem.UsuarioID})
		if err != nil {
			return fmt.Errorf("recusar proposta: %w", err)
		}
		if n == 0 {
			return errJaDecidida
		}
		if err := aviso.Resolver(ctx, tx, quem.TenantID, aviso.ConhecimentoVencido, id); err != nil {
			return err
		}
		return esquecerAsQueSairam(ctx, tx, s, quem.TenantID)
	})
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "conhecimento.proposta_recusada", "tenant_id", quem.TenantID.String(), "proposta_id", id.String())
	if antes.Estado == propostaAberta {
		contarAQuemSugeriu(ctx, s, quem, antes, fmt.Sprintf("A direção não aprovou o que você sugeriu sobre %q. Motivo: %s",
			cortarRunas(antes.Pergunta, 200), motivo))
	}
	return nil
}

// contarAQuemSugeriu manda o resultado na conversa de cada autor com o Caco.
func contarAQuemSugeriu(ctx context.Context, s *Servico, quem sessao.Identidade, p db.ConhecimentosProposto, texto string) {
	mandarRecado(context.WithoutCancel(ctx), s, quem, p.ID, autoresDe(p), texto)
}

// contarADirecao diz a cada pessoa da direção que há proposta para decidir (spec 113, item 14): só a pergunta, que já passou
// pelo CitaCaso.
func contarADirecao(ctx context.Context, s *Servico, quem sessao.Identidade, proposta pgtype.UUID, pergunta string) {
	ctx = context.WithoutCancel(ctx)
	admins, err := db.New(s.pool).AdminsAtivos(ctx, quem.TenantID)
	if err != nil {
		slog.ErrorContext(ctx, "conhecimento.recado_da_proposta", "tenant_id", quem.TenantID.String(), "proposta_id", proposta.String(), "erro", err)
		return
	}
	mandarRecado(ctx, s, quem, proposta, admins, fmt.Sprintf("Sugeriram uma resposta nova para %q. Aprove, ajuste ou recuse em Conhecimento.",
		cortarRunas(pergunta, 200)))
}

// contarParecidas avisa quem corrigiu, que é da direção, que a correção entrou e outra regra do assunto segue valendo: sem certeza de
// qual delas a resposta usou, quem troca é a pessoa (spec 116, item 28).
func contarParecidas(ctx context.Context, s *Servico, quem sessao.Identidade, proposta pgtype.UUID, pergunta string) {
	ctx = context.WithoutCancel(ctx)
	_, parecidas, err := s.Ensinados(ctx, quem.TenantID, pergunta, "")
	if err != nil {
		slog.WarnContext(ctx, "conhecimento.parecidas_da_correcao", "tenant_id", quem.TenantID.String(), "proposta_id", proposta.String(), "erro", err)
	}
	if len(parecidas) == 0 {
		return
	}
	var b strings.Builder
	fmt.Fprintf(&b, "A resposta certa para %q já vale, mas continua valendo também o que aprendi antes e parece o mesmo assunto:", cortarRunas(pergunta, 200))
	for _, p := range parecidas {
		fmt.Fprintf(&b, "\n- %s %s", cortarRunas(p.Pergunta, 200), cortarRunas(p.Conteudo, 200))
	}
	fmt.Fprintf(&b, "\nSe a regra mudou, tire a antiga em Conhecimento, na fonte %q.", FonteCorrecoes)
	mandarRecado(ctx, s, sessao.Identidade{TenantID: quem.TenantID}, proposta, []pgtype.UUID{quem.UsuarioID}, b.String())
}

// saiuDe diz de que ensinamento a resposta corrigida saiu, só sem dúvida: ela cita a FAQ, traz inteira a resposta de um e nem metade
// da de outro. Palavra curta sem número não conta, e uma palavra sozinha não prova.
func saiuDe(disse string, vigentes []db.EnsinamentosVigentesRow) (pergunta string) {
	const numeros = "0123456789"
	texto := " " + semPontuacao(disse) + " "
	if !strings.Contains(texto, " "+semPontuacao(FonteCorrecoes)+" ") {
		return ""
	}
	for _, v := range vigentes {
		palavras := slices.DeleteFunc(strings.Fields(semPontuacao(v.Resposta)), func(p string) bool { return len(p) < 4 && !strings.ContainsAny(p, numeros) })
		ditas := 0
		for _, p := range palavras {
			if strings.Contains(texto, " "+p+" ") {
				ditas++
			}
		}
		switch {
		case ditas == 0 || 2*ditas < len(palavras):
			continue
		case pergunta != "", ditas < len(palavras), len(palavras) == 1 && !strings.ContainsAny(palavras[0], numeros):
			return ""
		}
		pergunta = v.Pergunta
	}
	return pergunta
}

// mandarRecado escreve na conversa de cada pessoa com o Caco, menos na de quem agiu; o que se conta já está gravado, então a
// falha só vai ao log.
func mandarRecado(ctx context.Context, s *Servico, quem sessao.Identidade, proposta pgtype.UUID, para []pgtype.UUID, texto string) {
	for _, pessoa := range para {
		if pessoa == quem.UsuarioID {
			continue
		}
		if err := chat.AvisarComoCaco(ctx, s.pool, s.nomes, sessao.Identidade{TenantID: quem.TenantID, UsuarioID: pessoa}, texto, pgtype.UUID{}); err != nil {
			slog.ErrorContext(ctx, "conhecimento.recado_da_proposta", "tenant_id", quem.TenantID.String(), "proposta_id", proposta.String(), "erro", err)
		}
	}
}

// VencerEnsinamentos tira do ar o que passou da data, em todos os escritórios, e avisa a direção uma vez por item.
func (s *Servico) VencerEnsinamentos(ctx context.Context) error {
	tenants, err := db.New(s.pool).TenantsComVencidos(ctx)
	if err != nil {
		return fmt.Errorf("ensinamentos vencidos: %w", err)
	}
	var falhas []error
	for _, tenant := range tenants {
		falhas = append(falhas, mudarCorrecoes(ctx, s, tenant, pgtype.UUID{}, func(tx pgx.Tx) ([]string, error) { return vencerNa(ctx, tx, tenant) }))
	}
	return errors.Join(falhas...)
}

func vencerNa(ctx context.Context, tx pgx.Tx, tenant pgtype.UUID) ([]string, error) {
	vencidos, err := db.New(tx).VencerEnsinamentos(ctx, tenant)
	if err != nil {
		return nil, fmt.Errorf("vencer ensinamentos: %w", err)
	}
	perguntas := make([]string, 0, len(vencidos))
	for _, v := range vencidos {
		perguntas = append(perguntas, v.Pergunta)
		if err := aviso.Abrir(ctx, tx, aviso.Novo{TenantID: tenant, Tipo: aviso.ConhecimentoVencido, Gravidade: aviso.Atencao,
			Titulo: "Venceu algo que o Caco aprendeu", Corpo: "O Caco parou de responder com isto: " + cortarRunas(v.Pergunta, 200) + ". Renove ou troque em Conhecimento.",
			RefTipo: "conhecimento_proposto", RefID: v.ID}); err != nil {
			return nil, err
		}
	}
	return perguntas, nil
}
