import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

// mesma chave da sessão (feature login): salvar aqui atualiza o menu na hora
const SESSAO = ["sessao"] as const;

export function useEu() {
  return useQuery({
    queryKey: SESSAO,
    queryFn: async () => exigir(await cliente.GET("/v1/eu"), "ler sessão"),
  });
}

function useAoMudar() {
  const queryClient = useQueryClient();
  return () => queryClient.invalidateQueries({ queryKey: SESSAO });
}

function emFormulario(corpo: { arquivo: Blob }) {
  const dados = new FormData();
  dados.append("arquivo", corpo.arquivo);
  return dados;
}

export function useSalvarNome() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (nome: string) =>
      exigir(await cliente.PATCH("/v1/eu", { body: { nome } }), "salvar nome"),
    onSuccess: aoMudar,
  });
}

export function useEnviarFoto() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigir(
        await cliente.PUT("/v1/eu/foto", {
          body: { arquivo },
          bodySerializer: emFormulario,
        }),
        "enviar foto",
      ),
    onSuccess: aoMudar,
  });
}

export function useRemoverFoto() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async () => exigir(await cliente.DELETE("/v1/eu/foto"), "remover foto"),
    onSuccess: aoMudar,
  });
}

export type IdDoAvatar = components["schemas"]["AvatarDaPessoa"];

// spec 097, item 5: null tira o avatar (volta para foto ou iniciais)
export function useTrocarAvatar() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (avatar: IdDoAvatar | null) => {
      // 204 sem corpo: só o status diz se gravou
      const resultado = await cliente.PUT("/v1/eu/avatar", { body: { avatar } });
      if (!resultado.response.ok) exigir(resultado, "trocar avatar");
    },
    onSuccess: aoMudar,
  });
}

export function useSalvarEscritorio() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (nome: string) =>
      exigir(await cliente.PATCH("/v1/escritorio", { body: { nome } }), "salvar escritório"),
    onSuccess: aoMudar,
  });
}

export function useEnviarLogo() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async (arquivo: File) =>
      exigir(
        await cliente.PUT("/v1/escritorio/logo", {
          body: { arquivo },
          bodySerializer: emFormulario,
        }),
        "enviar logo",
      ),
    onSuccess: aoMudar,
  });
}

export function useRemoverLogo() {
  const aoMudar = useAoMudar();
  return useMutation({
    mutationFn: async () => exigir(await cliente.DELETE("/v1/escritorio/logo"), "remover logo"),
    onSuccess: aoMudar,
  });
}

export function useTrocarSenha() {
  return useMutation({
    mutationFn: async (corpo: { senhaAtual: string; senhaNova: string }) =>
      exigir(await cliente.POST("/v1/eu/senha", { body: corpo }), "trocar senha"),
  });
}
