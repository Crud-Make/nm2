import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

// pastas de clientes da Controladoria (spec 092)
export type GrupoCliente = components["schemas"]["GrupoCliente"];

const chaves = {
  raiz: ["controladoria"] as const,
  grupos: ["controladoria", "grupos"] as const,
};

export function useGrupos() {
  return useQuery({
    queryKey: chaves.grupos,
    queryFn: async () => exigir(await cliente.GET("/v1/grupos-clientes"), "listar pastas").itens,
  });
}

// criar, renomear, apagar e mover mexem na contagem e na carteira: invalida a Controladoria toda
function useAtualizar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useCriarGrupo() {
  const atualizar = useAtualizar();
  return useMutation({
    mutationFn: async (nome: string) =>
      exigir(await cliente.POST("/v1/grupos-clientes", { body: { nome } }), "criar pasta"),
    onSuccess: atualizar,
  });
}

export function useRenomearGrupo() {
  const atualizar = useAtualizar();
  return useMutation({
    mutationFn: async ({ id, nome }: { id: string; nome: string }) =>
      exigir(
        await cliente.PATCH("/v1/grupos-clientes/{id}", {
          params: { path: { id } },
          body: { nome },
        }),
        "renomear pasta",
      ),
    onSuccess: atualizar,
  });
}

export function useApagarGrupo() {
  const atualizar = useAtualizar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/grupos-clientes/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, undefined, "apagar pasta");
    },
    onSuccess: atualizar,
  });
}

// null tira o cliente da pasta
export function useMoverCliente() {
  const atualizar = useAtualizar();
  return useMutation({
    mutationFn: async ({ id, grupoId }: { id: string; grupoId: string | null }) =>
      exigir(
        await cliente.PATCH("/v1/clientes/{id}", {
          params: { path: { id } },
          body: { grupoId },
        }),
        "mover cliente",
      ),
    onSuccess: atualizar,
  });
}

// o 409 e o 422 trazem o título que a tela mostra perto do campo
export function mensagemDoGrupo(e: Error): string {
  const titulo =
    e instanceof ErroDaApi && (e.status === 409 || e.status === 422) ? e.titulo : undefined;
  return titulo ?? "Não foi possível gravar a pasta. Confira a conexão e tente de novo.";
}
