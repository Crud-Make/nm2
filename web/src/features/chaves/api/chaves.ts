import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Chave = components["schemas"]["ChavePlataforma"];
export type Provedor = Chave["provedor"];

const chaveDaLista = ["plataforma", "chaves"] as const;

export function useChaves() {
  return useQuery({
    queryKey: chaveDaLista,
    queryFn: async () => exigir(await cliente.GET("/v1/plataforma/chaves"), "listar chaves").itens,
    retry: false,
  });
}

// a chave só passa pela variável da mutação; nada dela fica em cache, estado global ou localStorage
export function useTrocarChave(provedor: Provedor) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (chave: string) =>
      exigir(
        await cliente.PUT("/v1/plataforma/chaves/{provedor}", {
          params: { path: { provedor } },
          body: { chave },
        }),
        "trocar chave",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaveDaLista }),
  });
}

export function useRemoverChave(provedor: Provedor) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.DELETE("/v1/plataforma/chaves/{provedor}", {
          params: { path: { provedor } },
        }),
        "remover chave",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaveDaLista }),
  });
}
