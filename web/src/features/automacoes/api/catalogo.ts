import { useQuery } from "@tanstack/react-query";

import { cliente } from "@/api/cliente";
import { exigir } from "@/api/erro";
import type { components } from "@/api/esquema";

import type { Acao, Condicao, Gatilho } from "./automacoes";
import { chaves } from "./chaves";

export type Alvo = "conversa" | "tarefa";

// o catálogo vem dos registros do Go (spec 055-E3): gatilho, condição ou ação nova aparece sem mexer no front
export type Catalogo = components["schemas"]["CatalogoAutomacao"];
export type CondicaoDoCatalogo = components["schemas"]["CondicaoCatalogoAutomacao"];
export type AcaoDoCatalogo = components["schemas"]["AcaoCatalogoAutomacao"];
export type CampoDaAcao = components["schemas"]["CampoAcaoCatalogoAutomacao"];

export function useCatalogo() {
  return useQuery({
    queryKey: chaves.catalogo,
    staleTime: Infinity,
    queryFn: async () =>
      exigir(await cliente.GET("/v1/automacoes/catalogo"), "ler o catálogo de automações"),
  });
}

export const gatilhosDo = (c: Catalogo, alvo: Alvo) => c.gatilhos.filter((g) => g.alvo === alvo);

export const rotuloDoGatilho = (c: Catalogo | undefined, g: Gatilho) =>
  c?.gatilhos.find((x) => x.chave === g)?.rotulo ?? g;

// os campos de condição que o gatilho aceita, na ordem do registro
export function camposDoGatilho(c: Catalogo, g: Gatilho): CondicaoDoCatalogo[] {
  const aceitos = c.gatilhos.find((x) => x.chave === g)?.condicoes ?? [];
  return c.condicoes.filter((x) => aceitos.includes(x.campo));
}

export const condicaoDo = (c: Catalogo, campo: Condicao["campo"]) =>
  c.condicoes.find((x) => x.campo === campo);

export const acoesDo = (c: Catalogo, alvo: Alvo) =>
  c.acoes.filter((a) => a.alvo === alvo || a.alvo === "ambos");

export const acaoDo = (c: Catalogo, tipo: Acao["tipo"]) => c.acoes.find((a) => a.tipo === tipo);

export const obrigatoriosDo = (c: Catalogo) => (tipo: Acao["tipo"]) =>
  (acaoDo(c, tipo)?.campos ?? []).filter((x) => x.obrigatorio).map((x) => x.nome);

// status e tag saem do nó da regra: sem nó, não há de onde listar as opções (spec 055-E3)
const DO_NO: readonly string[] = ["status", "tag"];

export const AVISO_SEM_NO = "Escolha um espaço, pasta ou lista para usar status ou tags.";

export const camposDoNo = (c: Catalogo, tipo: Acao["tipo"]) =>
  (acaoDo(c, tipo)?.campos ?? []).filter((x) => DO_NO.includes(x.tipo)).map((x) => x.nome);

export const condicaoDoNo = (c: Catalogo, campo: Condicao["campo"]) =>
  DO_NO.includes(condicaoDo(c, campo)?.valor ?? "");
