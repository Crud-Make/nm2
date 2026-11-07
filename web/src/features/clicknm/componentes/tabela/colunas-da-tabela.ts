import type { Campo } from "../../api/campos";
import type {
  ColunaVisualizacao,
  ConfigVisualizacao,
  PropsDaVisualizacao,
} from "../../api/visualizacoes";
import type { DadosDoNo } from "../visualizacoes/use-dados-do-no";

export interface PropsDaTabela extends PropsDaVisualizacao {
  dados: DadosDoNo;
  // o rodapé muda os calculos no rascunho da visualização
  aoMudarCalculos?: (calculos: NonNullable<ConfigVisualizacao["calculos"]>) => void;
}

export type Calculo = "soma" | "media" | "contagem";

// sem colunas escolhidas, a Tabela mostra as da Lista e os números que a planilha soma
const COLUNAS_PADRAO: ColunaVisualizacao[] = [
  { campo: "status" },
  { campo: "responsaveis" },
  { campo: "prioridade" },
  { campo: "prazo" },
  { campo: "estimativa" },
  { campo: "pontos" },
  { campo: "criadaEm" },
  { campo: "atualizadaEm" },
];

export function colunasDaTabela(config: ConfigVisualizacao): ColunaVisualizacao[] {
  return config.colunas ?? COLUNAS_PADRAO;
}

// a chave da coluna nos calculos da config: o id do campo personalizado ou o nome do fixo
export function chaveDaColuna(c: ColunaVisualizacao): string {
  return c.campo === "campo" ? (c.campoId ?? "") : c.campo;
}

const NUMERICOS = new Set<Campo["tipo"]>(["numero", "moeda"]);

// soma e média só onde o card de cálculo sabe somar; contagem vale em qualquer coluna
export function calculosDaColuna(
  c: ColunaVisualizacao,
  campos: ReadonlyMap<string, Campo>,
): Calculo[] {
  if (c.campo === "estimativa" || c.campo === "pontos") return ["soma", "media", "contagem"];
  const campo = c.campo === "campo" ? campos.get(c.campoId ?? "") : undefined;
  if (campo !== undefined && NUMERICOS.has(campo.tipo)) return ["soma", "media", "contagem"];
  return ["contagem"];
}

export type Edicao = "nome" | "status" | "responsavel" | "prioridade" | "prazo" | "campo";

const TEXTUAIS = new Set<Campo["tipo"]>(["texto", "email", "telefone", "url", "numero", "moeda"]);

// o que se edita na linha, pelas rotas que já existem; o resto abre a tarefa
export function edicaoDa(
  c: ColunaVisualizacao,
  campos: ReadonlyMap<string, Campo>,
): Edicao | undefined {
  if (c.campo === "status") return "status";
  if (c.campo === "responsaveis") return "responsavel";
  if (c.campo === "prioridade") return "prioridade";
  if (c.campo === "prazo") return "prazo";
  const campo = c.campo === "campo" ? campos.get(c.campoId ?? "") : undefined;
  return campo !== undefined && TEXTUAIS.has(campo.tipo) ? "campo" : undefined;
}
