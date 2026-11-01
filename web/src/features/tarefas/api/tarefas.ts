import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import type { StatusTarefa } from "../rotulos";

export type Consulta = NonNullable<paths["/v1/tarefas"]["get"]["parameters"]["query"]>;
export type NovaTarefa = paths["/v1/tarefas"]["post"]["requestBody"]["content"]["application/json"];
export type EdicaoTarefa =
  paths["/v1/tarefas/{id}"]["patch"]["requestBody"]["content"]["application/json"];

export const chaves = {
  raiz: ["tarefas"] as const,
  lista: (filtros: Consulta) => ["tarefas", "lista", filtros] as const,
  observacoes: (id: string) => ["tarefas", "observacoes", id] as const,
  equipe: ["tarefas", "equipe"] as const,
  clientes: (busca: string) => ["tarefas", "clientes", busca] as const,
  processos: (busca: string) => ["tarefas", "processos", busca] as const,
};

function useInvalidar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: chaves.raiz });
}

export function useTarefas(filtros: Consulta) {
  return useQuery({
    queryKey: chaves.lista(filtros),
    queryFn: async () =>
      exigir(await cliente.GET("/v1/tarefas", { params: { query: filtros } }), "listar tarefas"),
    placeholderData: keepPreviousData,
  });
}

export function useEquipe() {
  return useQuery({
    queryKey: chaves.equipe,
    queryFn: async () => exigir(await cliente.GET("/v1/usuarios"), "listar equipe"),
    select: (resposta) => resposta.itens,
  });
}

export function useClientes(busca: string) {
  return useQuery({
    queryKey: chaves.clientes(busca),
    enabled: busca !== "",
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/clientes", { params: { query: { busca, porPagina: 8 } } }),
        "buscar clientes",
      ),
    select: (pagina) => pagina.itens,
  });
}

export function useProcessos(busca: string) {
  return useQuery({
    queryKey: chaves.processos(busca),
    enabled: busca !== "",
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/processos", { params: { query: { busca } } }),
        "buscar processos",
      ),
    select: (pagina) => pagina.itens.slice(0, 8),
  });
}

// a mesma chave numa nova tentativa devolve a mesma tarefa (cenário 6)
export function useCriarTarefa() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ nova, chave }: { nova: NovaTarefa; chave: string }) =>
      exigir(
        await cliente.POST("/v1/tarefas", {
          body: nova,
          params: { header: { "Idempotency-Key": chave } },
        }),
        "criar tarefa",
      ),
    onSuccess: aoMudar,
  });
}

export function useEditarTarefa() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, edicao }: { id: string; edicao: EdicaoTarefa }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", { params: { path: { id } }, body: edicao }),
        "editar tarefa",
      ),
    onSuccess: aoMudar,
  });
}

export function useMudarStatus() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, status }: { id: string; status: StatusTarefa }) =>
      exigir(
        await cliente.PUT("/v1/tarefas/{id}/status", {
          params: { path: { id } },
          body: { status },
        }),
        "mudar status da tarefa",
      ),
    onSuccess: aoMudar,
  });
}

export function useAlternarAjuda() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async ({ id, precisaAjuda }: { id: string; precisaAjuda: boolean }) =>
      exigir(
        await cliente.PATCH("/v1/tarefas/{id}", {
          params: { path: { id } },
          body: { precisaAjuda },
        }),
        "pedir ajuda",
      ),
    onSuccess: aoMudar,
  });
}

export function useApagarTarefa() {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { error, response } = await cliente.DELETE("/v1/tarefas/{id}", {
        params: { path: { id } },
      });
      if (!response.ok) throw new ErroDaApi(response.status, tituloDe(error), "apagar tarefa");
    },
    onSuccess: aoMudar,
  });
}

function tituloDe(erro: unknown): string | undefined {
  if (typeof erro === "object" && erro !== null && "title" in erro) {
    return typeof erro.title === "string" ? erro.title : undefined;
  }
  return undefined;
}

export function useObservacoes(id: string, aberto: boolean) {
  return useQuery({
    queryKey: chaves.observacoes(id),
    enabled: aberto,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/tarefas/{id}/observacoes", { params: { path: { id } } }),
        "listar observações",
      ),
  });
}

export function useCriarObservacao(id: string) {
  const aoMudar = useInvalidar();
  return useMutation({
    mutationFn: async (texto: string) =>
      exigir(
        await cliente.POST("/v1/tarefas/{id}/observacoes", {
          params: { path: { id } },
          body: { texto },
        }),
        "adicionar observação",
      ),
    onSuccess: aoMudar,
  });
}
