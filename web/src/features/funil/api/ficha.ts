import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

type Json<T> = T extends { content: { "application/json": infer C } }
  ? C
  : never;

export type Mensagem = Json<
  paths["/v1/conversas/{id}/mensagens"]["get"]["responses"]["200"]
>["itens"][number];
export type TipoDeArquivo = NonNullable<
  paths["/v1/conversas/{id}/arquivos"]["get"]["parameters"]["query"]
>["tipo"];
export type Arquivo = Json<
  paths["/v1/conversas/{id}/arquivos"]["get"]["responses"]["200"]
>["itens"][number];
export type Tarefa = Json<
  paths["/v1/tarefas"]["get"]["responses"]["200"]
>["itens"][number];
export type ReuniaoVenda = Json<
  paths["/v1/contatos/{id}/reunioes-venda"]["get"]["responses"]["200"]
>[number];

// as 50 mais recentes; a conversa inteira fica na caixa
export function useMensagens(conversaId: string | undefined) {
  return useQuery({
    queryKey: ["funil", "ficha", "mensagens", conversaId],
    enabled: conversaId !== undefined,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conversas/{id}/mensagens", {
          params: { path: { id: conversaId ?? "" } },
        }),
        "ver as mensagens",
      ).itens,
  });
}

export function useArquivos(
  conversaId: string | undefined,
  tipo: TipoDeArquivo,
) {
  return useQuery({
    queryKey: ["funil", "ficha", "arquivos", conversaId, tipo],
    enabled: conversaId !== undefined,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conversas/{id}/arquivos", {
          params: { path: { id: conversaId ?? "" }, query: { tipo } },
        }),
        "ver os arquivos",
      ).itens,
  });
}

export function useTarefasDoContato(contatoId: string) {
  return useQuery({
    queryKey: ["funil", "ficha", "tarefas", contatoId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/tarefas", { params: { query: { contatoId } } }),
        "ver as tarefas",
      ),
  });
}

// o BANT vem da última reunião de venda analisada
export function useReunioesDoContato(contatoId: string) {
  return useQuery({
    queryKey: ["funil", "ficha", "reunioes", contatoId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos/{id}/reunioes-venda", {
          params: { path: { id: contatoId } },
        }),
        "ver as reuniões",
      ),
  });
}

export function useHistoricoEtapas(contatoId: string) {
  return useQuery({
    queryKey: ["funil", "ficha", "historico-etapas", contatoId],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos/{id}/historico-etapas", {
          params: { path: { id: contatoId } },
        }),
        "ver o histórico de etapas",
      ).itens,
  });
}

export type TrocaDeEtapa = NonNullable<
  ReturnType<typeof useHistoricoEtapas>["data"]
>[number];
