import { http, HttpResponse } from "msw";

import type { Eu } from "@/api/tipos";

// spec 058 parte B: no mock, o nome da lista LOGIN_SO_USUARIO
export const usuarioDeLoginDeExemplo = "thiago";

export const credenciaisDeExemplo = {
  email: "ana.lima@escritorio.adv.br",
  senha: "senha-de-exemplo",
};

export const usuarioDeExemplo: Eu = {
  id: "0199a1f0-0000-7000-8000-000000000001",
  nome: "Ana Lima",
  email: credenciaisDeExemplo.email,
  papel: "atendente",
  areas: [],
  escritorio: { id: "0199a1f0-0000-7000-8000-0000000000e1", nome: "Novaes Machado" },
};

function credenciaisCertas(corpo: unknown): boolean {
  if (typeof corpo !== "object" || corpo === null) return false;
  const { usuario, email, senha } = corpo as Record<string, unknown>;
  if (usuario !== undefined) {
    return typeof usuario === "string" && usuario.trim().toLowerCase() === usuarioDeLoginDeExemplo;
  }
  // sem e-mail, vale o e-mail padrão do servidor (spec 058); no mock, o da Ana
  const emailUsado = email === undefined ? credenciaisDeExemplo.email : email;
  return (
    typeof emailUsado === "string" &&
    emailUsado.trim().toLowerCase() === credenciaisDeExemplo.email &&
    senha === credenciaisDeExemplo.senha
  );
}

// cada chamada cria a própria sessão: testes não vazam estado um para o outro
export function criarHandlersDeSessao(logadoDeInicio = false) {
  let logado = logadoDeInicio;
  return [
    http.get("*/v1/eu", () =>
      logado ? HttpResponse.json(usuarioDeExemplo) : new HttpResponse(null, { status: 401 }),
    ),
    http.post("*/v1/sessao", async ({ request }) => {
      if (!credenciaisCertas(await request.json())) {
        return HttpResponse.json({ status: 401, title: "credenciais invalidas" }, { status: 401 });
      }
      logado = true;
      return HttpResponse.json(usuarioDeExemplo);
    }),
    http.delete("*/v1/sessao", () => {
      logado = false;
      return new HttpResponse(null, { status: 204 });
    }),
  ];
}
