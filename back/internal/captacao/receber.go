package captacao

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/back/internal/captacao/internal/db"
	"github.com/Crud-Make/nm2/back/internal/contato"
	"github.com/Crud-Make/nm2/back/internal/conversa"
	"github.com/Crud-Make/nm2/back/internal/funil"
)

// Motivos que o lead leva à "Precisa de você" (spec 011, itens 5 e 8).
const (
	MotivoSemTelefone      = "Lead sem telefone"
	MotivoSemConsentimento = "Lead sem consentimento para WhatsApp"
	MotivoFalhaNoEnvio     = "Não foi possível mandar a primeira mensagem"
)

// prazoEnvio limita a chamada externa da primeira mensagem.
const prazoEnvio = 20 * time.Second

// Resultado é o que o lead recebe de volta; Repetido devolve o id do lead original.
type Resultado struct {
	ID       pgtype.UUID
	Repetido bool
}

// recebido junta a fonte achada pelo token com o lead lido.
type recebido struct {
	fonte db.FontePorTokenRow
	lead  Lead
	fone  string
}

// registrarRecusa grava no histórico da fonte o envio que não virou lead, com o motivo.
func (m *Modulo) registrarRecusa(ctx context.Context, f db.FontePorTokenRow, motivo string) error {
	_, err := db.New(m.pool).InserirChegada(ctx, db.InserirChegadaParams{
		TenantID: f.TenantID, FonteID: f.ID, Resultado: "recusado",
		Motivo: pgtype.Text{String: motivo, Valid: true}, Campos: []byte("{}"),
	})
	if err != nil {
		return fmt.Errorf("registrar recusa: %w", err)
	}
	return nil
}

// Receber transforma o lead em contato e conversa na mesma transação; a primeira mensagem sai depois do commit.
func (m *Modulo) Receber(ctx context.Context, f db.FontePorTokenRow, l Lead) (Resultado, error) {
	r := recebido{fonte: f, lead: l, fone: normalizarTelefone(l.Telefone)}
	res, conversaID, err := m.gravar(ctx, r)
	if err != nil || res.Repetido {
		return res, err
	}
	if r.fone != "" && l.Consentimento && f.IaChama && f.TemplateID.Valid {
		m.chamar(ctx, r, conversaID, res.ID)
	}
	return res, nil
}

func (m *Modulo) gravar(ctx context.Context, r recebido) (Resultado, pgtype.UUID, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return Resultado{}, pgtype.UUID{}, fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }() // depois do commit é no-op
	q := db.New(tx)
	if res, achou, err := m.repetido(ctx, q, r); err != nil || achou {
		return res, pgtype.UUID{}, commitar(ctx, tx, err)
	}
	contatoID, conversaID, err := m.abrirConversa(ctx, tx, r)
	if err != nil {
		return Resultado{}, pgtype.UUID{}, err
	}
	campos, _ := json.Marshal(r.lead.Extras) // mapa de string não falha
	id, err := q.InserirChegada(ctx, db.InserirChegadaParams{
		TenantID: r.fonte.TenantID, FonteID: r.fonte.ID, Resultado: "criado", IDExterno: texto(r.lead.IDExterno),
		Telefone: texto(r.fone), ContatoID: contatoID, Campos: campos,
	})
	if errors.Is(err, pgx.ErrNoRows) { // corrida: outro envio igual gravou primeiro
		_ = tx.Rollback(ctx)
		return m.repetidoDepois(ctx, r)
	}
	if err != nil {
		return Resultado{}, pgtype.UUID{}, fmt.Errorf("gravar chegada: %w", err)
	}
	return Resultado{ID: id}, conversaID, commitar(ctx, tx, emitirLead(ctx, tx, r, id, contatoID, conversaID))
}

func commitar(ctx context.Context, tx pgx.Tx, err error) error {
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("confirmar transação: %w", err)
	}
	return nil
}

// repetidoDepois grava o repetido de uma corrida em transação nova.
func (m *Modulo) repetidoDepois(ctx context.Context, r recebido) (Resultado, pgtype.UUID, error) {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return Resultado{}, pgtype.UUID{}, fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	res, achou, err := m.repetido(ctx, db.New(tx), r)
	if err == nil && !achou {
		err = errors.New("lead repetido sem original")
	}
	return res, pgtype.UUID{}, commitar(ctx, tx, err)
}

// repetido acha o lead original (mesmo id externo, ou mesmo telefone em 10 min) e registra o envio repetido.
func (m *Modulo) repetido(ctx context.Context, q *db.Queries, r recebido) (Resultado, bool, error) {
	o, err := q.AcharChegadaRepetida(ctx, db.AcharChegadaRepetidaParams{
		TenantID: r.fonte.TenantID, FonteID: r.fonte.ID, IDExterno: texto(r.lead.IDExterno), Telefone: texto(r.fone),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Resultado{}, false, nil
	}
	if err != nil {
		return Resultado{}, false, fmt.Errorf("procurar repetido: %w", err)
	}
	_, err = q.InserirChegada(ctx, db.InserirChegadaParams{
		TenantID: r.fonte.TenantID, FonteID: r.fonte.ID, Resultado: "repetido", IDExterno: texto(r.lead.IDExterno),
		Telefone: texto(r.fone), ContatoID: o.ContatoID, Campos: []byte("{}"),
	})
	if err != nil {
		return Resultado{}, false, fmt.Errorf("gravar repetido: %w", err)
	}
	return Resultado{ID: o.ID, Repetido: true}, true, nil
}

// abrirConversa cria ou acha o contato e a conversa; sem telefone o canal é "lead" e a conversa pede um humano.
func (m *Modulo) abrirConversa(ctx context.Context, tx pgx.Tx, r recebido) (contatoID, conversaID pgtype.UUID, err error) {
	canal, idExterno, motivo := "whatsapp", r.fone, ""
	switch {
	case r.fone == "":
		canal, motivo = "lead", MotivoSemTelefone
		if idExterno, err = idDoLeadSemTelefone(r.lead); err != nil {
			return pgtype.UUID{}, pgtype.UUID{}, err
		}
	case !r.lead.Consentimento:
		motivo = MotivoSemConsentimento
	}
	nome := primeiroPreenchido(r.lead.Nome, r.lead.Email, r.fone, r.fonte.Nome)
	contatoID, err = contato.Garantir(ctx, tx, contato.Dados{TenantID: r.fonte.TenantID, Canal: canal, IDExterno: idExterno, Nome: nome})
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	previa := primeiroPreenchido(r.lead.Mensagem, "Lead de "+r.fonte.Nome)
	conversaID, err = conversa.IniciarLead(ctx, tx, r.fonte.TenantID, contatoID, canal, previa, motivo, r.fonte.Nome)
	if err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	// Quem pediu contato pela captação já é lead, sem passar pela fila de triagem (spec 036, item 19).
	if err = funil.EntrarComoLead(ctx, tx, r.fonte.TenantID, contatoID); err != nil {
		return pgtype.UUID{}, pgtype.UUID{}, err
	}
	err = conversa.CriarNotaDoSistema(ctx, tx, r.fonte.TenantID, conversaID, "Captação: "+r.fonte.Nome, notaDoLead(r.lead, r.fone))
	return contatoID, conversaID, err
}

func idDoLeadSemTelefone(l Lead) (string, error) {
	if l.Email != "" {
		return "email:" + strings.ToLower(l.Email), nil
	}
	s, err := novoSegredoAleatorio()
	if err != nil {
		return "", err
	}
	return "lead:" + s[:16], nil
}

// chamar manda a primeira mensagem fora da transação; se falhar, o lead fica com um humano e o motivo diz por quê.
func (m *Modulo) chamar(ctx context.Context, r recebido, conversaID, chegadaID pgtype.UUID) {
	ctx, cancelar := context.WithTimeout(context.WithoutCancel(ctx), prazoEnvio)
	defer cancelar()
	vars := map[string]string{"1": r.lead.Nome, "nome": r.lead.Nome, "telefone": r.fone, "email": r.lead.Email, "mensagem": r.lead.Mensagem}
	// A chegada é a chave de idempotência: o mesmo lead nunca recebe o template duas vezes.
	err := m.enviador.EnviarPrimeiraMensagem(ctx, r.fonte.TenantID, conversaID, r.fonte.TemplateID, chegadaID, vars)
	if err == nil {
		return
	}
	slog.ErrorContext(ctx, "captacao.primeira_mensagem.falhou.v1", "tenant_id", r.fonte.TenantID.String(), "conversa_id", conversaID.String(), "erro", err)
	motivo := MotivoFalhaNoEnvio
	if e, ok := errors.AsType[*conversa.ErrPrimeiraMensagem](err); ok {
		motivo = e.Motivo
	}
	if err := m.passarAoHumano(ctx, r, motivo); err != nil {
		slog.ErrorContext(ctx, "captacao: passar ao humano", "erro", err)
	}
}

func (m *Modulo) passarAoHumano(ctx context.Context, r recebido, motivo string) error {
	tx, err := m.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("abrir transação: %w", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	id, err := contato.Garantir(ctx, tx, contato.Dados{TenantID: r.fonte.TenantID, Canal: "whatsapp", IDExterno: r.fone})
	if err != nil {
		return err
	}
	if _, err := conversa.IniciarLead(ctx, tx, r.fonte.TenantID, id, "whatsapp", "", motivo, r.fonte.Nome); err != nil {
		return err
	}
	return commitar(ctx, tx, nil)
}

func texto(s string) pgtype.Text { return pgtype.Text{String: s, Valid: s != ""} }

func primeiroPreenchido(valores ...string) string {
	for _, v := range valores {
		if v != "" {
			return v
		}
	}
	return ""
}
