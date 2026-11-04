import { useMutation, useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import { useRecarregarEquipe } from "./candidatos";

export type NovaEntrevista =
  paths["/v1/candidatos/{id}/entrevistas"]["post"]["requestBody"]["content"]["application/json"];

export function useAgendar(candidatoId: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (body: NovaEntrevista) =>
      exigir(
        await cliente.POST("/v1/candidatos/{id}/entrevistas", {
          params: { path: { id: candidatoId } },
          body,
        }),
        "agendar a entrevista",
      ),
    onSuccess: recarregar,
  });
}

export function useGravarTranscricao(id: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (transcricao: string) =>
      exigir(
        await cliente.POST("/v1/entrevistas/{id}/transcricao", {
          params: { path: { id } },
          body: { transcricao },
        }),
        "gravar a transcrição",
      ),
    onSuccess: recarregar,
  });
}

export function useAvaliar(id: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async () =>
      exigir(
        await cliente.POST("/v1/entrevistas/{id}/avaliacao", {
          params: { path: { id } },
        }),
        "pedir a avaliação",
      ),
    onSuccess: recarregar,
  });
}

export function useConvidar(id: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (template: string) =>
      exigir(
        await cliente.POST("/v1/entrevistas/{id}/convite", {
          params: { path: { id } },
          body: { template },
        }),
        "enviar o convite",
      ),
    onSuccess: recarregar,
  });
}

export function useTemplatesAprovados() {
  return useQuery({
    queryKey: ["entrevistas", "templates"],
    queryFn: async () => {
      const pagina = exigir(await cliente.GET("/v1/templates"), "listar templates");
      return pagina.itens.filter((t) => t.situacao === "aprovado");
    },
  });
}
