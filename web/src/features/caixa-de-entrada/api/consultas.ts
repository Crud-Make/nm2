import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import type { components } from "@/api/esquema";
import { ehStatus, exigir } from "@/api/erro";

import { chaves, INTERVALO_DE_ATUALIZACAO } from "./chaves";

export type Consulta = components["schemas"]["Consulta"];
export type AcaoDaConsulta = NonNullable<Consulta["eventos"][number]["acao"]>;

// sob a chave da conversa: o tempo real que relê a conversa relê as consultas junto
export const chaveDasConsultas = (id: string) => [...chaves.conversa(id), "consultas"] as const;

// a aberta vem primeiro, depois as fechadas, cada uma com os eventos (spec 021, cenário 12)
export function useConsultas(conversaId: string) {
  return useQuery({
    queryKey: chaveDasConsultas(conversaId),
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/conversas/{id}/consultas", { params: { path: { id: conversaId } } }),
        "listar consultas",
      ).itens,
    refetchInterval: INTERVALO_DE_ATUALIZACAO,
  });
}

interface Resposta {
  consultaId: string;
  acao: AcaoDaConsulta;
  texto: string;
}

// a resposta muda a consulta e, no "assumir", o atendimento da conversa: relê a conversa e a lista (cenários 5 e 6)
export function useResponderConsulta(conversaId: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async ({ consultaId, acao, texto }: Resposta) =>
      exigir(
        await cliente.POST("/v1/consultas/{id}/responder", {
          params: { path: { id: consultaId } },
          body: { acao, texto },
        }),
        "responder consulta",
      ),
    onSuccess: () => {
      void queryClient.invalidateQueries({ queryKey: chaves.conversa(conversaId) });
      void queryClient.invalidateQueries({ queryKey: chaves.listas });
    },
    // 409: outra pessoa respondeu antes; relê para mostrar o estado atual
    onError: (erro) => {
      if (ehStatus(erro, 409)) {
        void queryClient.invalidateQueries({ queryKey: chaveDasConsultas(conversaId) });
      }
    },
  });
}
