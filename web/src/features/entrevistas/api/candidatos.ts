import { keepPreviousData, useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { paths } from "@/api/esquema";

import type { DecisaoAssinatura, DecisaoCandidato } from "../rotulos";
import { chaves } from "./chaves";

export type Consulta = NonNullable<paths["/v1/candidatos"]["get"]["parameters"]["query"]>;
export type NovoCandidato =
  paths["/v1/candidatos"]["post"]["requestBody"]["content"]["application/json"];
export type PaginaDeCandidatos =
  paths["/v1/candidatos"]["get"]["responses"]["200"]["content"]["application/json"];

export function useRecarregarEquipe() {
  const queryClient = useQueryClient();
  return () => {
    void queryClient.invalidateQueries({ queryKey: chaves.listas });
    void queryClient.invalidateQueries({ queryKey: chaves.detalhes });
  };
}

export function useCandidatos(consulta: Consulta) {
  return useQuery({
    queryKey: chaves.lista(consulta),
    placeholderData: keepPreviousData,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/candidatos", { params: { query: consulta } }),
        "listar candidatos",
      ),
  });
}

// acompanhar: reconsulta enquanto algo está na fila (avaliação ou convite)
export function useCandidato(id: string, acompanhar = false) {
  return useQuery({
    queryKey: chaves.detalhe(id),
    refetchInterval: acompanhar ? 4000 : false,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/candidatos/{id}", { params: { path: { id } } }),
        "ver candidato",
      ),
  });
}

export function useCadastrar() {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (body: NovoCandidato) =>
      exigir(await cliente.POST("/v1/candidatos", { body }), "cadastrar candidato"),
    onSuccess: recarregar,
  });
}

export function useDecidirAssinatura(id: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (decisao: DecisaoAssinatura) =>
      exigir(
        await cliente.POST("/v1/candidatos/{id}/assinatura", {
          params: { path: { id } },
          body: { decisao },
        }),
        "decidir a assinatura",
      ),
    onSuccess: recarregar,
  });
}

export function useDecidirCandidato(id: string) {
  const recarregar = useRecarregarEquipe();
  return useMutation({
    mutationFn: async (decisao: DecisaoCandidato) =>
      exigir(
        await cliente.POST("/v1/candidatos/{id}/decisao", {
          params: { path: { id } },
          body: { decisao },
        }),
        "decidir o candidato",
      ),
    onSuccess: recarregar,
  });
}

export function usePaginaPublica(token: string) {
  return useQuery({
    queryKey: chaves.publico(token),
    retry: false,
    queryFn: async () =>
      exigir(
        await cliente.GET("/v1/publico/candidato/{token}", {
          params: { path: { token } },
        }),
        "abrir o link",
      ),
  });
}

export function useEnviarFoto(token: string) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (foto: File) =>
      exigir(
        await cliente.POST("/v1/publico/candidato/{token}/foto", {
          params: { path: { token } },
          body: { foto },
          bodySerializer: (corpo) => formulario(corpo.foto),
        }),
        "enviar a foto",
      ),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: chaves.publico(token) }),
  });
}

function formulario(foto: Blob): FormData {
  const dados = new FormData();
  dados.append("foto", foto);
  return dados;
}
