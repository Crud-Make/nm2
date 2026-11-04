package recrutamento

import "github.com/Crud-Make/nm2/api/internal/plataforma/eventos"

// eventoCadastrado sai no cadastro, sem dado pessoal (spec 048, "Eventos").
var eventoCadastrado = eventos.Declarar("candidato.cadastrado.v1")
