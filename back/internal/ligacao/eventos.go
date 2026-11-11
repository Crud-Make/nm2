package ligacao

import "github.com/Crud-Make/nm2/back/internal/plataforma/eventos"

// Eventos da spec 050 ("Valor e medição"), só com ids e motivo: sem dado pessoal.
var (
	eventoEnviada     = eventos.Declarar("ligacao.enviada.v1")
	eventoPronta      = eventos.Declarar("ligacao.pronta.v1")
	eventoFalhou      = eventos.Declarar("ligacao.falhou.v1")
	eventoReprocessar = eventos.Declarar("ligacao.reprocessada.v1")
)
