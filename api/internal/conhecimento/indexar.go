package conhecimento

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/aviso"
	"github.com/Crud-Make/nm2/api/internal/conhecimento/internal/db"
	"github.com/Crud-Make/nm2/api/internal/plataforma/embedding"
)

// errProvedorFora é a falha temporária do provedor: o River repete com backoff (cenário 10).
var errProvedorFora = errors.New("conhecimento: provedor de embedding indisponível")

// Indexar cria a versão nova e só a ativa se todos os trechos gravaram; a anterior segue no ar até lá (cenários 7 a 10).
func (s *Servico) Indexar(ctx context.Context, tenant, id pgtype.UUID) error {
	f, err := lerFonte(ctx, s.pool, tenant, id)
	if errors.Is(err, ErrNaoEncontrada) {
		return nil
	}
	if err != nil {
		return err
	}
	if f.Estado == estadoArquivada {
		return nil
	}
	if f.HashAtivo.String == f.HashConteudo && f.ModeloAtivo.String == embedding.Modelo && f.FragmentadorAtivo == fragmentadorAtual {
		return s.marcarConteudo(ctx, f, estadoPronta, "")
	}
	trechos, estado, motivo, err := s.trechosDe(ctx, f)
	if err != nil {
		return err
	}
	if estado != "" {
		return s.marcarConteudo(ctx, f, estado, motivo)
	}
	vetores, tokens, err := s.embedar(ctx, trechos)
	s.gastarEmbedding(ctx, tenant, tokens)
	if errors.Is(err, ErrSemChave) {
		return errors.Join(err, s.semChave(ctx, tenant, id))
	}
	if err != nil {
		return err
	}
	return s.ativar(ctx, f, trechos, vetores, tokens)
}

// trechosDe extrai e divide; arquivo sem texto ou recusado devolve o estado final em vez de erro.
func (s *Servico) trechosDe(ctx context.Context, f db.LerFonteRow) ([]string, string, string, error) {
	texto := f.Texto
	if f.NomeArquivo.Valid {
		arq, c, err := s.arquivos.abrir(f.TenantID.String(), f.ID.String())
		if err != nil {
			return nil, "", "", err
		}
		defer arq.Close() //nolint:errcheck // só leitura
		cabeca := cabecaDe(c)
		if tipo, mime := mimeDaMidia(cabeca); tipo != "" {
			texto, err = s.textoDaMidia(ctx, f.TenantID, tipo, mime, f.NomeArquivo.String, c)
		} else {
			texto, err = extrairTexto(ctx, c, s.prazoPDF)
			if errors.Is(err, errSemTexto) && !errors.Is(err, errTextoGrande) && bytes.HasPrefix(cabeca, []byte("%PDF-")) && s.midia != nil {
				texto, err = s.lerPDFEscaneado(ctx, f.TenantID, c)
			}
		}
		if rec, ok := errors.AsType[*recusaArquivo](err); ok {
			return nil, estadoFalhou, rec.detalhe, nil
		}
		if st, ok := errors.AsType[*semTextoPorque](err); ok {
			return nil, estadoSemTexto, st.detalhe, nil
		}
		switch {
		case errors.Is(err, ErrTetoIA):
			return nil, estadoSemTexto, "Arquivo guardado, mas o gasto de IA do mês chegou ao teto: a leitura do PDF digitalizado ou da foto fica para quando o teto subir (Reindexar).", nil
		case errors.Is(err, errSemTexto):
			return nil, estadoSemTexto, motivoSemTexto, nil
		case errors.Is(err, errPDFTravou):
			return nil, estadoFalhou, fmt.Sprintf("A leitura do PDF passou de %s. Envie um arquivo menor ou em TXT.", s.prazoPDF), nil
		case err != nil:
			return nil, "", "", err
		}
	}
	texto = mascararCredenciais(texto)
	trechos := fragmentar(texto)
	if f.Tipo == tipoFAQ {
		trechos = dividirFAQ(texto)
	}
	if len(trechos) == 0 {
		return nil, estadoSemTexto, "O material não tem texto para indexar.", nil
	}
	return trechos, "", "", nil
}

// embedar chama o provedor em lotes, fora de qualquer transação.
func (s *Servico) embedar(ctx context.Context, textos []string) ([][]float32, int, error) {
	vetores := make([][]float32, 0, len(textos))
	tokens := 0
	for inicio := 0; inicio < len(textos); inicio += embedding.LoteMaximo {
		r, err := s.embedder.Embedar(ctx, textos[inicio:min(inicio+embedding.LoteMaximo, len(textos))])
		if err != nil {
			return nil, 0, traduzir(err)
		}
		vetores = append(vetores, r.Vetores...)
		tokens += r.Tokens
	}
	return vetores, tokens, nil
}

// traduzir separa a chave recusada (sem_credencial) da falha temporária (River repete).
func traduzir(err error) error {
	switch {
	case errors.Is(err, embedding.ErrSemChave):
		return fmt.Errorf("%w: %w", ErrSemChave, err)
	case errors.Is(err, embedding.ErrIndisponivel):
		return fmt.Errorf("%w: %w", errProvedorFora, err)
	}
	return fmt.Errorf("embedar: %w", err)
}

// ativar grava versão e trechos e troca a ativa numa transação; se outra ativação venceu, desfaz sem erro.
func (s *Servico) ativar(ctx context.Context, f db.LerFonteRow, trechos []string, vetores [][]float32, tokens int) error {
	err := pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		v, err := q.AbrirVersao(ctx, db.AbrirVersaoParams{TenantID: f.TenantID, FonteID: f.ID, ModeloEmbedding: embedding.Modelo,
			HashConteudo: f.HashConteudo, Fragmentador: fragmentadorAtual})
		if err != nil {
			return fmt.Errorf("abrir versão: %w", err)
		}
		p := db.InserirTrechosParams{TenantID: f.TenantID, VersaoID: v.ID, FonteID: f.ID}
		for i, t := range trechos {
			p.Posicoes, p.Conteudos, p.Embeddings = append(p.Posicoes, int32(i)), append(p.Conteudos, t), append(p.Embeddings, vetorTexto(vetores[i]))
			p.TarefaIds = append(p.TarefaIds, tarefaDoTrecho(t))
		}
		if n, err := q.InserirTrechos(ctx, p); err != nil || n != int64(len(trechos)) {
			return fmt.Errorf("gravar trechos (%d de %d): %w", n, len(trechos), err)
		}
		n, err := q.AtivarVersao(ctx, db.AtivarVersaoParams{TenantID: f.TenantID, FonteID: f.ID, VersaoID: v.ID, AnteriorID: f.VersaoAtivaID,
			Trechos: int32(len(trechos)), Tokens: int32(tokens)}) //nolint:gosec // trechos e tokens de um material de até 200 MB
		if err != nil {
			return fmt.Errorf("ativar versão: %w", err)
		}
		if n == 0 {
			return errAtivacaoPerdeu
		}
		return nil
	})
	if err == nil {
		slog.InfoContext(ctx, EventoIndexado, "tenant_id", f.TenantID.String(), "fonte_id", f.ID.String(), "trechos", len(trechos), "tokens", tokens)
	}
	return err
}

// errAtivacaoPerdeu: a fonte foi editada, arquivada ou ganhou outra versão enquanto o job embedava. O job roda de novo
// e relê a fonte; editar durante a indexação não deixa o texto velho no ar como pronta.
var errAtivacaoPerdeu = errors.New("conhecimento: a fonte mudou durante a indexação")

// vetorTexto escreve o vetor no formato que o pgvector lê ('[0.1,0.2,...]').
func vetorTexto(v []float32) string {
	var b strings.Builder
	b.WriteByte('[')
	for i, x := range v {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteString(strconv.FormatFloat(float64(x), 'g', -1, 32))
	}
	b.WriteByte(']')
	return b.String()
}

// semChave marca a fonte e abre um aviso só para o escritório (idempotente enquanto aberto).
func (s *Servico) semChave(ctx context.Context, tenant, id pgtype.UUID) error {
	if err := s.marcar(ctx, tenant, id, estadoSemCredencial, "A chave do serviço de busca não está configurada ou está sem crédito. Avise o suporte; tentamos de novo a cada hora."); err != nil {
		return err
	}
	return aviso.Abrir(ctx, s.pool, aviso.Novo{TenantID: tenant, Tipo: aviso.ConhecimentoSemChave, Gravidade: aviso.Critico,
		Titulo: "Base de conhecimento sem chave", Corpo: "Os materiais não estão sendo indexados: falta a chave do serviço de embedding ou o crédito dela acabou."})
}

// marcarConteudo marca o estado que vale para o conteúdo lido; se a fonte foi editada no meio, o job roda de novo.
func (s *Servico) marcarConteudo(ctx context.Context, f db.LerFonteRow, estado, motivo string) error {
	n, err := db.New(s.pool).MarcarEstadoFonte(ctx, db.MarcarEstadoFonteParams{TenantID: f.TenantID, ID: f.ID, Estado: estado,
		Motivo: motivo, HashConteudo: pgtype.Text{String: f.HashConteudo, Valid: true}})
	if err != nil {
		return fmt.Errorf("marcar fonte %s: %w", estado, err)
	}
	if n == 0 {
		return errAtivacaoPerdeu
	}
	return nil
}

func (s *Servico) marcar(ctx context.Context, tenant, id pgtype.UUID, estado, motivo string) error {
	if _, err := db.New(s.pool).MarcarEstadoFonte(ctx, db.MarcarEstadoFonteParams{TenantID: tenant, ID: id, Estado: estado, Motivo: motivo}); err != nil {
		return fmt.Errorf("marcar fonte %s: %w", estado, err)
	}
	return nil
}
