import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ErroDaApi, exigir } from "@/api/erro";
import type { components, paths } from "@/api/esquema";

export type Horario = components["schemas"]["HorarioAgendar"];
export type Link =
  paths["/v1/publico/agendar/{token}"]["get"]["responses"]["200"]["content"]["application/json"];
export type Modalidade = "presencial" | "telefone";

// o que a tela distingue; inexistente e de outro escritório chegam iguais (404)
export type ErroDoLink = "link_invalido" | "expirado" | "ja_usado" | "horario_ocupado" | "falha";

export function erroDoLink(erro: unknown): ErroDoLink {
  if (!(erro instanceof ErroDaApi)) return "falha";
  if (erro.status === 404) return "link_invalido";
  if (erro.status === 410) return "expirado";
  if (erro.status === 409 && erro.titulo === "ja_usado") return "ja_usado";
  if (erro.status === 409) return "horario_ocupado";
  return "falha";
}

export function opcoesDoLink(token: string) {
  return queryOptions({
    queryKey: ["agendar", token],
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/publico/agendar/{token}", { params: { path: { token } } }),
        "ver link de agendamento",
      ),
    // 404/410 não melhoram tentando de novo
    retry: false,
  });
}

export function useReservar(token: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (escolha: { inicio: string; modalidade: Modalidade }) =>
      exigir(
        await cliente.POST("/v1/publico/agendar/{token}", {
          params: { path: { token } },
          body: escolha,
        }),
        "reservar horario",
      ),
    // horário tomado por outra pessoa: a lista volta atualizada
    onError: (erro) => {
      if (erroDoLink(erro) === "horario_ocupado") {
        void queryClient.invalidateQueries({ queryKey: ["agendar", token] });
      }
    },
  });
}
