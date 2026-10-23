import type { Template } from "@/api/tipos";

export const CATEGORIAS: Record<Template["categoria"], string> = {
  utilidade: "Utilidade",
  marketing: "Marketing",
  autenticacao: "Autenticação",
};

export const SITUACOES: Record<Template["situacao"], string> = {
  aprovado: "Aprovado",
  em_analise: "Em análise",
  recusado: "Recusado",
  pausado: "Pausado",
  desativado: "Desativado",
};

export const IDIOMAS = ["pt_BR", "pt_PT", "en_US", "es"] as const;

// {{1}} e {{nome}}, na ordem em que aparecem, sem repetir
export function variaveisDoTexto(texto: string): string[] {
  const nomes = [...texto.matchAll(/\{\{\s*([\w]+)\s*\}\}/g)].map((m) => m[1] ?? "");
  return [...new Set(nomes)];
}
