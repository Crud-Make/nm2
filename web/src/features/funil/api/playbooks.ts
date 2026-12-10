import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Lista = paths["/v1/playbooks"]["get"]["responses"]["200"]["content"]["application/json"];
export type Playbook = Lista["itens"][number];
export type PlaybookEntrada = Pick<Playbook, "objetivo" | "dicas" | "topicosProibidos">;

const CHAVE = ["funil", "playbooks"] as const;

export function usePlaybooks() {
  return useQuery({
    queryKey: CHAVE,
    queryFn: async () => exigir(await cliente.GET("/v1/playbooks"), "ver os playbooks").itens,
  });
}

function useGravar<T>(fn: (v: T) => Promise<unknown>) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: fn,
    onSettled: () => queryClient.invalidateQueries({ queryKey: CHAVE }),
  });
}

export function useSalvarPlaybook() {
  return useGravar(async ({ etapaId, ...body }: PlaybookEntrada & { etapaId: string }) =>
    exigir(
      await cliente.PUT("/v1/playbooks/{etapaId}", { params: { path: { etapaId } }, body }),
      "salvar playbook",
    ),
  );
}

export function useLimparPlaybook() {
  return useGravar(async (etapaId: string) => {
    const { response } = await cliente.DELETE("/v1/playbooks/{etapaId}", {
      params: { path: { etapaId } },
    });
    if (!response.ok) throw new ErroDaApi(response.status, undefined, "limpar playbook");
  });
}
