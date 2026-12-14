import { setupServer } from "msw/node";
import { afterAll, beforeAll, describe, expect, it } from "vitest";

import { handlersDeMidia } from "./midias";

const servidor = setupServer(...handlersDeMidia());
beforeAll(() => servidor.listen({ onUnhandledRequest: "error" }));
afterAll(() => servidor.close());

const pedir = (id: string, busca = "") =>
  fetch(`${window.location.origin}/v1/mensagens/${id}/midia${busca}`);

describe("handlersDeMidia (modo mock)", () => {
  it("entrega o arquivo com o mime gravado e o anexo com baixar", async () => {
    const resposta = await pedir("c-joao-m2", "?baixar=true");
    expect(resposta.status).toBe(200);
    expect(resposta.headers.get("Content-Type")).toBe("application/pdf");
    expect(resposta.headers.get("Content-Disposition")).toContain(
      "contrato.pdf",
    );
  });

  it("409 sem o arquivo e 404 sem mídia", async () => {
    expect((await pedir("c-joao-m4")).status).toBe(409);
    expect((await pedir("c-joao-m0")).status).toBe(404);
  });
});
