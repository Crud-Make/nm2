import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import {
  cleanup,
  fireEvent,
  render,
  screen,
  within,
} from "@testing-library/react";
import { delay, http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { Consulta } from "../../api/consultas";
import { ConsultaDaConversa } from "./consulta-da-conversa";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => {
  cleanup();
  servidor.resetHandlers();
});
afterAll(() => servidor.close());

const ABERTA: Consulta = {
  id: "q-1",
  conversaId: "c-maria",
  status: "aguardando_equipe",
  tipo: "agendamento",
  titulo: "Remarcar para sexta",
  situacao: "A cliente não pode na quinta.",
  falta: "Saber se sexta às 10:00 está livre.",
  origem: "agente",
  falas: [
    {
      autor: "cliente",
      texto: "Pode ser sexta?",
      enviadaEm: "2026-10-29T12:00:00Z",
    },
  ],
  cobrancas: 0,
  abertaEm: "2026-10-29T12:00:00Z",
  eventos: [
    { tipo: "aberta", quem: "agente", criadoEm: "2026-10-29T12:00:00Z" },
  ],
};

const FECHADA: Consulta = {
  ...ABERTA,
  id: "q-0",
  status: "resolvida",
  titulo: "Aceitar contrato em foto",
  fechadaEm: "2026-10-28T12:00:00Z",
  eventos: [
    {
      tipo: "respondida",
      quem: "equipe",
      usuarioNome: "Dr. Paulo",
      acao: "resolvi",
      texto: "A foto serve.",
      criadoEm: "2026-10-28T12:00:00Z",
    },
  ],
};

function servir(
  lista: () => Consulta[],
  responder?: (corpo: unknown) => Promise<Response>,
) {
  servidor.use(
    http.get("*/v1/conversas/:id/consultas", () =>
      HttpResponse.json({ itens: lista() }),
    ),
    http.post("*/v1/consultas/:id/responder", async ({ request }) =>
      (responder ?? (async () => HttpResponse.json(ABERTA)))(
        await request.json(),
      ),
    ),
  );
}

function montar() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  });
  render(
    <QueryClientProvider client={queryClient}>
      <ConsultaDaConversa conversaId="c-maria" />
    </QueryClientProvider>,
  );
}

const faixa = () =>
  within(screen.getByRole("region", { name: "Consulta à equipe" }));

async function escolherEEnviar(acao: string, texto: string) {
  fireEvent.click(await screen.findByRole("radio", { name: acao }));
  fireEvent.change(screen.getByRole("textbox"), { target: { value: texto } });
  fireEvent.click(screen.getByRole("button", { name: "Enviar resposta" }));
}

describe("faixa da consulta (spec 021, cenário 12)", () => {
  it("mostra o pedido, o que acontece, o que falta e as falas", async () => {
    servir(() => [ABERTA]);
    montar();
    expect(
      await screen.findByText("O atendimento automático pediu ajuda"),
    ).toBeTruthy();
    expect(faixa().getByText("Remarcar para sexta")).toBeTruthy();
    expect(faixa().getByText("A cliente não pode na quinta.")).toBeTruthy();
    expect(
      faixa().getByText("Saber se sexta às 10:00 está livre."),
    ).toBeTruthy();
    expect(faixa().getByText("Pode ser sexta?")).toBeTruthy();
    expect(document.body.textContent).not.toMatch(/\bIA\b/);
  });

  it("sem consulta: nada aparece", async () => {
    servir(() => []);
    montar();
    await screen.findByText("Lendo a consulta à equipe");
    await delay(20);
    expect(screen.queryByText("Lendo a consulta à equipe")).toBeNull();
    expect(screen.queryByRole("region")).toBeNull();
  });

  it("erro com tentar de novo", async () => {
    let falhar = true;
    servidor.use(
      http.get("*/v1/conversas/:id/consultas", () =>
        falhar
          ? new HttpResponse(null, { status: 503 })
          : HttpResponse.json({ itens: [ABERTA] }),
      ),
    );
    montar();
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Não foi possível ler a consulta à equipe.",
    );
    falhar = false;
    fireEvent.click(screen.getByRole("button", { name: "Tentar de novo" }));
    expect(await screen.findByText("Remarcar para sexta")).toBeTruthy();
  });

  it("histórico recolhido com quem respondeu e a ação", async () => {
    servir(() => [ABERTA, FECHADA]);
    montar();
    const resumo = await screen.findByText("Consultas anteriores (1)");
    expect(resumo.closest("details")?.open).toBe(false);
    expect(faixa().getByText("Dr. Paulo · Resolvi")).toBeTruthy();
    expect(faixa().getByText(/A foto serve\./)).toBeTruthy();
  });
});

describe("responder a consulta (cenário 5)", () => {
  it("nenhuma resposta vem marcada e sem texto não envia", async () => {
    servir(() => [ABERTA]);
    montar();
    const opcoes = await screen.findAllByRole("radio");
    expect(opcoes.map((o) => o.getAttribute("value"))).toEqual([
      "resolvi",
      "preciso_do_cliente",
      "assumir",
    ]);
    expect(opcoes.some((o) => o instanceof HTMLInputElement && o.checked)).toBe(
      false,
    );
    expect(
      screen.queryByRole("button", { name: "Enviar resposta" }),
    ).toBeNull();
    fireEvent.click(screen.getByRole("radio", { name: "Resolvi" }));
    const enviar = screen.getByRole("button", { name: "Enviar resposta" });
    expect(enviar.hasAttribute("disabled")).toBe(true);
    fireEvent.change(screen.getByLabelText("O que dizer ao cliente"), {
      target: { value: "  " },
    });
    expect(enviar.hasAttribute("disabled")).toBe(true);
  });

  it("envia ação e texto aparado, mostra Enviando e relê", async () => {
    let corpo: unknown;
    let respondida = false;
    servir(
      () => (respondida ? [{ ...ABERTA, status: "resolvida" }] : [ABERTA]),
      async (recebido) => {
        corpo = recebido;
        await delay(20);
        respondida = true;
        return HttpResponse.json({ ...ABERTA, status: "resolvida" });
      },
    );
    montar();
    await escolherEEnviar("Preciso de informação do cliente", "  Peça o RG  ");
    expect(
      (await screen.findByRole("button", { name: "Enviando…" })).hasAttribute(
        "disabled",
      ),
    ).toBe(true);
    expect(await screen.findByText("Consultas anteriores (1)")).toBeTruthy();
    expect(corpo).toEqual({ acao: "preciso_do_cliente", texto: "Peça o RG" });
    expect(screen.queryByRole("radio")).toBeNull();
  });

  it("acima de 4000 caracteres não envia", async () => {
    servir(() => [ABERTA]);
    montar();
    fireEvent.click(
      await screen.findByRole("radio", { name: "Assumir a conversa" }),
    );
    fireEvent.change(screen.getByRole("textbox"), {
      target: { value: "a".repeat(4001) },
    });
    expect(
      screen.getByText("1 caracteres acima do limite de 4000"),
    ).toBeTruthy();
    expect(
      screen
        .getByRole("button", { name: "Enviar resposta" })
        .hasAttribute("disabled"),
    ).toBe(true);
  });

  it("falha comum: erro perto do campo e a consulta continua", async () => {
    servir(
      () => [ABERTA],
      async () => new HttpResponse(null, { status: 503 }),
    );
    montar();
    await escolherEEnviar("Resolvi", "Pode sexta");
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Não foi possível enviar a resposta. Tente de novo.",
    );
    expect(screen.getByRole("radio", { name: "Resolvi" })).toBeTruthy();
  });
});

describe("respondida por outro (cenário 6)", () => {
  it("409: já respondida por outro, relê e avisa", async () => {
    let lidas = 0;
    const respondidaPorOutro: Consulta = {
      ...ABERTA,
      status: "assumida",
      eventos: FECHADA.eventos,
    };
    servir(
      () => {
        lidas += 1;
        return lidas === 1 ? [ABERTA] : [respondidaPorOutro];
      },
      async () =>
        HttpResponse.json(
          { status: 409, title: "ja respondida" },
          { status: 409 },
        ),
    );
    montar();
    await escolherEEnviar("Resolvi", "Pode sexta");
    expect((await screen.findByRole("alert")).textContent).toContain(
      "Outra pessoa já respondeu esta consulta.",
    );
    expect(await screen.findByText("Conversa assumida")).toBeTruthy();
    expect(lidas).toBe(2);
    expect(screen.queryByRole("radio")).toBeNull();
  });

  it("409 de conversa assumida por outro: avisa sem dizer que a consulta foi respondida", async () => {
    servir(
      () => [ABERTA],
      async () =>
        HttpResponse.json(
          {
            status: 409,
            title: "a conversa ja foi assumida por outro atendente",
          },
          { status: 409 },
        ),
    );
    montar();
    await escolherEEnviar("Assumir a conversa", "Vou ligar para ela");
    const aviso = await screen.findByRole("alert");
    expect(aviso.textContent).toBe("Outra pessoa já assumiu esta conversa.");
    expect(screen.getByText("Remarcar para sexta")).toBeTruthy();
  });
});

describe("esperando o cliente (cenário 8)", () => {
  it("mostra o pedido da equipe e não oferece as respostas", async () => {
    const esperando: Consulta = {
      ...ABERTA,
      status: "aguardando_cliente",
      eventos: [
        {
          tipo: "respondida",
          quem: "equipe",
          usuarioNome: "Ana Lima",
          acao: "preciso_do_cliente",
          texto: "Qual horário na sexta?",
          criadoEm: "2026-10-29T13:00:00Z",
        },
      ],
    };
    servir(() => [esperando]);
    montar();
    expect(await screen.findByText("Esperando o cliente")).toBeTruthy();
    expect(
      screen.getByText("Ana Lima pediu: Qual horário na sexta?"),
    ).toBeTruthy();
    expect(screen.queryByRole("radio")).toBeNull();
  });
});

describe("encerrada pelo agente (cenário 11)", () => {
  it("o histórico mostra Encerrada pelo atendimento automático com o motivo", async () => {
    const encerrada: Consulta = {
      ...FECHADA,
      status: "cancelada",
      eventos: [
        {
          tipo: "fechada",
          quem: "agente",
          texto: "O cliente achou o horário sozinho.",
          criadoEm: "2026-10-28T12:00:00Z",
        },
      ],
    };
    servir(() => [encerrada]);
    montar();
    expect(
      await screen.findByText("Encerrada pelo atendimento automático"),
    ).toBeTruthy();
    expect(faixa().getByText("Atendimento automático")).toBeTruthy();
    expect(
      faixa().getByText(/O cliente achou o horário sozinho\./),
    ).toBeTruthy();
  });

  it("falas no mesmo instante aparecem todas", async () => {
    const instante = "2026-10-29T12:00:00Z";
    const falas: Consulta["falas"] = [
      { autor: "cliente", texto: "Oi", enviadaEm: instante },
      { autor: "cliente", texto: "Pode ser sexta?", enviadaEm: instante },
    ];
    servir(() => [{ ...ABERTA, falas }]);
    montar();
    expect(await screen.findByText("Oi")).toBeTruthy();
    expect(screen.getByText("Pode ser sexta?")).toBeTruthy();
  });
});
