import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, describe, expect, it } from "vitest";

import type { PropostaDoDocumento } from "../api/leitura";
import { AtrasadosPrevidenciarios } from "./atrasados-previdenciarios";

const servidor = setupServer(
  http.get("*/v1/calculos/indices", () => HttpResponse.json({ series: [] })),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterEach(() => servidor.resetHandlers());
afterAll(() => servidor.close());

const ROTA = "*/v1/calculos/documentos-inss/leitura";

const proposta: PropostaDoDocumento = {
  reconhecido: true,
  tipoDoDocumento: "Carta de concessão",
  nome: "Maria",
  cpf: "12345678901",
  nb: "1234567890",
  especie: "Aposentadoria por idade",
  der: "2022-03-10",
  dib: null,
  rmiCentavos: 141200,
  dataDaDecisao: null,
  resultado: "deferido",
  motivoDoIndeferimento: null,
  protocolo: null,
  trechos: { der: "DER: 10/03/2022", rmi: "RMI R$ 1.412,00", especie: null },
  observacao: null,
};

function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <AtrasadosPrevidenciarios />
    </QueryClientProvider>,
  );
}

function enviar(arquivo = new File(["%PDF"], "carta.pdf", { type: "application/pdf" })) {
  fireEvent.change(screen.getByLabelText("Documento do INSS"), { target: { files: [arquivo] } });
}

const valor = (rotulo: string) => screen.getByLabelText<HTMLInputElement>(rotulo).value;

describe("LerDocumentoDoInss", () => {
  it("mostra a proposta com o trecho e só preenche depois do aceite (C7, C8)", async () => {
    let tipo = "";
    servidor.use(
      http.post(ROTA, ({ request }) => {
        tipo = request.headers.get("content-type") ?? "";
        return HttpResponse.json(proposta);
      }),
    );
    montar();
    enviar();
    expect(await screen.findByText("“DER: 10/03/2022”")).toBeTruthy();
    expect(tipo).toContain("multipart/form-data");
    expect(screen.getByText("DIB (a DER do documento)")).toBeTruthy();
    expect(valor("Início do benefício (DIB)")).toBe("");
    fireEvent.click(screen.getByRole("button", { name: "Preencher a planilha" }));
    expect(valor("Início do benefício (DIB)")).toBe("10/03/2022");
    expect(valor("Renda mensal inicial (RMI)")).toBe("1.412,00");
    expect(screen.getByText(/2 campos preenchidos/)).toBeTruthy();
  });

  it("campo desmarcado não entra e o que a pessoa digitou fica (C9)", async () => {
    servidor.use(http.post(ROTA, () => HttpResponse.json(proposta)));
    montar();
    fireEvent.change(screen.getByLabelText("Renda mensal inicial (RMI)"), {
      target: { value: "2.000,00" },
    });
    enviar();
    fireEvent.click(await screen.findByRole("checkbox", { name: /RMI/ }));
    fireEvent.click(screen.getByRole("button", { name: "Preencher a planilha" }));
    expect(valor("Renda mensal inicial (RMI)")).toBe("2.000,00");
    expect(valor("Início do benefício (DIB)")).toBe("10/03/2022");
  });

  it("documento que não é do INSS não deixa preencher", async () => {
    servidor.use(
      http.post(ROTA, () =>
        HttpResponse.json({ ...proposta, reconhecido: false, observacao: "É um boleto." }),
      ),
    );
    montar();
    enviar();
    expect(await screen.findByText("É um boleto.")).toBeTruthy();
    const botao = screen.getByRole("button", { name: "Preencher a planilha" });
    expect(botao.hasAttribute("disabled")).toBe(true);
  });

  it("422 sem chave diz o que fazer", async () => {
    servidor.use(
      http.post(ROTA, () =>
        HttpResponse.json({ status: 422, title: "x", motivo: "sem-chave" }, { status: 422 }),
      ),
    );
    montar();
    enviar();
    expect(await screen.findByText(/Cadastre a chave na Central de Chaves/)).toBeTruthy();
  });

  it("arquivo de outro tipo é recusado sem ir ao servidor", () => {
    montar();
    enviar(new File(["x"], "nota.txt", { type: "text/plain" }));
    expect(screen.getByText(/Envie um PDF ou uma foto/)).toBeTruthy();
  });
});
