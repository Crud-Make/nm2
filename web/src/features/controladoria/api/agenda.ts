import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type AudienciaDaPasta = components["schemas"]["AudienciaDaLista"];
export type DocumentoDaProducao = components["schemas"]["DocumentoProducao"];
export type Prioridade = components["schemas"]["PrioridadeTarefa"];
type NovaTarefa =
  paths["/v1/tarefas"]["post"]["requestBody"]["content"]["application/json"];

// audiências agendadas de agora em diante, da mais próxima à mais distante (spec 067, itens 12 e 17)
export function useAudienciasDaPasta(pastaId: string) {
  return useQuery({
    queryKey: ["controladoria", "audiencias", pastaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/audiencias", {
          params: {
            query: { clienteId: pastaId, proximas: true, porPagina: 20 },
          },
        }),
        "listar audiências",
      ).itens,
  });
}

// rótulo do tipo pela lista do escritório; sem a opção, a própria chave
export function useRotuloDaAudiencia(): (chave: string) => string {
  const { data = [] } = useQuery({
    queryKey: ["controladoria", "tipos-de-audiencia"],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/listas/{tipo}", {
          params: { path: { tipo: "tipo_audiencia" } },
        }),
        "ler tipos de audiência",
      ),
  });
  return (chave) => data.find((o) => o.chave === chave)?.rotulo ?? chave;
}

// peças e documentos da Produção Jurídica com esta pasta (spec 067, item 15)
export function useDocumentosDaProducao(pastaId: string) {
  return useQuery({
    queryKey: ["controladoria", "documentos-producao", pastaId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/documentos-producao", {
          params: { query: { clienteId: pastaId, porPagina: 50 } },
        }),
        "listar documentos da produção",
      ).itens,
  });
}

// "Iniciar Produção Jurídica" cria a tarefa do responsável (NM ONE IniciarProducaoModal.tsx:38-46);
// a mesma chave em cada tentativa: repetir não cria outra tarefa
export function useIniciarProducao(pastaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      tarefa,
      chave,
    }: {
      tarefa: NovaTarefa;
      chave: string;
    }) =>
      exigir(
        await cliente.POST("/v1/tarefas", {
          body: { ...tarefa, clienteId: pastaId },
          params: { header: { "Idempotency-Key": chave } },
        }),
        "iniciar produção jurídica",
      ),
    onSuccess: () =>
      queryClient.invalidateQueries({
        queryKey: ["controladoria", "tarefas", pastaId],
      }),
  });
}
