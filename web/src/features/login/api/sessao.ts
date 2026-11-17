import { queryOptions, useMutation, useQueryClient } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { ehStatus, exigir } from "@/api/erro";
import type { Eu } from "@/api/tipos";

import { mostrarAviso } from "../aviso";

// 401 aqui é "ninguém logado", não erro: a rota decide mandar para o login
async function buscarEu(): Promise<Eu | null> {
  const resultado = await cliente.GET("/v1/eu");
  if (resultado.response.status === 401) {
    return null;
  }
  return exigir(resultado, "consultar sessao");
}

export const opcoesSessao = queryOptions({ queryKey: ["sessao"], queryFn: buscarEu });

interface Credenciais {
  // sem e-mail, o servidor usa o LOGIN_RAPIDO_EMAIL (spec 058)
  email?: string;
  senha: string;
}

async function entrar({ email, senha }: Credenciais): Promise<Eu> {
  const emailLimpo = email?.trim();
  const corpo = emailLimpo ? { email: emailLimpo, senha } : { senha };
  return exigir(await cliente.POST("/v1/sessao", { body: corpo }), "entrar");
}

export function useEntrar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: entrar,
    // 401 do login é senha errada, não sessão perdida
    meta: { ignorar401: true },
    onSuccess: (usuario) => queryClient.setQueryData(opcoesSessao.queryKey, usuario),
  });
}

async function sair(): Promise<void> {
  const { response } = await cliente.DELETE("/v1/sessao");
  // 401 é sessão que já tinha acabado: para a tela, o resultado é o mesmo
  if (!response.ok && response.status !== 401) {
    throw new Error(`sair: status ${response.status}`);
  }
}

export function useSair() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: sair,
    onSuccess: () => {
      mostrarAviso({ titulo: "Até logo!", descricao: "Você saiu do sistema." });
      queryClient.setQueryData(opcoesSessao.queryKey, null);
      queryClient.removeQueries({ predicate: (consulta) => consulta.queryKey[0] !== "sessao" });
    },
    onError: () => {
      mostrarAviso({
        titulo: "Erro ao sair",
        descricao: "Não foi possível sair agora. Tente de novo.",
        erro: true,
      });
    },
  });
}

export function credenciaisInvalidas(erro: Error | null): boolean {
  return ehStatus(erro, 401);
}
