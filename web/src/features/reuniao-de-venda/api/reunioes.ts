import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Reuniao = components["schemas"]["ReuniaoVenda"];
export type Analise = components["schemas"]["AnaliseReuniaoVenda"];

const chave = (contatoId: string) => ["reunioes-venda", contatoId];

export function useReunioes(contatoId: string) {
  return useQuery({
    queryKey: chave(contatoId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos/{id}/reunioes-venda", {
          params: { path: { id: contatoId } },
        }),
        "listar as reuniões de venda",
      ),
  });
}

function useRecarregar(contatoId: string) {
  const qc = useQueryClient();
  return () => void qc.invalidateQueries({ queryKey: chave(contatoId) });
}

export function useCriarReuniao(contatoId: string) {
  const recarregar = useRecarregar(contatoId);
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/contatos/{id}/reunioes-venda", {
          params: { path: { id: contatoId } },
          body: { titulo: "Reunião de venda" },
        }),
        "criar a reunião",
      ),
    onSuccess: recarregar,
  });
}

// grava a transcrição e já pede a análise: a pessoa só cola o texto
export function useAnalisar(contatoId: string, id: string) {
  const recarregar = useRecarregar(contatoId);
  return useMutation({
    mutationFn: async (transcricao: string) => {
      exigir(
        await cliente.POST("/v1/reunioes-venda/{id}/transcricao", {
          params: { path: { id } },
          body: { transcricao },
        }),
        "gravar a transcrição",
      );
      return exigir(
        await cliente.POST("/v1/reunioes-venda/{id}/analise", { params: { path: { id } } }),
        "gerar a análise",
      );
    },
    onSuccess: recarregar,
  });
}

export function useCriarTarefas(contatoId: string, id: string) {
  const recarregar = useRecarregar(contatoId);
  return useMutation({
    mutationFn: async (indices: number[]) =>
      exigir(
        await cliente.POST("/v1/reunioes-venda/{id}/tarefas", {
          params: { path: { id } },
          body: { indices },
        }),
        "criar as tarefas",
      ),
    onSuccess: recarregar,
  });
}

// chave temporária do Soniox (decisão 030): 503 = SONIOX_API_KEY vazia no servidor
export async function pedirChaveAoVivo(id: string) {
  return exigir(
    await cliente.POST("/v1/reunioes-venda/{id}/chave-transcricao", { params: { path: { id } } }),
    "abrir a transcrição ao vivo",
  );
}

export function useGravarTranscricao(contatoId: string, id: string) {
  const recarregar = useRecarregar(contatoId);
  return useMutation({
    mutationFn: async (transcricao: string) =>
      exigir(
        await cliente.POST("/v1/reunioes-venda/{id}/transcricao", {
          params: { path: { id } },
          body: { transcricao },
        }),
        "gravar a transcrição",
      ),
    onSuccess: recarregar,
  });
}
