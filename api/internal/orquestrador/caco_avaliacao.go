package orquestrador

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/orquestrador/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// motivoMaxAvaliacao é o teto do "o que errou?" (o CHECK do banco é o mesmo).
const motivoMaxAvaliacao = 300

// CacoAvaliacao é o schema CacoAvaliacao do contrato.
type CacoAvaliacao struct {
	MensagemID    string `json:"mensagemId"`
	Nota          int16  `json:"nota"`
	Motivo        string `json:"motivo,omitempty"`
	RespostaCerta string `json:"respostaCerta,omitempty"`
}

// respostaCertaMax é o teto da resposta certa que a pessoa manda no 👎.
const respostaCertaMax = 2000

// Avaliacao guarda o 👍/👎 das respostas do Caco e o que ele aprende com cada um.
type Avaliacao struct {
	pool *pgxpool.Pool
	// leva à base a resposta certa, na transação da avaliação, ou retira a anterior (spec 112); o que ela devolve é o recado
	// a quem já tinha sugerido o mesmo, que só sai depois do commit
	ensinar func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (contar func(), err error)
}

// NovaAvaliacao recebe do cmd/nm o pool e a base de conhecimento; função nil fica desligada.
func NovaAvaliacao(pool *pgxpool.Pool,
	ensinar func(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, g conhecimento.Sugestao) (contar func(), err error)) *Avaliacao {
	return &Avaliacao{pool: pool, ensinar: ensinar}
}

// AvaliarResposta grava o 👍/👎 da pessoa numa resposta do Caco e o aprendizado que entra no prompt dele:
// 👎 com motivo ou resposta certa vira memória "correcao"; 👍 vira "acerto" só se a resposta usou ferramenta. Reavaliar troca a anterior.
// Da direção (admin) com resposta certa, a correção é do escritório: memória sem dono e par na FAQ "Correções do Caco";
// menos a que veio de tarefa de espaço privado, que fica só com quem corrigiu. A avaliação de resposta sobre um cliente é
// memória do cliente, de quem quer que seja, e não vai para a FAQ (spec 108). A de quem não é da direção vira proposta (112).
// Nota, memória e base entram na mesma transação: falhou uma, nada fica.
func (a *Avaliacao) AvaliarResposta(ctx context.Context, quem sessao.Identidade, mensagem pgtype.UUID, nota int16, motivo, certa string) (CacoAvaliacao, error) {
	var dono donoDaAvaliacao
	var contar func()
	err := pgx.BeginFunc(ctx, a.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		m, err := q.MensagemDoCacoParaAvaliar(ctx, db.MensagemDoCacoParaAvaliarParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, ID: mensagem})
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNaoEncontrada
		}
		if err != nil {
			return fmt.Errorf("resposta do Caco para avaliar: %w", err)
		}
		if dono, err = donoDaCorrecao(ctx, tx, quem, mensagem, m, motivo, certa); err != nil {
			return err
		}
		sugestao, err := sugestaoDe(ctx, tx, quem, mensagem, m, dono, motivo, certa)
		if err != nil {
			return err
		}
		if _, err := q.GravarCacoAvaliacao(ctx, db.GravarCacoAvaliacaoParams{TenantID: quem.TenantID, MensagemID: mensagem,
			UsuarioID: quem.UsuarioID, Nota: nota, Motivo: pgtype.Text{String: motivo, Valid: motivo != ""}}); err != nil {
			return fmt.Errorf("gravar avaliação do Caco: %w", err)
		}
		if err := q.EsquecerMemoriasDaAvaliacao(ctx, db.EsquecerMemoriasDaAvaliacaoParams{TenantID: quem.TenantID,
			UsuarioID: quem.UsuarioID, MensagemID: mensagem}); err != nil {
			return fmt.Errorf("trocar aprendizado da avaliação: %w", err)
		}
		tipo, texto := aprendizado(nota, motivo, certa, m.Pergunta, m.Texto, m.UsouFerramenta)
		if err := lembrarAvaliacao(ctx, q, quem.TenantID, mensagem, dono, tipo, texto); err != nil || a.ensinar == nil {
			return err
		}
		if contar, err = a.ensinar(ctx, tx, quem, sugestao); err != nil {
			return fmt.Errorf("levar a avaliação à base: %w", err)
		}
		return nil
	})
	if err != nil {
		return CacoAvaliacao{}, err
	}
	if contar != nil {
		contar()
	}
	slog.InfoContext(ctx, "caco.avaliado", "tenant_id", quem.TenantID.String(), "nota", nota, "com_motivo", motivo != "",
		"do_escritorio", !dono.usuario.Valid && !dono.cliente.Valid)
	return CacoAvaliacao{MensagemID: mensagem.String(), Nota: nota, Motivo: motivo, RespostaCerta: certa}, nil
}

// donoDaAvaliacao é de quem é a memória da avaliação; nenhum dos dois = do escritório.
type donoDaAvaliacao struct{ usuario, cliente pgtype.UUID }

// donoDaCorrecao diz de quem é o que se aprende: do cliente de que a pergunta ou a correção fala; sem cliente, do escritório
// quando é resposta certa da direção; no resto, e no que pode ter vindo de tarefa privada, da pessoa.
func donoDaCorrecao(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, mensagem pgtype.UUID, m db.MensagemDoCacoParaAvaliarRow, motivo, certa string) (donoDaAvaliacao, error) {
	pessoa := donoDaAvaliacao{usuario: quem.UsuarioID}
	cliente, citou, err := clienteDe(ctx, tx, quem.TenantID, m.ClienteID, m.Pergunta+"\n"+motivo+"\n"+certa)
	if err != nil {
		return pessoa, err
	}
	if !cliente.Valid && (citou || certa == "" || !quem.Papel.Alcanca(sessao.Admin)) {
		return pessoa, nil
	}
	privada, err := origemPrivada(ctx, tx, quem.TenantID, m.ConversaID, mensagem, m.Pergunta, m.Texto, motivo, certa)
	if privada || err != nil {
		return pessoa, err
	}
	return donoDaAvaliacao{cliente: cliente}, nil
}

// lembrarAvaliacao grava a memória da avaliação para o dono dela.
func lembrarAvaliacao(ctx context.Context, q *db.Queries, tenant, mensagem pgtype.UUID, dono donoDaAvaliacao, tipo, texto string) error {
	if tipo == "" {
		return nil
	}
	if _, err := q.InserirCacoMemoria(ctx, db.InserirCacoMemoriaParams{TenantID: tenant, UsuarioID: dono.usuario, ClienteID: dono.cliente,
		Tipo: tipo, Texto: texto, OrigemMensagemID: mensagem}); err != nil {
		return fmt.Errorf("gravar aprendizado da avaliação: %w", err)
	}
	return nil
}

// aprendizado monta a memória da avaliação; tipo vazio = nada a lembrar. Cabe nos 500 caracteres da memória.
func aprendizado(nota int16, motivo, certa, pergunta, resposta string, usouFerramenta bool) (tipo, texto string) {
	switch {
	case nota < 0 && certa != "":
		return "correcao", cortar(fmt.Sprintf("Errei ao responder %q (eu disse: %q). %sResposta certa: %s",
			cortar(pergunta, 80), cortar(resposta, 60), motivoDito(motivo), certa), textoMaxMemoria-1)
	case nota < 0 && motivo != "":
		return "correcao", cortar(fmt.Sprintf("Errei ao responder %q (eu disse: %q). O que errou: %s. Não repetir.",
			cortar(pergunta, 80), cortar(resposta, 80), motivo), textoMaxMemoria-1)
	case nota > 0 && usouFerramenta:
		return "acerto", fmt.Sprintf("Acertei ao responder %q consultando o sistema; repetir o caminho.", cortar(pergunta, 300))
	}
	return "", ""
}

func cortar(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

func motivoDito(motivo string) string {
	if motivo == "" {
		return ""
	}
	return "O que errou: " + cortar(motivo, 100) + ". "
}
