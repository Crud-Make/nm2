import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type Dias = components["schemas"]["OrigemDosContatos"]["dias"];
export type Origem = components["schemas"]["OrigemDosContatos"];
export type Indicador = components["schemas"]["IndicadorRanking"];
export type TipoIndicador = components["schemas"]["TipoIndicador"];
export type NovaIndicacao =
  paths["/v1/indicacoes"]["post"]["requestBody"]["content"]["application/json"];

export function useOrigem(dias: Dias) {
  return useQuery({
    queryKey: ["marketing-origem", dias],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/marketing/origem", { params: { query: { dias } } }),
        "ler origem",
      ),
  });
}

// o ranking usa sempre 1 ano, não segue o seletor (spec 037-A, item 1)
export function useIndicadores() {
  return useQuery({
    queryKey: ["marketing-indicadores"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/marketing/indicadores", { params: { query: { dias: 365 } } }),
        "ler indicadores",
      ),
  });
}

// a lista só aparece a partir de 2 caracteres (item 6)
export function useBuscaContatos(busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: ["marketing-busca-contatos", termo],
    enabled: termo.length >= 2,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos", { params: { query: { busca: termo } } }),
        "buscar contatos",
      ),
  });
}

export function useRegistrarIndicacao() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ nova, chave }: { nova: NovaIndicacao; chave: string }) =>
      exigir(
        await cliente.POST("/v1/indicacoes", {
          body: nova,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "registrar indicação",
      ),
    onSuccess: async () => {
      await Promise.all([
        queryClient.invalidateQueries({ queryKey: ["marketing-origem"] }),
        queryClient.invalidateQueries({ queryKey: ["marketing-indicadores"] }),
      ]);
    },
  });
}

export const PERIODOS: readonly { dias: Dias; rotulo: string }[] = [
  { dias: 30, rotulo: "Últimos 30 dias" },
  { dias: 90, rotulo: "Últimos 90 dias" },
  { dias: 180, rotulo: "Últimos 6 meses" },
  { dias: 365, rotulo: "Último ano" },
];

export const GRUPOS: Record<Origem["grupos"][number]["grupo"], string> = {
  indicacao: "Indicação",
  link: "Link rastreável",
  direto: "Chegou direto",
};

export const TIPOS: Record<TipoIndicador, string> = {
  cliente: "Cliente do escritório",
  familiar: "Familiar de cliente",
  profissional: "Outro profissional",
  sindicato: "Sindicato ou associação",
  outro: "Outro",
};
