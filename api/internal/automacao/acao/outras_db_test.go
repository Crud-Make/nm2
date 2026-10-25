package acao

import (
	"errors"
	"slices"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

// Item 8: etiqueta mescla sem duplicar; nota leva a regra como origem; passar ao humano põe na fila com o motivo.
func TestAcoesDaConversa(t *testing.T) {
	a := novoAmbiente(t)
	a.sql(t, `UPDATE conversas SET etiquetas = '{Lead}' WHERE id = $1`, a.conversa)
	esperar(t, a.executar(t, Config{Tipo: PorEtiqueta, Etiquetas: []string{"lead", "Quente"}}), Sucesso, "")
	esperar(t, a.executar(t, Config{Tipo: DeixarNota, Nota: "Cliente sumiu"}), Sucesso, "")
	esperar(t, a.executar(t, Config{Tipo: PassarHumano, Motivo: "Sem resposta há 2 dias"}), Sucesso, "")
	esperar(t, a.executar(t, Config{Tipo: PassarHumano, Motivo: "De novo"}), Pulada, MotivoJaComHumano)

	var etiquetas []string
	var atendimento, motivo, origem string
	err := a.ex.pool.QueryRow(t.Context(), `SELECT c.etiquetas, c.atendimento, c.motivo, n.origem
		FROM conversas c JOIN notas_conversa n ON n.conversa_id = c.id WHERE c.id = $1`, a.conversa).
		Scan(&etiquetas, &atendimento, &motivo, &origem)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(etiquetas, []string{"Lead", "Quente"}) || atendimento != "aguardando_humano" ||
		motivo != "Sem resposta há 2 dias" || origem != "Automação: Boas-vindas" {
		t.Errorf("etiquetas=%v atendimento=%s motivo=%s origem=%s", etiquetas, atendimento, motivo, origem)
	}
}

// Item 8 e cenário de falha: avisar sai ao destino escolhido; pausado ou apagado pula com motivo.
func TestAvisarSistema(t *testing.T) {
	a := novoAmbiente(t)
	destino := a.novoDestino(t)
	esperar(t, a.executar(t, Config{Tipo: AvisarSistema, DestinoID: destino}), Sucesso, "")
	var n int
	if err := a.ex.pool.QueryRow(t.Context(), `SELECT count(*) FROM entregas_webhook WHERE destino_id = $1`, destino).Scan(&n); err != nil || n != 1 {
		t.Fatalf("entregas = %d, %v", n, err)
	}
	a.sql(t, `UPDATE destinos_webhook SET ativo = false WHERE id = $1`, destino)
	esperar(t, a.executar(t, Config{Tipo: AvisarSistema, DestinoID: destino}), Pulada, MotivoDestinoPausado)
	a.sql(t, `DELETE FROM entregas_webhook WHERE destino_id = $1`, destino)
	a.sql(t, `DELETE FROM destinos_webhook WHERE id = $1`, destino)
	esperar(t, a.executar(t, Config{Tipo: AvisarSistema, DestinoID: destino}), Pulada, MotivoDestinoApagado)
}

func (a ambiente) novoDestino(t *testing.T) pgtype.UUID {
	t.Helper()
	var id pgtype.UUID
	err := a.ex.pool.QueryRow(t.Context(), `INSERT INTO destinos_webhook (tenant_id, nome, url, eventos, segredo_cifrado)
		VALUES ($1, 'ERP', 'https://erp.invalid', '{lead.recebido}', '\x00') RETURNING id`, a.tenant).Scan(&id)
	if err != nil {
		t.Fatal(err)
	}
	return id
}

// Validar recusa o que a regra não pode salvar, inclusive template e destino de outro escritório.
func TestValidar(t *testing.T) {
	a, b := novoAmbiente(t), novoAmbiente(t)
	aprovado, reprovado := a.novoModelo(t, "aprovado", "nome"), a.novoModelo(t, "em_analise")
	destinoA, destinoB := a.novoDestino(t), b.novoDestino(t)
	onze := slices.Repeat([]string{"x"}, 11)
	casos := map[string]struct {
		c      Config
		valida bool
	}{
		"mensagem ok":          {Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: aprovado}, true},
		"mensagem sem texto":   {Config{Tipo: MandarMensagem, TemplateID: aprovado}, false},
		"sem template":         {Config{Tipo: MandarMensagem, Texto: "Oi"}, false},
		"template reprovado":   {Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: reprovado}, false},
		"template inexistente": {Config{Tipo: MandarMensagem, Texto: "Oi", TemplateID: destinoA}, false},
		"etiquetas ok":         {Config{Tipo: PorEtiqueta, Etiquetas: []string{"a"}}, true},
		"etiquetas vazias":     {Config{Tipo: PorEtiqueta}, false},
		"onze etiquetas":       {Config{Tipo: PorEtiqueta, Etiquetas: onze}, false},
		"nota vazia":           {Config{Tipo: DeixarNota, Nota: " "}, false},
		"motivo ok":            {Config{Tipo: PassarHumano, Motivo: "x"}, true},
		"destino ok":           {Config{Tipo: AvisarSistema, DestinoID: destinoA}, true},
		"destino de outro":     {Config{Tipo: AvisarSistema, DestinoID: destinoB}, false},
		"tipo desconhecido":    {Config{Tipo: "voar"}, false},
	}
	for nome, c := range casos {
		err := a.ex.Validar(t.Context(), a.tenant, c.c)
		if _, invalida := errors.AsType[*ErrInvalida](err); invalida == c.valida || (err != nil && !invalida) {
			t.Errorf("%s: err = %v", nome, err)
		}
	}
}
