package conversa

import (
	"encoding/base64"
	"encoding/binary"
	"errors"
	"math"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

// ErrCursorInvalido vira 400 na rota: cursor que não saiu desta API.
var ErrCursorInvalido = errors.New("cursor inválido")

// Cursor é a posição (horário, id) da última linha entregue, opaco para a tela.
type Cursor string

// tamanhoCursor: 8 bytes de microssegundos (precisão do Postgres) e 16 do uuid.
const tamanhoCursor = 8 + 16

func novoCursor(em time.Time, id pgtype.UUID) Cursor {
	return Cursor(base64.RawURLEncoding.EncodeToString(bytesDaPosicao(nil, em, id)))
}

// bytesDaPosicao acrescenta (horário, id) a b.
func bytesDaPosicao(b []byte, em time.Time, id pgtype.UUID) []byte {
	b = binary.BigEndian.AppendUint64(b, uint64(em.UnixMicro()))
	return append(b, id.Bytes[:]...)
}

// posicao é o corte da ordem decrescente; cursor vazio começa do topo com ('infinity', uuid máximo).
func (c Cursor) posicao() (pgtype.Timestamptz, pgtype.UUID, error) {
	if c == "" {
		topo := pgtype.UUID{Valid: true}
		for i := range topo.Bytes {
			topo.Bytes[i] = math.MaxUint8
		}
		return pgtype.Timestamptz{InfinityModifier: pgtype.Infinity, Valid: true}, topo, nil
	}
	return c.decodificar()
}

// posicaoCrescente é o corte da ordem crescente; cursor vazio começa com ('-infinity', uuid zero).
func (c Cursor) posicaoCrescente() (pgtype.Timestamptz, pgtype.UUID, error) {
	if c == "" {
		return pgtype.Timestamptz{InfinityModifier: pgtype.NegativeInfinity, Valid: true}, pgtype.UUID{Valid: true}, nil
	}
	return c.decodificar()
}

func (c Cursor) decodificar() (pgtype.Timestamptz, pgtype.UUID, error) {
	b, err := base64.RawURLEncoding.DecodeString(string(c))
	if err != nil || len(b) != tamanhoCursor {
		return pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	em, id := posicaoDosBytes(b)
	return em, id, nil
}

// posicaoDosBytes é o inverso do bytesDaPosicao; b tem tamanhoCursor bytes.
func posicaoDosBytes(b []byte) (pgtype.Timestamptz, pgtype.UUID) {
	em := time.UnixMicro(int64(binary.BigEndian.Uint64(b))) //nolint:gosec // inverso do novoCursor
	id := pgtype.UUID{Valid: true}
	copy(id.Bytes[:], b[8:])
	return pgtype.Timestamptz{Time: em, Valid: true}, id
}

// tamanhoCursorParada: um byte da faixa (1 = crítica) antes do cursor comum.
const tamanhoCursorParada = 1 + tamanhoCursor

// novoCursorParada marca a posição na ordem das paradas: (crítica, desde, id).
func novoCursorParada(critica bool, desde time.Time, id pgtype.UUID) Cursor {
	b := make([]byte, 1, tamanhoCursorParada)
	if critica {
		b[0] = 1
	}
	return Cursor(base64.RawURLEncoding.EncodeToString(bytesDaPosicao(b, desde, id)))
}

// posicaoParada é o corte da ordem das paradas; cursor vazio começa com (crítica, '-infinity', uuid zero).
func (c Cursor) posicaoParada() (bool, pgtype.Timestamptz, pgtype.UUID, error) {
	if c == "" {
		em, id, _ := c.posicaoCrescente()
		return true, em, id, nil
	}
	b, err := base64.RawURLEncoding.DecodeString(string(c))
	if err != nil || len(b) != tamanhoCursorParada || b[0] > 1 {
		return false, pgtype.Timestamptz{}, pgtype.UUID{}, ErrCursorInvalido
	}
	em, id := posicaoDosBytes(b[1:])
	return b[0] == 1, em, id, nil
}

// posicaoFixada é o corte da lista padrão, fixadas primeiro; cursor vazio começa com (true, 'infinity', uuid máximo).
func (c Cursor) posicaoFixada() (bool, pgtype.Timestamptz, pgtype.UUID, error) {
	if c == "" {
		em, id, _ := c.posicao()
		return true, em, id, nil
	}
	return c.posicaoParada()
}

// limiteValido aplica o padrão e o teto da spec 003.
func limiteValido(pedido, padrao int) int32 {
	const teto = 100
	if pedido <= 0 {
		return int32(padrao) //nolint:gosec // padrão é constante pequena
	}
	return int32(min(pedido, teto))
}
