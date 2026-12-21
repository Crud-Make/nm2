import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

// spec 095: canal por onde o Claude envia as bases aprovadas ao Caco
export type ChaveCanal = components["schemas"]["ChaveCanal"];
export type BaseCanal = components["schemas"]["BaseCanal"];

const CHAVES = ["conexoes", "canal", "chaves"] as const;
const BASES = ["conexoes", "canal", "bases"] as const;

export function useChavesCanal() {
  return useQuery({
    queryKey: CHAVES,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conhecimento/canal/chaves"), "listar chaves do canal").itens,
  });
}

// relê a cada 10 s enquanto alguma base está indexando
export function useBasesCanal() {
  return useQuery({
    queryKey: BASES,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/conhecimento/canal/bases"), "listar bases do canal").itens,
    refetchInterval: (q) =>
      q.state.data?.some((b) => b.estado === "indexando") === true ? 10_000 : false,
  });
}

export function useCriarChaveCanal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (nome: string) =>
      exigir(
        await cliente.POST("/v1/conhecimento/canal/chaves", { body: { nome } }),
        "gerar chave do canal",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVES }),
  });
}

export function useRevogarChaveCanal() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/conhecimento/canal/chaves/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "revogar chave do canal");
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: CHAVES }),
  });
}
