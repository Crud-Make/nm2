package calculo

import (
	"context"
	"errors"
	"time"
	_ "time/tzdata" // o "hoje" do cálculo não pode depender do fuso do contêiner

	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Crud-Make/nm2/api/internal/calculo/internal/db"
	"github.com/Crud-Make/nm2/api/internal/calculo/motor"
	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
)

// Gerador monta o arquivo (pdf, docx ou xlsx) do cálculo gravado; PDF fora do ar é motor.ErrPDFIndisponivel.
// O calculo/planilha cumpre; a ligação fica em cmd/nm.
type Gerador interface {
	Gerar(ctx context.Context, tenant pgtype.UUID, formato string, c motor.Calculo) (conteudo []byte, mime string, err error)
}

// Anexador guarda o arquivo na pasta do cliente, ligado ao processo quando houver; a mesma chave não duplica.
// O cmd/nm liga à controladoria (spec 031-D e 077).
type Anexador interface {
	Anexar(ctx context.Context, quem sessao.Identidade, clienteID, processoID pgtype.UUID, nome, mime string, conteudo []byte,
		chave pgtype.UUID) (pgtype.UUID, error)
}

// Servico é o caso de uso dos cálculos da spec 094: as rotas e o Caco chamam os mesmos métodos.
type Servico struct {
	pool    *pgxpool.Pool
	motores []motor.Motor
	gerador Gerador
	anexos  Anexador
	agora   func() time.Time
}

// errFormatoInvalido é formato fora de pdf, docx e xlsx: 400.
var errFormatoInvalido = errors.New("formato inválido")

// formatos aceitos pelo exportar e pelo anexar, com a extensão do nome.
var formatos = map[string]bool{"pdf": true, "docx": true, "xlsx": true}

// fusoDoEscritorio dá o "hoje" do motor; o tzdata embutido garante o fuso em qualquer contêiner.
var fusoDoEscritorio = func() *time.Location {
	l, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		panic("calculo: fuso America/Sao_Paulo: " + err.Error())
	}
	return l
}()

// NovoServico liga o serviço ao banco, aos motores do catálogo (na ordem de exibição), ao gerador e ao anexador.
func NovoServico(pool *pgxpool.Pool, motores []motor.Motor, g Gerador, a Anexador) *Servico {
	return &Servico{pool: pool, motores: motores, gerador: g, anexos: a, agora: time.Now}
}

// Tipos é o catálogo, na ordem dos motores.
func (s *Servico) Tipos(_ context.Context) ([]motor.TipoDeCalculo, error) {
	tipos := make([]motor.TipoDeCalculo, 0, len(s.motores))
	for _, m := range s.motores {
		tipos = append(tipos, m.Tipo())
	}
	return tipos, nil
}

func (s *Servico) motorDo(tipo string) (motor.Motor, bool) {
	for _, m := range s.motores {
		if m.Tipo().Tipo == tipo {
			return m, true
		}
	}
	return nil, false
}

func (s *Servico) q() *db.Queries { return db.New(s.pool) }
