import { queryOptions, useMutation, useQueryClient, type QueryClient } from "@tanstack/react-query";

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

// quem entra (ou sai) não deixa nada para o próximo: o que a página leu e os envios parados vão embora.
// Vale também quando a sessão expirou sozinha, porque a limpeza é feita ao entrar
export function trocarDePessoa(queryClient: QueryClient, eu: Eu | null) {
  queryClient.setQueryData(opcoesSessao.queryKey, eu);
  queryClient.removeQueries({ predicate: (consulta) => consulta.queryKey[0] !== "sessao" });
  queryClient.getMutationCache().clear();
}

// spec 058 parte B: só o usuário (sem senha) ou o login antigo, com e-mail e senha
export type Credenciais = { usuario: string } | { email: string; senha: string };

async function entrar(credenciais: Credenciais): Promise<Eu> {
  const corpo =
    "usuario" in credenciais
      ? { usuario: credenciais.usuario.trim() }
      : { email: credenciais.email.trim(), senha: credenciais.senha };
  return exigir(await cliente.POST("/v1/sessao", { body: corpo }), "entrar");
}

export function useEntrar() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: entrar,
    // 401 do login é credencial errada, não sessão perdida
    meta: { ignorar401: true },
    onSuccess: (usuario) => trocarDePessoa(queryClient, usuario),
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
      trocarDePessoa(queryClient, null);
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
