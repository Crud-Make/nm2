import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";

import { exigirDoHistorico } from "./tipos";

export const MAXIMO_DE_CLIENTES = 50;

// espaços do ClickNM do escritório da sessão; o servidor confere o id de novo no PUT (spec 094, Fase 2, item 6)
export function useEspacos() {
  return useQuery({
    queryKey: ["historico", "seletor", "espacos"],
    queryFn: async () =>
      exigirDoHistorico(await cliente.GET("/v1/clicknm/arvore")).espacos.map((e) => ({
        id: e.id,
        nome: e.nome,
        privado: e.privado,
      })),
  });
}

// clientes do escritório da sessão pelo nome, CPF/CNPJ ou contato; até 50 por busca
export function useClientes(busca: string) {
  return useQuery({
    queryKey: ["historico", "seletor", "clientes", busca],
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigirDoHistorico(
        await cliente.GET("/v1/clientes", {
          params: {
            query: {
              ...(busca === "" ? {} : { busca }),
              porPagina: MAXIMO_DE_CLIENTES,
            },
          },
        }),
      ),
  });
}
