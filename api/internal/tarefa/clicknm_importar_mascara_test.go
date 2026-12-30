package tarefa_test

import (
	"github.com/Crud-Make/nm2/api/internal/conhecimento"
	"github.com/Crud-Make/nm2/api/internal/tarefa"
)

// Os testes do importador rodam com a máscara de verdade; só o pacote externo pode importar conhecimento, que usa tarefa.
func init() { tarefa.MascaraDeTeste = conhecimento.MascararCredenciais }
