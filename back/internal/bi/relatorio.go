package bi

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/funil"
)

// Relatorio tem os campos do RelatorioSemanal do NM ONE em camelCase. Bloco de módulo ainda não migrado vai null,
// nunca zero (spec 039, cenário "módulo ainda não migrado").
type Relatorio struct {
	Inicio string `json:"inicio"`
	Fim    string `json:"fim"`
	// RespostasConfiaveisDesde é sempre null: o NM 2.0 registra as respostas desde o primeiro dia (item 4).
	RespostasConfiaveisDesde *string       `json:"respostasConfiaveisDesde"`
	Movimento                Movimento     `json:"movimento"`
	Funil                    *funil.Resumo `json:"funil"`
	Fatos                    []FatoContado `json:"fatos"`
	FatosTotal               int64         `json:"fatosTotal"`
	Atencao                  Atencao       `json:"atencao"`
}

// Movimento é o do WhatsApp e do Instagram, cada número com a semana anterior (item 3).
type Movimento struct {
	ContatosNovos      int64 `json:"contatosNovos"`
	ContatosNovosAntes int64 `json:"contatosNovosAntes"`
	Recebidas          int64 `json:"recebidas"`
	RecebidasAntes     int64 `json:"recebidasAntes"`
	Enviadas           int64 `json:"enviadas"`
	EnviadasAntes      int64 `json:"enviadasAntes"`
	ConversasAtivas    int64 `json:"conversasAtivas"`
}

// Atencao é o "Precisa de alguém" (item 7).
type Atencao struct {
	SemResposta       []Contato `json:"semResposta"`
	Reclamaram        []Contato `json:"reclamaram"`
	PagamentoAtrasado []Contato `json:"pagamentoAtrasado"`
	DuvidaAberta      []Contato `json:"duvidaAberta"`
}

// Contato é quem precisa de alguém; a conversa leva a tela à caixa (item 23).
type Contato struct {
	ContatoID  string    `json:"contatoId"`
	ConversaID string    `json:"conversaId"`
	Nome       string    `json:"nome"`
	Quando     time.Time `json:"quando"`
}

// RelatorioDaSemana conta a semana e a anterior; nenhuma IA entra aqui (item 8).
func (m *Modulo) RelatorioDaSemana(ctx context.Context, tenant pgtype.UUID, s Semana) (Relatorio, error) {
	mov, err := m.movimento(ctx, tenant, s)
	if err != nil {
		return Relatorio{}, err
	}
	pendentes, err := conversa.SemRespostaNoPeriodo(ctx, m.pool, tenant, s.Inicio, s.Fim())
	if err != nil {
		return Relatorio{}, err
	}
	semResposta := make([]Contato, 0, len(pendentes))
	for _, p := range pendentes {
		semResposta = append(semResposta, Contato{
			ContatoID: p.ContatoID.String(), ConversaID: p.ConversaID.String(), Nome: p.Nome, Quando: p.Quando,
		})
	}
	rel := Relatorio{
		Inicio: s.Data(), Fim: s.Fim().AddDate(0, 0, -1).Format(time.DateOnly),
		Movimento: mov, Atencao: Atencao{SemResposta: semResposta},
	}
	resumo, err := funil.ResumoDaSemana(ctx, m.pool, tenant, s.Inicio, s.Fim())
	if err != nil {
		return Relatorio{}, err
	}
	rel.Funil = &resumo
	if err := m.preencherFatos(ctx, tenant, s, &rel); err != nil {
		return Relatorio{}, err
	}
	return rel, nil
}

func (m *Modulo) movimento(ctx context.Context, tenant pgtype.UUID, s Semana) (Movimento, error) {
	ant := s.Anterior()
	novos, err := contato.ContarNovos(ctx, m.pool, tenant, s.Inicio, s.Fim())
	if err != nil {
		return Movimento{}, err
	}
	novosAntes, err := contato.ContarNovos(ctx, m.pool, tenant, ant.Inicio, ant.Fim())
	if err != nil {
		return Movimento{}, err
	}
	agora, err := conversa.MovimentoDoPeriodo(ctx, m.pool, tenant, s.Inicio, s.Fim())
	if err != nil {
		return Movimento{}, err
	}
	antes, err := conversa.MovimentoDoPeriodo(ctx, m.pool, tenant, ant.Inicio, ant.Fim())
	if err != nil {
		return Movimento{}, err
	}
	return Movimento{
		ContatosNovos: novos, ContatosNovosAntes: novosAntes,
		Recebidas: agora.Recebidas, RecebidasAntes: antes.Recebidas,
		Enviadas: agora.Enviadas, EnviadasAntes: antes.Enviadas, ConversasAtivas: agora.Conversas,
	}, nil
}
