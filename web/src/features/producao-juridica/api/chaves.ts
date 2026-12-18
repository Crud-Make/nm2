import type { CategoriaProducao, TipoProducao } from "./tipos";

export const chaves = {
  modelos: ["producao", "modelos"] as const,
  listaDeModelos: (tipo: TipoProducao, busca: string) =>
    ["producao", "modelos", tipo, busca] as const,
  marcadores: ["producao", "marcadores"] as const,
  documentos: ["producao", "documentos"] as const,
  producoes: (categoria: CategoriaProducao | "todas", meus: boolean) =>
    ["producao", "documentos", categoria, meus] as const,
  documento: (id: string) => ["producao", "documento", id] as const,
  clientes: (busca: string) => ["producao", "clientes", busca] as const,
  pasta: (id: string) => ["producao", "pasta", id] as const,
  processos: (busca: string) => ["producao", "processos", busca] as const,
  normas: ["producao", "legislacao", "normas"] as const,
};
