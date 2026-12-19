import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";

// mesmas chaves da tela de Conexões: conectar aqui atualiza lá e vice-versa
const chaveDaLista = ["conexoes"] as const;

export function useSouAdmin() {
  return useQuery({
    queryKey: ["chat", "eu"],
    staleTime: Infinity,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
    select: (eu) => eu.papel === "admin",
  });
}

export function useConexoesDoEscritorio() {
  return useQuery({
    queryKey: chaveDaLista,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conexoes"), "listar conexões").itens,
  });
}

