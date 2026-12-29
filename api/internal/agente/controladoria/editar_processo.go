package controladoria

import (
	"encoding/json"
	"github.com/Crud-Make/nm2/api/internal/plataforma/ia"
)

// Ferramentas de correção (spec 085) do cadastro e do processo; valor preenchido com fonte incerta vira pendência
// "divergencia" no código (porta), não sobrescreve.
var (
	AtualizarCadastroCliente = novaFerramenta(3, "atualizar_cadastro_cliente",
		"Corrige um campo do cadastro do cliente na pasta (telefone, e-mail, endereço, CEP, CPF/CNPJ, RG, profissão, estado civil); só depois do aceite no cartão",
		`{"type":"object","additionalProperties":false,"required":["pastaId","campo","valor","fonteCerta"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},
		"campo":{"type":"string","enum":["telefone","email","endereco","cep","cpfCnpj","rg","profissao","estadoCivil"]},
		"valor":{"type":"string","minLength":1,"maxLength":300},
		"fonteCerta":{"type":"boolean","description":"true só se o dado veio de documento oficial ou do próprio pedido explícito da equipe"}}}`)
	AtualizarProcesso = novaFerramenta(3, "atualizar_processo",
		"Corrige um campo de um processo da pasta, pelo número CNJ atual; só depois do aceite no cartão",
		`{"type":"object","additionalProperties":false,"required":["pastaId","cnj","campo","valor","fonteCerta"],"properties":{
		"pastaId":{"type":"string","format":"uuid"},
		"cnj":{"type":"string","minLength":20,"maxLength":30},
		"campo":{"type":"string","enum":["vara","tribunal","parteContraria","area","situacao","sistema","posicaoCliente","numeroCnj"]},
		"valor":{"type":"string","minLength":1,"maxLength":300,"description":"situacao: ativo, suspenso ou arquivado; posicaoCliente: autor, reu ou outro"},
		"fonteCerta":{"type":"boolean","description":"true só se o dado veio de documento oficial ou do próprio pedido explícito da equipe"}}}`)
)

func novaFerramenta(nivel int, nome, desc, esquema string) ia.Ferramenta {
	return ia.Ferramenta{Nivel: nivel, Nome: nome, Descricao: desc, Esquema: json.RawMessage(esquema)}
}

const promptEditar = `
Dado errado ou faltando no cadastro ou no processo: corrija com atualizar_cadastro_cliente ou atualizar_processo, um campo por
vez. Com documento, compare o que ele traz (CNJ, vara, tribunal, parte contrária, contato do cliente) com a pasta e diga o que
diverge. fonteCerta true só para documento oficial ou pedido explícito da equipe; com fonte incerta e campo já preenchido o
sistema abre pendência de divergência em vez de sobrescrever. Correção feita pode ser desfeita pela equipe.`
