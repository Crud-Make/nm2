import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen, within } from "@testing-library/react";
import { setupServer } from "msw/node";
import { useState } from "react";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { BuscaDeProcessos } from "../busca";
import { dataBr, formatarCnj, mascararCnj } from "../formatacao";
import { criarHandlersDeProcessos } from "../mocks/handlers";
import { criarFichas, montarCnj } from "../mocks/dados";
import { TelaDeProcessos } from "./tela-de-processos";

const servidor = setupServer();
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const [comPrazo] = criarFichas();

function Tela({ inicial }: { inicial: BuscaDeProcessos }) {
  const [busca, setBusca] = useState(inicial);
  return (
    <TelaDeProcessos
      busca={busca}
      aoNavegar={setBusca}
      movimentacoes={<p>Lista de movimentações</p>}
      emails={<p>E-mails conectados</p>}
      aoManifestar={() => undefined}
    />
  );
}

function montar(inicial: BuscaDeProcessos = {}) {
  servidor.use(...criarHandlersDeProcessos());
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  return render(
    <QueryClientProvider client={queryClient}>
      <Tela inicial={inicial} />
    </QueryClientProvider>,
  );
}

describe("formatação", () => {
  it("mascara o número CNJ enquanto digita e formata a data", () => {
    expect(mascararCnj("00012345")).toBe("0001234-5");
    expect(formatarCnj("00012345620268050001")).toBe("0001234-56.2026.8.05.0001");
    expect(formatarCnj("123")).toBe("123");
    expect(dataBr("2026-11-10")).toBe("10/11/2026");
  });
});

describe("lista de processos", () => {
  it("mostra número formatado, cliente, tribunal, dias parado e próximo prazo", async () => {
    montar({ area: "processos" });
    const lista = await screen.findByRole("list");
    expect(within(lista).getByText(formatarCnj(comPrazo?.numeroCnj ?? ""))).toBeTruthy();
    expect(within(lista).getByText("Cliente Exemplo Um")).toBeTruthy();
    expect(within(lista).getByText("sem cliente")).toBeTruthy();
    expect(within(lista).getByText("TRT da 5ª Região")).toBeTruthy();
    expect(within(lista).getByText("88 dias parado")).toBeTruthy();
    expect(within(lista).getByText("Prazo: 10/11/2026")).toBeTruthy();
  });

  it("filtro sem cliente esconde quem já tem cliente", async () => {
    montar({ area: "processos", semCliente: 1 });
    await screen.findByText("sem cliente");
    expect(screen.queryByText("Cliente Exemplo Um")).toBeNull();
  });

  it("filtro sem resultado diz o que fazer", async () => {
    montar({ area: "processos", situacao: "arquivado" });
    expect(await screen.findByText("Nenhum processo com estes filtros")).toBeTruthy();
  });
});

describe("cadastro", () => {
  it("dígito verificador errado mostra o erro embaixo do número", async () => {
    montar({ novo: 1 });
    fireEvent.change(await screen.findByLabelText("Número do processo"), {
      target: { value: "00012340020268050001" },
    });
    fireEvent.submit(screen.getByRole("form", { name: "Cadastrar processo" }));
    expect((await screen.findByRole("alert")).textContent).toContain("dígito verificador");
  });

  it("número que já existe abre o processo existente", async () => {
    montar({ novo: 1 });
    fireEvent.change(await screen.findByLabelText("Número do processo"), {
      target: { value: comPrazo?.numeroCnj ?? "" },
    });
    fireEvent.submit(screen.getByRole("form", { name: "Cadastrar processo" }));
    expect(
      await screen.findByText("Este número já estava cadastrado: este é o processo."),
    ).toBeTruthy();
  });

  it("número novo cadastra e abre a ficha", async () => {
    montar({ novo: 1 });
    const numero = montarCnj("0009999", "2026", "8", "05", "0001");
    fireEvent.change(await screen.findByLabelText("Número do processo"), {
      target: { value: numero },
    });
    fireEvent.change(screen.getByLabelText("Parte contrária"), { target: { value: "Exemplo SA" } });
    fireEvent.submit(screen.getByRole("form", { name: "Cadastrar processo" }));
    expect(await screen.findByRole("heading", { name: formatarCnj(numero) })).toBeTruthy();
    expect(screen.getByText(/Nenhuma movimentação ainda/)).toBeTruthy();
  });
});
