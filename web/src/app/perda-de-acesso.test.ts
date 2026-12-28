import { QueryCache, QueryClient } from "@tanstack/react-query";
import { expect, it } from "vitest";

import { ErroDaApi } from "@/api/erro";

import { esquecerSemAcesso } from "./perda-de-acesso";

it.each([
  ["sem acesso", new ErroDaApi(403, undefined, "ler"), undefined],
  ["item apagado", new ErroDaApi(404, undefined, "ler"), undefined],
  ["servidor fora", new ErroDaApi(503, undefined, "ler"), "conversa"],
  ["sem internet", new TypeError("Failed to fetch"), "conversa"],
])("%s: o que fica do conteúdo já aberto", async (_nome, erro, fica) => {
  const cliente = new QueryClient({
    queryCache: new QueryCache({ onError: esquecerSemAcesso }),
    defaultOptions: { queries: { retry: false } },
  });
  const chave = ["conversa", "1"];
  await cliente.fetchQuery({ queryKey: chave, queryFn: () => "conversa" });
  await cliente
    .fetchQuery({ queryKey: chave, queryFn: () => Promise.reject(erro) })
    .catch(() => undefined);
  expect(cliente.getQueryData(chave)).toBe(fica);
  expect(cliente.getQueryState(chave)?.status).toBe("error");
});
