import { delay, http, HttpResponse } from "msw";

import { termoUtil, type ContatoDaLista } from "../api/contatos";

interface Opcoes {
  contatos?: ContatoDaLista[];
  latencia?: number;
}

const problema = (status: number, title: string) =>
  HttpResponse.json({ status, title }, { status });

const semAcento = (s: string) => s.normalize("NFD").replace(/\p{M}/gu, "").toLowerCase();

function acha(c: ContatoDaLista, busca: string) {
  const digitos = busca.replace(/\D/g, "");
  if (digitos.length >= 2 && c.telefone?.includes(digitos)) return true;
  return semAcento(c.nome).includes(semAcento(busca));
}

// exemplo do modo mock, com cara de exemplo
export const contatosDeExemplo: ContatoDaLista[] = [
  {
    id: "0199a1f0-0000-7000-8000-000000000c01",
    nome: "Exemplo: Maria Souza",
    canal: "whatsapp",
    telefone: "5532900000001",
    etiquetas: ["exemplo"],
    etapa: "Primeiro contato",
    ultimaAtividade: new Date().toISOString(),
    conversaId: "0199a1f0-0000-7000-8000-000000000d01",
    bloqueado: false,
  },
  {
    id: "0199a1f0-0000-7000-8000-000000000c02",
    nome: "",
    canal: "instagram",
    etiquetas: [],
    ultimaAtividade: "2026-11-01T12:00:00Z",
    bloqueado: true,
  },
];

// paginação por posição: o cursor é o índice do próximo item
export function criarHandlersDeContatos({
  contatos = contatosDeExemplo,
  latencia = 0,
}: Opcoes = {}) {
  return [
    http.get("*/v1/contatos/lista", async ({ request }) => {
      await delay(latencia);
      const query = new URL(request.url).searchParams;
      const busca = query.get("busca");
      if (busca !== null && termoUtil(busca) === undefined) return problema(400, "busca curta");
      const inicio = Number(query.get("cursor") ?? "0");
      const limite = Number(query.get("limite") ?? "50");
      const lista = busca === null ? contatos : contatos.filter((c) => acha(c, busca));
      const fim = inicio + limite;
      return HttpResponse.json({
        itens: lista.slice(inicio, fim),
        proximo: fim < lista.length ? String(fim) : undefined,
      });
    }),
  ];
}
