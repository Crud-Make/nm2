import { keepPreviousData, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

export type Consulta = NonNullable<paths["/v1/tarefas"]["get"]["parameters"]["query"]>;

export const chaves = {
  raiz: ["tarefas"] as const,
  lista: (filtros: Consulta) => ["tarefas", "lista", filtros] as const,
};

export function useTarefas(filtros: Consulta) {
  return useQuery({
    queryKey: chaves.lista(filtros),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/tarefas", { params: { query: filtros } }), "listar tarefas"),
    placeholderData: keepPreviousData,
  });
}
