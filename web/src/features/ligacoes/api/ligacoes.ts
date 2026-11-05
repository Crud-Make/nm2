import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

export type Ligacao = components["schemas"]["Ligacao"];
export type LigacaoDetalhe = components["schemas"]["LigacaoDetalhe"];
export type Parecer = components["schemas"]["ParecerLigacao"];

const chaves = {
  doContato: (contatoId: string) => ["ligacoes", "contato", contatoId] as const,
  detalhe: (id: string) => ["ligacoes", "detalhe", id] as const,
};

// enquanto alguma está ouvindo, a lista se atualiza sozinha (spec 050, Front)
const INTERVALO_OUVINDO = 5000;

export function useLigacoesDoContato(contatoId: string) {
  return useQuery({
    queryKey: chaves.doContato(contatoId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/contatos/{id}/ligacoes", { params: { path: { id: contatoId } } }),
        "listar ligacoes",
      ),
    refetchInterval: (consulta) =>
      consulta.state.data?.some((l) => l.estado === "ouvindo") ? INTERVALO_OUVINDO : false,
  });
}

export function useLigacao(id: string, ativo: boolean) {
  return useQuery({
    queryKey: chaves.detalhe(id),
    enabled: ativo,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/ligacoes/{id}", { params: { path: { id } } }), "ver ligacao"),
  });
}

export const caminhoDoAudio = (id: string) => `/v1/ligacoes/${id}/audio`;

// a lista do contato e o detalhe mudam juntos
function useRecarregar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: ["ligacoes"] });
}

function formulario(audio: File) {
  const corpo = new FormData();
  corpo.append("audio", audio);
  return corpo;
}

export function useEnviarAudio(contatoId: string) {
  const recarregar = useRecarregar();
  return useMutation({
    // a chave nasce com o arquivo escolhido: repetir o mesmo envio não cria outra ligação
    mutationFn: async ({ audio, chave }: { audio: File; chave: string }) =>
      exigir(
        await cliente.POST("/v1/contatos/{id}/ligacoes", {
          params: { path: { id: contatoId }, header: { "Idempotency-Key": chave } },
          body: { audio },
          bodySerializer: () => formulario(audio),
        }),
        "enviar audio",
      ),
    onSuccess: recarregar,
  });
}

export function useGerarDeNovo() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (id: string) =>
      exigir(
        await cliente.POST("/v1/ligacoes/{id}/reprocessar", { params: { path: { id } } }),
        "reprocessar ligacao",
      ),
    onSettled: recarregar,
  });
}

export function useApagarLigacao() {
  const recarregar = useRecarregar();
  return useMutation({
    mutationFn: async (id: string) => {
      const { response } = await cliente.DELETE("/v1/ligacoes/{id}", { params: { path: { id } } });
      if (!response.ok) exigir({ response }, "apagar ligacao");
    },
    onSuccess: recarregar,
  });
}

// promessa da ligação vira tarefa só quando a pessoa aceita (spec 050, Agente integrado; spec 045)
export function useCriarTarefaDaPromessa() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({
      descricao,
      prazo,
      chave,
    }: {
      descricao: string;
      prazo?: string;
      chave: string;
    }) =>
      exigir(
        await cliente.POST("/v1/tarefas", {
          body: { descricao, prazo },
          params: { header: { "Idempotency-Key": chave } },
        }),
        "criar tarefa",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: ["tarefas"] }),
  });
}
