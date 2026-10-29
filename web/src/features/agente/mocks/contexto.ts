import { HttpResponse } from "msw";

import type { Agente } from "../api/agentes";
import { montarAgente, type EstadoDoPapel } from "./estado";

export interface Contexto {
  estado: EstadoDoPapel[];
  semCanal: boolean;
  latencia: number;
  quem: string;
}

export const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

// {papel} das rotas: o papel do sistema ou o id do agente criado (spec 029)
export const achar = ({ estado }: Contexto, chave: unknown) =>
  estado.find((p) => (p.cadastro === undefined ? p.papel === chave : p.cadastro.id === chave));

export const responder = (ctx: Contexto, p: EstadoDoPapel, status = 200) =>
  HttpResponse.json<Agente>(montarAgente(p, ctx.semCanal), { status });
