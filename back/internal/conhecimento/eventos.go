package conhecimento

import "github.com/Crud-Make/nm2/back/internal/plataforma/eventos"

// Eventos do contrato (spec 022, "Valor e medição"). Como nos outros módulos (minuta.gerada.v1, automacao.alterada.v1),
// o evento versionado sai no log estruturado, só com ids e números; nenhum outro módulo escuta estes ainda.
const (
	// EventoIndexado sai quando uma versão nova entra no ar.
	EventoIndexado = "conhecimento.indexado.v1"
	// EventoConsultado sai a cada busca, sem o texto da pergunta (cenário 17).
	EventoConsultado = "conhecimento.consultado.v1"
)

// eventoConsultado vai também ao barramento (spec 043-B), na transação que grava a consulta.
var eventoConsultado = eventos.Declarar(EventoConsultado)
