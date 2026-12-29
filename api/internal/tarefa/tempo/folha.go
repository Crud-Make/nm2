package tempo

import (
	"context"
	"fmt"
	"net/http"
	"time"
	_ "time/tzdata" // a semana da folha não pode depender do fuso do contêiner

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/plataforma/sessao"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
	"github.com/Crud-Make/nm2/api/internal/tarefa/internal/db"
)

// linhasFolhaMax é o maxItems das linhas da folha.
const linhasFolhaMax = 500

// fusoDaFolha é o fuso da semana da folha (spec 055, item 51).
var fusoDaFolha = carregarFusoDaFolha()

func carregarFusoDaFolha() *time.Location {
	if l, err := time.LoadLocation("America/Sao_Paulo"); err == nil {
		return l
	}
	return time.FixedZone("BRT", -3*60*60)
}

// FolhaDeHoras é o schema FolhaDeHoras: segunda a domingo, linhas por tarefa e colunas por dia.
type FolhaDeHoras struct {
	Semana            string             `json:"semana"`
	Usuario           tarefa.Responsavel `json:"usuario"`
	Dias              []string           `json:"dias"`
	Linhas            []LinhaDaFolha     `json:"linhas"`
	TotaisPorDia      []int64            `json:"totaisPorDia"`
	TotalSeg          int64              `json:"totalSeg"`
	TotalFaturavelSeg int64              `json:"totalFaturavelSeg"`
}

// LinhaDaFolha é uma tarefa da folha com os segundos de cada dia.
type LinhaDaFolha struct {
	Tarefa         tarefaResumida `json:"tarefa"`
	SegundosPorDia []int64        `json:"segundosPorDia"`
	TotalSeg       int64          `json:"totalSeg"`
}

// VerFolha monta a folha da pessoa na semana que contém o dia; a de outra pessoa só o gestor ou o admin (403), e ela
// tem que ser da equipe (404). Só entram as tarefas que quem pede vê (espaço privado da A1).
func VerFolha(ctx context.Context, b tarefa.Banco, d tarefa.Donos, quem sessao.Identidade, usuario pgtype.UUID, dia time.Time) (FolhaDeHoras, error) {
	if !usuario.Valid {
		usuario = quem.UsuarioID
	}
	if usuario != quem.UsuarioID && !quem.Papel.Alcanca(sessao.Gestor) {
		return FolhaDeHoras{}, ErrSoGestorTempo
	}
	nomes, err := d.Nomes(ctx, quem.TenantID, []pgtype.UUID{usuario})
	if err != nil {
		return FolhaDeHoras{}, fmt.Errorf("nome da pessoa da folha: %w", err)
	}
	nome, ok := nomes[usuario]
	if !ok {
		return FolhaDeHoras{}, ErrPessoaDaFolha
	}
	segunda := segundaDaSemana(dia)
	ls, err := db.New(b).FolhaDaSemana(ctx, db.FolhaDaSemanaParams{TenantID: quem.TenantID, UsuarioID: usuario,
		VePrivado: tarefa.PodeVerPrivado(quem.Papel), LeitorID: quem.UsuarioID, Semana: pgtype.Date{Time: segunda, Valid: true}})
	if err != nil {
		return FolhaDeHoras{}, fmt.Errorf("folha da semana: %w", err)
	}
	f := montarFolha(segunda, ls)
	f.Usuario = tarefa.Responsavel{ID: usuario.String(), Nome: nome}
	return f, nil
}

// segundaDaSemana é a segunda-feira (meia-noite, em UTC para o pgtype.Date) da semana do dia.
func segundaDaSemana(dia time.Time) time.Time {
	d := time.Date(dia.Year(), dia.Month(), dia.Day(), 0, 0, 0, 0, time.UTC)
	return d.AddDate(0, 0, -((int(d.Weekday()) + 6) % 7))
}

// montarFolha agrupa as linhas do banco (uma por tarefa e dia, já em ordem de tarefa) em linhas da folha.
func montarFolha(segunda time.Time, ls []db.FolhaDaSemanaRow) FolhaDeHoras {
	f := FolhaDeHoras{Semana: segunda.Format(time.DateOnly), Linhas: []LinhaDaFolha{}, TotaisPorDia: make([]int64, 7)}
	for i := range 7 {
		f.Dias = append(f.Dias, segunda.AddDate(0, 0, i).Format(time.DateOnly))
	}
	var atual pgtype.UUID
	cortada := false
	for _, l := range ls {
		i := int(l.Dia.Time.Sub(segunda).Hours() / 24)
		if i < 0 || i > 6 {
			continue
		}
		if l.TarefaID != atual && !cortada {
			// passou do maxItems: as linhas param, os totais continuam somando tudo
			if cortada = len(f.Linhas) == linhasFolhaMax; !cortada {
				atual = l.TarefaID
				f.Linhas = append(f.Linhas, LinhaDaFolha{Tarefa: tarefaResumida{ID: l.TarefaID.String(), Descricao: l.TarefaDescricao}, SegundosPorDia: make([]int64, 7)})
			}
		}
		if !cortada {
			linha := &f.Linhas[len(f.Linhas)-1]
			linha.SegundosPorDia[i] += l.Segundos
			linha.TotalSeg += l.Segundos
		}
		f.TotaisPorDia[i] += l.Segundos
		f.TotalSeg += l.Segundos
		f.TotalFaturavelSeg += l.FaturavelSeg
	}
	return f
}

// pedidoDaFolha lê usuarioId e semana da query (400 fora do formato); sem semana é a de hoje em São Paulo.
func pedidoDaFolha(r *http.Request) (pgtype.UUID, time.Time, bool) {
	var u pgtype.UUID
	if s := r.URL.Query().Get("usuarioId"); s != "" && u.Scan(s) != nil {
		return u, time.Time{}, false
	}
	dia := time.Now().In(fusoDaFolha)
	if s := r.URL.Query().Get("semana"); s != "" {
		d, err := time.Parse(time.DateOnly, s)
		if err != nil {
			return u, dia, false
		}
		dia = d
	}
	return u, dia, true
}

func verFolhaHTTP(b tarefa.Banco, d tarefa.Donos) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		u, dia, ok := pedidoDaFolha(r)
		if !ok {
			sessao.Problema(w, http.StatusBadRequest, "Pessoa ou semana inválida")
			return
		}
		quem, _ := sessao.Ler(r.Context())
		f, err := VerFolha(r.Context(), b, d, quem, u, dia)
		if err != nil {
			falharTempo(w, r, "ver folha", err)
			return
		}
		tarefa.Responder(w, http.StatusOK, f)
	}
}
