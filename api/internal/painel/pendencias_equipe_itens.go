package painel

import (
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/Crud-Make/nm2/api/internal/controladoria"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Tipos e papéis do ItemPendente no contrato (spec 096).
const (
	itemDocumento    = "documento"
	itemPendencia    = "pendencia"
	itemTarefa       = "tarefa"
	papelAdvogado    = "advogado"
	papelEstagiario  = "estagiario"
	papelResponsavel = "responsavel"
)

// maxRotulos é quantos documentos o título nomeia antes do "e mais N" (spec 096, item 1).
const maxRotulos = 5

// maxFaltando é o maxItems do faltando[] no contrato (spec 097).
const maxFaltando = 50

// tipoLegivel é o nome que a aba Pendências da pasta mostra (aba-pendencias.tsx).
var tipoLegivel = map[string]string{
	"sem_processo": "Sem processo", "divergencia": "Divergência", "falta_documento": "Falta documento",
	"cliente_novo": "Cliente novo", "outro": "Outro",
}

// ItemPendente é o schema ItemPendente do contrato: uma coisa a fazer, com o caminho da tela onde se faz.
type ItemPendente struct {
	Tipo        string       `json:"tipo"`
	ID          pgtype.UUID  `json:"id"`
	Titulo      string       `json:"titulo"`
	Faltando    []string     `json:"faltando,omitempty"`
	Detalhe     string       `json:"detalhe,omitempty"`
	ClienteID   *pgtype.UUID `json:"clienteId,omitempty"`
	ClienteNome string       `json:"clienteNome,omitempty"`
	Prazo       *time.Time   `json:"prazo,omitempty"`
	Fatal       bool         `json:"fatal"`
	Papel       string       `json:"papel"`
	Destino     string       `json:"destino"`
	criado      time.Time
}

// paraPessoa é um item já endereçado a quem deve fazê-lo.
type paraPessoa struct {
	usuario pgtype.UUID
	item    ItemPendente
}

// tituloDocumentos monta "Faltam RG, CPF" com até 5 nomes e " e mais N" para o resto.
func tituloDocumentos(rotulos []string) string {
	if len(rotulos) <= maxRotulos {
		return "Faltam " + strings.Join(rotulos, ", ")
	}
	return fmt.Sprintf("Faltam %s e mais %d", strings.Join(rotulos[:maxRotulos], ", "), len(rotulos)-maxRotulos)
}

// daPasta endereça o item ao advogado e ao estagiário da pasta; sem nenhum dos dois, não é de ninguém (spec 097).
func daPasta(it ItemPendente, advogado, estagiario pgtype.UUID) []paraPessoa {
	var out []paraPessoa
	if advogado.Valid {
		it.Papel = papelAdvogado
		out = append(out, paraPessoa{advogado, it})
	}
	if estagiario.Valid && estagiario != advogado {
		it.Papel = papelEstagiario
		out = append(out, paraPessoa{estagiario, it})
	}
	return out
}

func itensDeDocumentos(ds []controladoria.DocumentoFaltando) []paraPessoa {
	var out []paraPessoa
	for _, d := range ds {
		out = append(out, daPasta(itemDosDocumentos(d), d.AdvogadoID, d.EstagiarioID)...)
	}
	return out
}

func itemDosDocumentos(d controladoria.DocumentoFaltando) ItemPendente {
	return ItemPendente{Tipo: itemDocumento, ID: d.ClienteID, Titulo: tituloDocumentos(d.Rotulos), Detalhe: d.Modelos,
		Faltando:  d.Rotulos[:min(len(d.Rotulos), maxFaltando)],
		ClienteID: &d.ClienteID, ClienteNome: d.ClienteNome, Destino: "/controladoria/" + d.ClienteID.String() + "?aba=barema",
		criado: d.Desde}
}

func itensDePendencias(ps []controladoria.PendenciaDaPasta) []paraPessoa {
	var out []paraPessoa
	for _, p := range ps {
		out = append(out, daPasta(itemDaPendencia(p), p.AdvogadoID, p.EstagiarioID)...)
	}
	return out
}

func itemDaPendencia(p controladoria.PendenciaDaPasta) ItemPendente {
	detalhe := tipoLegivel[p.Tipo]
	if detalhe == "" {
		detalhe = p.Tipo
	}
	titulo := strings.TrimSpace(p.Descricao)
	if titulo == "" {
		titulo = detalhe
	}
	return ItemPendente{Tipo: itemPendencia, ID: p.ID, Titulo: titulo, Detalhe: detalhe, ClienteID: &p.ClienteID,
		ClienteNome: p.ClienteNome, Destino: "/controladoria/" + p.ClienteID.String() + "?aba=pendencias", criado: p.CriadoEm}
}

// itensDeTarefas endereça a tarefa a cada responsável.
func itensDeTarefas(ts []tarefa.Aberta) []paraPessoa {
	var out []paraPessoa
	for _, t := range ts {
		it := ItemPendente{Tipo: itemTarefa, ID: t.ID, Titulo: t.Descricao, ClienteNome: t.ClienteNome, Prazo: t.Prazo,
			Fatal: t.Fatal, Papel: papelResponsavel, Destino: "/tarefas?aberto=" + t.ID.String(), criado: t.CriadaEm}
		if t.ClienteID.Valid {
			id := t.ClienteID
			it.ClienteID = &id
		}
		for _, u := range t.Responsaveis {
			out = append(out, paraPessoa{u, it})
		}
	}
	return out
}
