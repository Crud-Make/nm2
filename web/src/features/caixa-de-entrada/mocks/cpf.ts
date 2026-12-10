import { delay, http, HttpResponse } from "msw";

import type { ConversaResumo } from "@/api/tipos";

import { cpfValido, soDigitos } from "../regras/cpf";

function cpfDoCorpo(corpo: unknown): string | undefined {
  return typeof corpo === "object" &&
    corpo !== null &&
    "cpf" in corpo &&
    typeof corpo.cpf === "string"
    ? corpo.cpf
    : undefined;
}

interface Opcoes {
  conversas: ConversaResumo[];
  latencia: number;
}

// como o servidor: confere os dígitos e guarda só o final em todas as conversas do contato
export function handlersDeCpf({ conversas, latencia }: Opcoes) {
  return [
    http.put("*/v1/contatos/:id/cpf", async ({ params, request }) => {
      await delay(latencia);
      const doContato = conversas.filter((c) => c.contato.id === params.id);
      if (doContato.length === 0) {
        return HttpResponse.json(
          { status: 404, title: "contato nao encontrado" },
          { status: 404 },
        );
      }
      const cpf = cpfDoCorpo(await request.json());
      if (cpf === undefined || !cpfValido(cpf)) {
        return HttpResponse.json(
          { status: 400, title: "cpf: invalido" },
          { status: 400 },
        );
      }
      const cpfFinal = soDigitos(cpf).slice(-2);
      for (const conversa of doContato) conversa.contato.cpfFinal = cpfFinal;
      return HttpResponse.json({ cpfFinal });
    }),
  ];
}
