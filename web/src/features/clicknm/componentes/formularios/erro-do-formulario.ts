import { ErroDoFormulario } from "../../api/formularios";
import { mensagemDoErro } from "../erro-perto";

// onde o 422 do gestor cai: na pergunta do índice, na aba Configurar ou no topo
export interface ErroLocalizado {
  texto: string;
  pergunta?: number;
  config?: string;
}

export function localizar(erro: Error | null): ErroLocalizado | undefined {
  const texto = mensagemDoErro(erro);
  if (texto === undefined) return undefined;
  if (!(erro instanceof ErroDoFormulario) || erro.caminho === undefined) return { texto };
  const pergunta = /^perguntas\[(\d+)\]/.exec(erro.caminho);
  if (pergunta !== null) return { texto, pergunta: Number(pergunta[1]) };
  const config = /^config\.(\w+)/.exec(erro.caminho);
  if (config !== null) return { texto, config: config[1] };
  return { texto };
}
