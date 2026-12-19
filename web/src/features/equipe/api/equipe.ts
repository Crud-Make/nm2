import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Colaborador = components["schemas"]["UsuarioDaEquipe"];

const chaves = {
  equipe: ["equipe", "usuarios"] as const,
  concluidas: (ids: readonly string[]) =>
    ["equipe", "concluidas", ids] as const,
};

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/usuarios"), "listar a equipe").itens,
  });
}

// `total` já é a contagem do responsável; a lista traz no máximo 50 itens, então somar a página erraria.
async function totalConcluidas(id: string) {
  const pagina = exigir(
    await cliente.GET("/v1/tarefas", {
      params: { query: { status: "concluida", responsavel: id, pagina: 1 } },
    }),
    "contar tarefas concluídas",
  );
  return pagina.total;
}

async function buscarContagens(ids: readonly string[]) {
  const pares = await Promise.all(
    ids.map(async (id) => [id, await totalConcluidas(id)] as const),
  );
  return Object.fromEntries(pares);
}

export function useConcluidas(ids: readonly string[]) {
  return useQuery({
    queryKey: chaves.concluidas(ids),
    enabled: ids.length > 0,
    queryFn: () => buscarContagens(ids),
  });
}

export type Area = Colaborador["areas"][number];

export function useDefinirAreas(id: string) {
  const consultas = useQueryClient();
  return useMutation({
    mutationFn: async (areas: Area[]) =>
      exigir(
        await cliente.PATCH("/v1/usuarios/{id}", {
          params: { path: { id } },
          body: { areas },
        }),
        "salvar as áreas",
      ),
    onSuccess: () => consultas.invalidateQueries({ queryKey: chaves.equipe }),
  });
}
