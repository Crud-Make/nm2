import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

import { chaves } from "./chaves";

// seletor simples da própria feature: a Controladoria ainda não tem tela na main
export function useClientesParaEscolher(busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: chaves.clientes(termo),
    queryFn: async () => {
      const query = termo === "" ? { porPagina: 50 } : { busca: termo, porPagina: 50 };
      return exigir(await cliente.GET("/v1/clientes", { params: { query } }), "listar clientes")
        .itens;
    },
  });
}

export function useProcessosParaEscolher(busca: string) {
  const termo = busca.trim();
  return useQuery({
    queryKey: chaves.processos(termo),
    queryFn: async () => {
      const query = termo === "" ? {} : { busca: termo };
      return exigir(await cliente.GET("/v1/processos", { params: { query } }), "listar processos")
        .itens;
    },
  });
}

// a pasta do cliente: o aviso de qualificação mostra o que ela tem antes de gerar
export function usePastaDoCliente(id: string) {
  return useQuery({
    queryKey: chaves.pasta(id),
    enabled: id !== "",
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes/{id}", { params: { path: { id } } }),
        "abrir pasta do cliente",
      ),
  });
}
