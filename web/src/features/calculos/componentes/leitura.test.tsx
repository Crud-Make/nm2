import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { fireEvent, render, screen } from "@testing-library/react";
import { http, HttpResponse } from "msw";
import { setupServer } from "msw/node";
import { afterAll, afterEach, beforeAll, beforeEach, describe, expect, it } from "vitest";

import type { PropostaDoDocumento } from "../api/leitura";
import { catalogoDeExemplo } from "./planilha/dados-de-teste";
import { PlanilhaDeCalculo } from "./planilha/planilha-de-calculo";

const servidor = setupServer(
  http.get("*/v1/calculos/tipos", () => HttpResponse.json(catalogoDeExemplo)),
);
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
beforeEach(() => localStorage.clear());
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
  rmiCentavos: 150000,
  dataDaDecisao: null,
  resultado: "deferido",
  motivoDoIndeferimento: null,
  protocolo: null,
  trechos: { der: "DER: 10/03/2022", rmi: "RMI R$ 1.500,00", especie: null },
  observacao: null,
};

async function montar() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <PlanilhaDeCalculo tipoInicial="previdenciario_atrasados" />
    </QueryClientProvider>,
  );
  await screen.findByLabelText("Documento do INSS");
}

function enviar(arquivo = new File(["%PDF"], "carta.pdf", { type: "application/pdf" })) {
  fireEvent.change(screen.getByLabelText("Documento do INSS"), { target: { files: [arquivo] } });
}

const campo = (nome: RegExp) => screen.getByRole<HTMLInputElement>("textbox", { name: nome });

describe("LerDocumentoDoInss", () => {
  it("mostra a proposta com o trecho e só preenche depois do aceite (C7, C8)", async () => {
    let tipo = "";
    servidor.use(
      http.post(ROTA, ({ request }) => {
        tipo = request.headers.get("content-type") ?? "";
        return HttpResponse.json(proposta);
      }),
    );
    await montar();
    enviar();
    expect(await screen.findByText("“DER: 10/03/2022”")).toBeTruthy();
    expect(tipo).toContain("multipart/form-data");
    expect(screen.getByText("DIB (a DER do documento)")).toBeTruthy();
    expect(campo(/^DIB/).value).toBe("");
    fireEvent.click(screen.getByRole("button", { name: "Preencher a planilha" }));
    expect(campo(/^DIB/).value).toBe("10/03/2022");
    expect(campo(/^RMI/).value).toBe("1.500,00");
    expect(screen.getByText(/2 campos preenchidos/)).toBeTruthy();
  });

  it("campo desmarcado não entra e o que a pessoa digitou fica (C9)", async () => {
    servidor.use(http.post(ROTA, () => HttpResponse.json(proposta)));
    await montar();
    fireEvent.change(campo(/^RMI/), { target: { value: "2.000,00" } });
    enviar();
    fireEvent.click(await screen.findByRole("checkbox", { name: /RMI/ }));
    fireEvent.click(screen.getByRole("button", { name: "Preencher a planilha" }));
    expect(campo(/^RMI/).value).toBe("2.000,00");
    expect(campo(/^DIB/).value).toBe("10/03/2022");
  });

  it("documento que não é do INSS não deixa preencher", async () => {
    servidor.use(
      http.post(ROTA, () =>
        HttpResponse.json({ ...proposta, reconhecido: false, observacao: "É um boleto." }),
      ),
    );
    await montar();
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
    await montar();
    enviar();
    expect(await screen.findByText(/Cadastre a chave na Central de Chaves/)).toBeTruthy();
  });

  it("arquivo de outro tipo é recusado sem ir ao servidor", async () => {
    await montar();
    enviar(new File(["x"], "nota.txt", { type: "text/plain" }));
    expect(screen.getByText(/Envie um PDF ou uma foto/)).toBeTruthy();
  });
});
