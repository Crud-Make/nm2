package conhecimento

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// errHashCanal: o SHA-256 enviado não é o do texto; nada é gravado (spec 099, item 4).
var errHashCanal = errors.New("conhecimento: sha256 não bate com o texto")

// EnvioCanal é o corpo EnvioBaseCanal do contrato, já validado no handler.
type EnvioCanal struct {
	Chave, Nome, Texto, Sha256 string
	RestritaDirecao            bool
	Areas                      []string
}

// EnviarBaseCanal grava a base como material interno, sem cliente nem processo (spec 099, itens 2 e 3): nova, cria
// a fonte; com o mesmo hash, só o acesso muda; com outro, vira nova versão da mesma fonte. O job entra na mesma transação,
// e a trava por chave da base impede dois envios simultâneos de criarem duas fontes.
func (s *Servico) EnviarBaseCanal(ctx context.Context, quem sessao.Identidade, token pgtype.UUID, e EnvioCanal) (BaseCanal, bool, error) {
	if hashDe([]byte(e.Texto)) != e.Sha256 {
		return BaseCanal{}, false, errHashCanal
	}
	alterada := true
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if err := q.TravarBaseCanal(ctx, db.TravarBaseCanalParams{TenantID: quem.TenantID, Chave: e.Chave}); err != nil {
			return fmt.Errorf("travar base do canal: %w", err)
		}
		atual, err := q.LerBaseCanal(ctx, db.LerBaseCanalParams{TenantID: quem.TenantID, Chave: e.Chave})
		existe := err == nil && atual.Estado != estadoArquivada
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("ler base do canal: %w", err)
		}
		if existe && atual.HashConteudo == e.Sha256 { // mesmo texto: só o acesso pode mudar, e vale na hora
			alterada, err = marcarAcessoCanal(ctx, q, quem.TenantID, atual.FonteID, e)
			return err
		}
		fonte := atual.FonteID
		if existe {
			err = s.versaoCanal(ctx, tx, quem.TenantID, fonte, e)
		} else {
			fonte, err = s.fonteCanal(ctx, tx, quem, atual.FonteID, e)
		}
		if err != nil {
			return err
		}
		return gravarBaseCanal(ctx, q, quem.TenantID, fonte, token, e)
	})
	if err != nil {
		return BaseCanal{}, false, err
	}
	b, err := s.lerBaseCanal(ctx, quem.TenantID, e.Chave)
	return b, alterada, err
}

// fonteCanal cria a fonte interna (interno = true, sem cliente) e põe a indexação, como o criar. A base que volta depois
// de arquivada nasce com as marcas de acesso da anterior, como a versão nova do Drive (EnviarVersao).
func (s *Servico) fonteCanal(ctx context.Context, tx pgx.Tx, quem sessao.Identidade, anterior pgtype.UUID, e EnvioCanal) (pgtype.UUID, error) {
	f, err := criarFonte(ctx, tx, db.CriarFonteParams{
		TenantID: quem.TenantID, Nome: e.Nome, Tipo: tipoDocumento, Texto: e.Texto, HashConteudo: e.Sha256,
		CriadaPor: quem.UsuarioID, Interno: true, RestritaDirecao: e.RestritaDirecao,
	})
	if err != nil {
		return f.ID, err
	}
	if err := herdarMarcas(ctx, tx, &f, anterior); err != nil {
		return f.ID, err
	}
	return f.ID, s.enfileirar(ctx, tx, quem.TenantID, f.ID)
}

// versaoCanal troca nome e texto da mesma fonte e reindexa, como o Editar; o job abre a versão nova.
func (s *Servico) versaoCanal(ctx context.Context, tx pgx.Tx, tenant, fonte pgtype.UUID, e EnvioCanal) error {
	_, err := db.New(tx).EditarFonte(ctx, db.EditarFonteParams{TenantID: tenant, ID: fonte, Nome: opcional(&e.Nome),
		Texto: opcional(&e.Texto), HashConteudo: opcional(&e.Sha256)})
	if violouUnico(err) {
		return errNomeRepetido
	}
	if err != nil {
		return fmt.Errorf("nova versão da base do canal: %w", err)
	}
	return s.enfileirar(ctx, tx, tenant, fonte)
}

// marcarAcessoCanal aperta o acesso com a restrição e as áreas do envio; false é nada a apertar.
func marcarAcessoCanal(ctx context.Context, q *db.Queries, tenant, fonte pgtype.UUID, e EnvioCanal) (bool, error) {
	areas := e.Areas
	if areas == nil {
		areas = []string{}
	}
	n, err := q.MarcarAcessoFonteCanal(ctx, db.MarcarAcessoFonteCanalParams{TenantID: tenant, ID: fonte,
		Restrita: e.RestritaDirecao, Areas: areas})
	if err != nil {
		return false, fmt.Errorf("marcar acesso da base do canal: %w", err)
	}
	return n > 0, nil
}

// gravarBaseCanal marca o acesso pedido e grava a base num upsert (decisão 003).
func gravarBaseCanal(ctx context.Context, q *db.Queries, tenant, fonte, token pgtype.UUID, e EnvioCanal) error {
	if _, err := marcarAcessoCanal(ctx, q, tenant, fonte, e); err != nil {
		return err
	}
	if err := q.GravarBaseCanal(ctx, db.GravarBaseCanalParams{TenantID: tenant, Chave: e.Chave, FonteID: fonte,
		HashConteudo: e.Sha256, TokenID: token}); err != nil {
		return fmt.Errorf("gravar base do canal: %w", err)
	}
	return nil
}
